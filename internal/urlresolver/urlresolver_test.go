package urlresolver

import (
	"net/url"
	"testing"
)

func TestShouldSkip(t *testing.T) {
	r := New(&url.URL{Host: "example.com"})

	skipCases := []string{
		"#section",
		"javascript:alert(1)",
		"mailto:test@example.com",
		"tel:12345",
		"data:image/png;base64,iVBORw0KGgo",
	}
	for _, href := range skipCases {
		if !r.shouldSkip(href) {
			t.Errorf("Expected shouldSkip(%q) to be true", href)
		}
	}

	if r.shouldSkip("https://example.com") {
		t.Error("Expected shouldSkip on full URL to be false")
	}
}

func TestIsSameDomain(t *testing.T) {
	r := New(&url.URL{Host: "example.com"})

	if !r.IsSameDomain("https://example.com/path") {
		t.Error("Expected IsSameDomain to be true for same domain URL")
	}

	if r.IsSameDomain("https://different.com") {
		t.Error("Expected IsSameDomain to be false for different domain URL")
	}

	if r.IsSameDomain("://invalid-url") {
		t.Error("Expected IsSameDomain to be false for invalid URL")
	}
}

func TestResolve(t *testing.T) {
	r := New(&url.URL{Host: "example.com"})

	tests := []struct {
		baseURL string
		href    string
		want    string
	}{
		{"https://example.com/a/b", "/c", "https://example.com/c"},
		{"https://example.com/a/b", "d", "https://example.com/a/d"},
		{"https://example.com/a/b", "#section", ""},
		{"https://example.com/a/b", "javascript:void(0)", ""},
		{"invalid:url", "/c", ""},
	}

	for _, tt := range tests {
		got := r.Resolve(tt.baseURL, tt.href)
		if got != tt.want {
			t.Errorf("Resolve(%q, %q) = %q; want %q", tt.baseURL, tt.href, got, tt.want)
		}
	}
}
