package urlresolver

import (
	"net/url"
	"strings"
)

type Resolver struct {
	baseURL *url.URL
}

func New(baseURL *url.URL) *Resolver {
	return &Resolver{baseURL}
}

func (r *Resolver) Resolve(baseURL, href string) string {
	if r.shouldSkip(href) {
		return ""
	}

	base, err := url.Parse(baseURL)
	if err != nil || base.Host == "" {
		return ""
	}

	ref, err := url.Parse(href)
	if err != nil {
		return ""
	}

	resolved := base.ResolveReference(ref)
	resolved.Fragment = ""
	return resolved.String()
}

func (r *Resolver) IsSameDomain(urlStr string) bool {
	parsedURL, err := url.Parse(urlStr)
	if err != nil {
		return false
	}

	return parsedURL.Host == r.baseURL.Host
}

func (r *Resolver) shouldSkip(href string) bool {
	skip := []string{"#", "javascript:", "mailto:", "tel:", "data:"}
	for _, prefix := range skip {
		if strings.HasPrefix(href, prefix) {
			return true
		}
	}
	return false
}
