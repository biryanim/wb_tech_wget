package downloader

type ResourceType string

const (
	ResourceHTML  ResourceType = "html"
	ResourceCSS   ResourceType = "css"
	ResourceJS    ResourceType = "js"
	ResourceImage ResourceType = "image"
	ResourceOther ResourceType = "other"
)

type Task struct {
	URL   string
	Depth int
	Type  ResourceType
}

func NewTask(url string, depth int, resourceType ResourceType) *Task {
	return &Task{
		URL:   url,
		Depth: depth,
		Type:  resourceType,
	}
}
