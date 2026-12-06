package crawler

import (
	"net/url"
	"path"
	"strings"
)

var cdnHosts = []string{
	"cdnjs.cloudflare.com",
	"cdn.jsdelivr.net",
	"unpkg.com",
	"ajax.googleapis.com",
	"code.jquery.com",
	"maxcdn.bootstrapcdn.com",
	"stackpath.bootstrapcdn.com",
	"fonts.googleapis.com",
	"fonts.gstatic.com",
}

var assetExts = map[string]bool{
	".js": true, ".css": true, ".json": true, ".xml": true,
	".png": true, ".jpg": true, ".jpeg": true, ".gif": true, ".svg": true, ".webp": true, ".ico": true,
	".pdf": true, ".zip": true, ".gz": true, ".mp3": true, ".mp4": true,
	".woff": true, ".woff2": true, ".ttf": true,
}

type scope struct {
	hosts    map[string]bool
	external bool
}

func newScope(seeds []string, external bool) scope {
	hosts := make(map[string]bool)
	for _, seed := range seeds {
		if parsed, err := url.Parse(seed); err == nil {
			hosts[parsed.Hostname()] = true
		}
	}
	return scope{hosts: hosts, external: external}
}

func (s scope) allows(raw string) bool {
	parsed, err := url.Parse(raw)
	if err != nil {
		return false
	}
	host := parsed.Hostname()
	for _, cdn := range cdnHosts {
		if host == cdn {
			return false
		}
	}
	if assetExts[strings.ToLower(path.Ext(parsed.Path))] {
		return false
	}
	return s.external || s.hosts[host]
}
