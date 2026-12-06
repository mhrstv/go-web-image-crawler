package imaging

import (
	"bytes"
	"context"
	"encoding/xml"
	"fmt"
	"image"
	_ "image/gif"
	"image/jpeg"
	"image/png"
	"io"
	"net/http"
	"net/url"
	"os"
	"path"
	"path/filepath"
	"strconv"
	"strings"
	"time"

	"golang.org/x/image/draw"
	_ "golang.org/x/image/webp"

	"imgcrawler/internal/model"
)

const (
	thumbWidth = 200
	maxBytes   = 20 << 20
)

type Processor struct {
	client *http.Client
	dir    string
}

func New(dir string) (*Processor, error) {
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return nil, err
	}
	return &Processor{client: &http.Client{Timeout: 30 * time.Second}, dir: dir}, nil
}

func (p *Processor) Process(ctx context.Context, rawURL string) (model.Image, error) {
	data, err := p.download(ctx, rawURL)
	if err != nil {
		return model.Image{}, err
	}

	img := model.Image{URL: rawURL, Filename: filename(rawURL)}
	hash := img.Hash()

	if isSVG(data, rawURL) {
		img.Format = "svg"
		img.Width, img.Height = svgSize(data)
		img.Thumbnail = hash + ".svg"
		return img, p.write(img.Thumbnail, data)
	}

	src, format, err := image.Decode(bytes.NewReader(data))
	if err != nil {
		return model.Image{}, err
	}
	bounds := src.Bounds()
	img.Format = format
	img.Width = bounds.Dx()
	img.Height = bounds.Dy()

	encoded, ext, err := encode(resize(src), format)
	if err != nil {
		return model.Image{}, err
	}
	img.Thumbnail = hash + ext
	return img, p.write(img.Thumbnail, encoded)
}

func (p *Processor) download(ctx context.Context, rawURL string) ([]byte, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, rawURL, nil)
	if err != nil {
		return nil, err
	}
	resp, err := p.client.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("status %d", resp.StatusCode)
	}
	return io.ReadAll(io.LimitReader(resp.Body, maxBytes))
}

func (p *Processor) write(name string, data []byte) error {
	return os.WriteFile(filepath.Join(p.dir, name), data, 0o644)
}

func resize(src image.Image) image.Image {
	bounds := src.Bounds()
	if bounds.Dx() <= thumbWidth {
		return src
	}
	height := max(bounds.Dy()*thumbWidth/bounds.Dx(), 1)
	dst := image.NewRGBA(image.Rect(0, 0, thumbWidth, height))
	draw.CatmullRom.Scale(dst, dst.Bounds(), src, bounds, draw.Over, nil)
	return dst
}

func encode(img image.Image, format string) ([]byte, string, error) {
	var buf bytes.Buffer
	if format == "jpeg" {
		err := jpeg.Encode(&buf, img, &jpeg.Options{Quality: 85})
		return buf.Bytes(), ".jpg", err
	}
	err := png.Encode(&buf, img)
	return buf.Bytes(), ".png", err
}

func filename(rawURL string) string {
	parsed, err := url.Parse(rawURL)
	if err != nil {
		return "unnamed"
	}
	name := path.Base(parsed.Path)
	if name == "." || name == "/" {
		return "unnamed"
	}
	return name
}

func isSVG(data []byte, rawURL string) bool {
	parsed, err := url.Parse(rawURL)
	if err == nil && strings.HasSuffix(strings.ToLower(parsed.Path), ".svg") {
		return true
	}
	head := bytes.ToLower(data[:min(len(data), 512)])
	return bytes.Contains(head, []byte("<svg"))
}

type svgRoot struct {
	Width   string `xml:"width,attr"`
	Height  string `xml:"height,attr"`
	ViewBox string `xml:"viewBox,attr"`
}

func svgSize(data []byte) (int, int) {
	var root svgRoot
	decoder := xml.NewDecoder(bytes.NewReader(data))
	decoder.Strict = false
	if err := decoder.Decode(&root); err != nil {
		return 0, 0
	}
	width, height := dimension(root.Width), dimension(root.Height)
	if width == 0 || height == 0 {
		parts := strings.Fields(strings.ReplaceAll(root.ViewBox, ",", " "))
		if len(parts) == 4 {
			width, height = dimension(parts[2]), dimension(parts[3])
		}
	}
	return width, height
}

func dimension(value string) int {
	end := 0
	for end < len(value) && (value[end] >= '0' && value[end] <= '9' || value[end] == '.') {
		end++
	}
	number, _ := strconv.ParseFloat(value[:end], 64)
	return int(number)
}
