package storage

import (
	"crypto/md5"
	"fmt"
	"net/url"
	"os"
	"path/filepath"
	"strings"
)

// FileStorage save downloaded resources in file system
type FileStorage struct {
	baseDir string
}

// New create *FileStorage
func New(baseDir string) (*FileStorage, error) {
	if err := os.MkdirAll(baseDir, 0755); err != nil {
		return nil, fmt.Errorf("failed to create directory: %w", err)
	}

	return &FileStorage{baseDir: baseDir}, nil
}

// Save put content in localPath
func (s *FileStorage) Save(url string, content []byte) error {
	localPath := s.getLocalPath(url)
	return s.saveFile(localPath, content)
}

func (s *FileStorage) saveFile(localPath string, content []byte) error {
	dir := filepath.Dir(localPath)
	if err := os.MkdirAll(dir, 0755); err != nil {
		return err
	}

	return os.WriteFile(localPath, content, 0644)
}

func (s *FileStorage) getLocalPath(urlStr string) string {
	u, err := url.Parse(urlStr)
	if err != nil || u.Host == "" {
		hash := fmt.Sprintf("%x", md5.Sum([]byte(urlStr)))
		return filepath.Join(s.baseDir, hash)
	}

	localPath := filepath.Join(s.baseDir, u.Host, u.Path)

	if u.Path == "/" || u.Path == "" || strings.HasSuffix(u.Path, "/") {
		localPath = filepath.Join(localPath, "index.html")
	} else if filepath.Ext(localPath) == "" {
		localPath += ".html"
	}

	return localPath
}
