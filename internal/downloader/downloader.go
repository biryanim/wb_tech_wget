package downloader

import (
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
	"sync"

	"github.com/biryanim/wb_tech_wget/internal/config"
	"github.com/biryanim/wb_tech_wget/internal/parser"
	"github.com/biryanim/wb_tech_wget/internal/storage"
	"github.com/biryanim/wb_tech_wget/internal/urlresolver"
)

const queueCapacity = 100

// Downloader download resources from web-sites
type Downloader struct {
	config      *config.Config
	baseURL     *url.URL
	visited     map[string]struct{}
	visitedMU   sync.RWMutex
	queue       chan *Task
	wg          *sync.WaitGroup
	activeTasks *sync.WaitGroup
	client      *http.Client
	storage     *storage.FileStorage
	urlResolver *urlresolver.Resolver
	parser      *parser.Parser
}

// New create *Downloader
func New(baseURL string, config *config.Config) (*Downloader, error) {
	parsedURL, err := url.Parse(baseURL)
	if err != nil {
		return nil, fmt.Errorf("invalid URL: %v", err)
	}

	store, err := storage.New(config.SaveDir)
	if err != nil {
		return nil, err
	}

	return &Downloader{
		config:      config,
		baseURL:     parsedURL,
		visited:     make(map[string]struct{}),
		visitedMU:   sync.RWMutex{},
		queue:       make(chan *Task, queueCapacity),
		wg:          &sync.WaitGroup{},
		activeTasks: &sync.WaitGroup{},
		client: &http.Client{
			Timeout: config.Timeout,
		},
		storage:     store,
		urlResolver: urlresolver.New(parsedURL),
		parser:      parser.New(),
	}, nil
}

// Start starts downloading process
func (d *Downloader) Start(startURL string) error {
	for i := 0; i < d.config.MaxConcurrent; i++ {
		d.wg.Add(1)
		go d.worker()
	}

	d.addTask(NewTask(startURL, 0, ResourceHTML))

	go func() {
		d.activeTasks.Wait()
		close(d.queue)
	}()
	d.wg.Wait()

	fmt.Println("\nDownload complete")
	return nil
}

func (d *Downloader) worker() {
	defer d.wg.Done()
	for task := range d.queue {
		if task.Depth > d.config.MaxDepth {
			d.activeTasks.Done()
			continue
		}

		if d.isVisited(task.URL) {
			d.activeTasks.Done()
			continue
		}
		d.markVisited(task.URL)

		fmt.Printf("Downloading [depth=%d, type %s]: %s\n", task.Depth, task.Type, task.URL)

		if err := d.downloadResource(task); err != nil {
			fmt.Printf("error downloading %s: %v\n", task.URL, err)
		}

		d.activeTasks.Done()
	}
}

func (d *Downloader) downloadResource(task *Task) error {
	req, err := http.NewRequest("GET", task.URL, nil)
	if err != nil {
		return err
	}
	req.Header.Set("User-Agent", d.config.UserAgent)

	resp, err := d.client.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("bad status code: %d", resp.StatusCode)
	}

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return err
	}

	if err = d.storage.Save(task.URL, body); err != nil {
		return err
	}

	contentType := resp.Header.Get("Content-Type")
	if strings.Contains(contentType, "text/html") {
		d.processHTML(task.URL, body, task.Depth)
	}

	return nil
}

func (d *Downloader) processHTML(url string, body []byte, taskDepth int) {
	links := d.parser.ExtractLinks(string(body))

	for _, link := range links {
		absURL := d.urlResolver.Resolve(url, link.URL)
		if len(absURL) == 0 || !d.urlResolver.IsSameDomain(absURL) {
			continue
		}

		newDepth := taskDepth
		if ResourceType(link.Type) == ResourceHTML {
			newDepth++
		}

		d.addTask(NewTask(absURL, newDepth, ResourceType(link.Type)))
	}
}

func (d *Downloader) addTask(task *Task) {
	if !d.isVisited(task.URL) {
		d.activeTasks.Add(1)
		select {
		case d.queue <- task:
		default:
			d.activeTasks.Done()
		}
	}
}

func (d *Downloader) isVisited(url string) bool {
	d.visitedMU.RLock()
	defer d.visitedMU.RUnlock()
	if _, ok := d.visited[url]; ok {
		return true
	}
	return false
}

func (d *Downloader) markVisited(url string) {
	d.visitedMU.Lock()
	defer d.visitedMU.Unlock()
	d.visited[url] = struct{}{}
}
