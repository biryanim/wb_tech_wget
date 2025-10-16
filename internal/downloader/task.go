package downloader

// ResourceType is type of downloading resource
type ResourceType string

// Resource types
const (
	ResourceHTML  ResourceType = "html"
	ResourceCSS   ResourceType = "css"
	ResourceJS    ResourceType = "js"
	ResourceImage ResourceType = "image"
	ResourceOther ResourceType = "other"
)

// Task describe downloading task
type Task struct {
	URL   string
	Depth int
	Type  ResourceType
}

// NewTask create *Task
func NewTask(url string, depth int, resourceType ResourceType) *Task {
	return &Task{
		URL:   url,
		Depth: depth,
		Type:  resourceType,
	}
}
