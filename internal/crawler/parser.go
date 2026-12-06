package crawler

import (
	"io"
	"net/url"

	"golang.org/x/net/html"
)

type pageImage struct {
	URL   string
	Alt   string
	Title string
}

func parse(base *url.URL, body io.Reader) ([]string, []pageImage, error) {
	doc, err := html.Parse(body)
	if err != nil {
		return nil, nil, err
	}

	var links []string
	var images []pageImage

	var walk func(*html.Node)
	walk = func(node *html.Node) {
		if node.Type == html.ElementNode {
			switch node.Data {
			case "a":
				if link := resolve(base, attr(node, "href")); link != "" {
					links = append(links, link)
				}
			case "img":
				if src := resolve(base, attr(node, "src")); src != "" {
					images = append(images, pageImage{URL: src, Alt: attr(node, "alt"), Title: attr(node, "title")})
				}
			}
		}
		for child := node.FirstChild; child != nil; child = child.NextSibling {
			walk(child)
		}
	}
	walk(doc)

	return links, images, nil
}

func attr(node *html.Node, key string) string {
	for _, a := range node.Attr {
		if a.Key == key {
			return a.Val
		}
	}
	return ""
}

func resolve(base *url.URL, raw string) string {
	if raw == "" {
		return ""
	}
	ref, err := url.Parse(raw)
	if err != nil {
		return ""
	}
	abs := base.ResolveReference(ref)
	if abs.Scheme != "http" && abs.Scheme != "https" {
		return ""
	}
	abs.Fragment = ""
	return abs.String()
}
