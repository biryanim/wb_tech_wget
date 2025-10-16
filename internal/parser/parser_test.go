package parser

import (
	"testing"
)

func TestExtractLinksBasic(t *testing.T) {
	p := New()
	htmlContent := `
        <html>
            <head>
                <link rel="stylesheet" href="styles.css">
                <script src="app.js"></script>
            </head>
            <body>
                <a href="page.html">Link</a>
                <img src="image.png">
                <source src="video.mp4">
            </body>
        </html>
    `
	links := p.ExtractLinks(htmlContent)

	expected := []Link{
		{URL: "styles.css", Type: ResourceCSS},
		{URL: "app.js", Type: ResourceJS},
		{URL: "page.html", Type: ResourceHTML},
		{URL: "image.png", Type: ResourceImage},
		{URL: "video.mp4", Type: ResourceImage},
	}

	if len(links) != len(expected) {
		t.Fatalf("Expected %d links, got %d", len(expected), len(links))
	}

	for i, link := range links {
		if link.URL != expected[i].URL || link.Type != expected[i].Type {
			t.Errorf("Link %d = %+v; want %+v", i, link, expected[i])
		}
	}
}

func TestExtractLinksUnknownRel(t *testing.T) {
	p := New()
	htmlContent := `<link rel="icon" href="favicon.ico">`
	links := p.ExtractLinks(htmlContent)

	if len(links) != 1 {
		t.Fatalf("Expected 1 link, got %d", len(links))
	}
	if links[0].Type != ResourceOther {
		t.Errorf("Expected link type ResourceOther, got %v", links[0].Type)
	}
	if links[0].URL != "favicon.ico" {
		t.Errorf("Expected link URL 'favicon.ico', got '%s'", links[0].URL)
	}
}

func TestExtractLinksNoLinks(t *testing.T) {
	p := New()
	htmlContent := `<html><body>No links here</body></html>`
	links := p.ExtractLinks(htmlContent)

	if len(links) != 0 {
		t.Errorf("Expected no links, got %d", len(links))
	}
}
