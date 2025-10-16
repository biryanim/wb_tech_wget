package parser

import (
	"golang.org/x/net/html"
	"strings"
)

type ResourceType string

const (
	ResourceHTML  ResourceType = "html"
	ResourceCSS   ResourceType = "css"
	ResourceJS    ResourceType = "js"
	ResourceImage ResourceType = "image"
	ResourceOther ResourceType = "other"
)

type Link struct {
	URL  string
	Type ResourceType
}

type Parser struct{}

func New() *Parser {
	return &Parser{}
}

func (p *Parser) ExtractLinks(content string) []Link {
	doc, err := html.Parse(strings.NewReader(content))
	if err != nil {
		return nil
	}

	var links []Link
	var extractLinks = func(n *html.Node) {}

	extractLinks = func(n *html.Node) {
		if n.Type == html.ElementNode {
			switch n.Data {
			case "a":
				if href := getAttribute(n, "href"); href != "" {
					links = append(links, Link{
						URL: href, Type: ResourceHTML,
					})
				}
			case "link":
				if href := getAttribute(n, "href"); href != "" {
					rel := getAttribute(n, "rel")
					linkType := ResourceOther
					if strings.Contains(rel, "stylesheet") {
						linkType = ResourceCSS
					}
					links = append(links, Link{URL: href, Type: linkType})
				}
			case "script":
				if src := getAttribute(n, "src"); src != "" {
					links = append(links, Link{URL: src, Type: ResourceJS})
				}
			case "img":
				if src := getAttribute(n, "src"); src != "" {
					links = append(links, Link{URL: src, Type: ResourceImage})
				}
			case "source":
				if src := getAttribute(n, "src"); src != "" {
					links = append(links, Link{URL: src, Type: ResourceImage})
				}
			}
		}
		for c := n.FirstChild; c != nil; c = c.NextSibling {
			extractLinks(c)
		}
	}

	extractLinks(doc)
	return links
}

func getAttribute(n *html.Node, key string) string {
	for _, a := range n.Attr {
		if a.Key == key {
			return a.Val
		}
	}
	return ""
}
