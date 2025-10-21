package downloader

import (
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/biryanim/wb_tech_wget/internal/config"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestDownloaderStartAndWorker(t *testing.T) {
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/":
			w.Header().Set("Content-Type", "text/html")
			w.Write([]byte(`
                <html>
                    <head><link rel="stylesheet" href="style.css"></head>
                    <body><a href="/page.html">link</a></body>
                </html>`))
		case "/style.css":
			w.Header().Set("Content-Type", "text/css")
			w.Write([]byte("body { background: #fff; }"))
		case "/page.html":
			w.Header().Set("Content-Type", "text/html")
			w.Write([]byte(`<html><body>page</body></html>`))
		default:
			http.NotFound(w, r)
		}
	}))
	defer ts.Close()

	cfg := &config.Config{
		MaxConcurrent: config.MaxConcurrent,
		MaxDepth:      2,
		Timeout:       config.Timeout,
		UserAgent:     config.UserAgent,
		SaveDir:       t.TempDir(),
	}

	d, err := New(ts.URL, cfg)
	require.NoError(t, err)

	err = d.Start(ts.URL)
	require.NoError(t, err)

	d.visitedMU.RLock()
	defer d.visitedMU.RUnlock()

	assert.Contains(t, d.visited, ts.URL)
	assert.Contains(t, d.visited, ts.URL+"/style.css")
	assert.Contains(t, d.visited, ts.URL+"/page.html")
}

func TestAddTaskAndVisited(t *testing.T) {
	cfg := &config.Config{
		MaxConcurrent: config.MaxConcurrent,
		MaxDepth:      1,
		Timeout:       config.Timeout,
		UserAgent:     config.UserAgent,
		SaveDir:       t.TempDir(),
	}

	d, err := New("http://example.com", cfg)
	require.NoError(t, err)

	task := NewTask("http://example.com", 0, ResourceHTML)
	d.addTask(task)

	d.addTask(task)

	require.False(t, d.isVisited("http://notvisited.com"))
	d.markVisited("http://notvisited.com")
	require.True(t, d.isVisited("http://notvisited.com"))
}

func TestDownloadResourceNotFound(t *testing.T) {
	ts := httptest.NewServer(http.NotFoundHandler())
	defer ts.Close()

	cfg := &config.Config{
		MaxConcurrent: config.MaxConcurrent,
		MaxDepth:      1,
		Timeout:       config.Timeout,
		UserAgent:     config.UserAgent,
		SaveDir:       t.TempDir(),
	}

	d, err := New(ts.URL, cfg)
	require.NoError(t, err)

	task := NewTask(ts.URL, 0, ResourceHTML)
	err = d.downloadResource(task)
	assert.Error(t, err)
}

func TestProcessHTMLAddsTasks(t *testing.T) {
	cfg := &config.Config{
		MaxConcurrent: config.MaxConcurrent,
		MaxDepth:      5,
		Timeout:       config.Timeout,
		UserAgent:     config.UserAgent,
		SaveDir:       t.TempDir(),
	}

	d, err := New("http://example.com", cfg)
	require.NoError(t, err)

	htmlContent := []byte(`
        <html>
            <body>
                <a href="/page.html">Link</a>
                <img src="/img.png">
            </body>
        </html>
    `)

	d.processHTML("http://example.com", htmlContent, 0)

	time.Sleep(100 * time.Millisecond)

	assert.True(t, len(d.queue) > 0, "Ожидается, что очередь содержит задачи после processHTML")
}
