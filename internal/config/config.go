package config

import "time"

// Config constants
const (
	MaxConcurrent = 5
	Timeout       = 30 * time.Second
	UserAgent     = "SimpleWget"
)

// Config configuration for downloader
type Config struct {
	MaxDepth      int
	MaxConcurrent int
	Timeout       time.Duration
	UserAgent     string
	SaveDir       string
}

// NewConfig create *Config
func NewConfig(maxDepth int, saveDir string) *Config {
	return &Config{
		MaxDepth:      maxDepth,
		MaxConcurrent: MaxConcurrent,
		Timeout:       Timeout,
		UserAgent:     UserAgent,
		SaveDir:       saveDir,
	}
}
