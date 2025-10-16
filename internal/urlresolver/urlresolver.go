package urlresolver

import (
	"net/url"
	"strings"
)

// Resolver responsible for resolving relative URLs to absolute URLs, taking into account the base URL
type Resolver struct {
	baseURL *url.URL
}

// New create *Resolver
func New(baseURL *url.URL) *Resolver {
	return &Resolver{baseURL}
}

// Resolve converts the href to an absolute URL relative to the baseUrl, if necessary.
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

// IsSameDomain checks whether urlStr belongs to the same domain as baseUrl Resolver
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
