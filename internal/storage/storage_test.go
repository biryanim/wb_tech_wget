package storage

import (
	"os"
	"path/filepath"
	"testing"
)

func TestNew(t *testing.T) {
	dir := t.TempDir()

	storage, err := New(dir)
	if err != nil {
		t.Fatalf("New() returned error: %v", err)
	}
	if storage.baseDir != dir {
		t.Errorf("Expected baseDir %q, got %q", dir, storage.baseDir)
	}
}

func TestGetLocalPath(t *testing.T) {
	baseDir := "/base"

	s := &FileStorage{baseDir: baseDir}

	tests := []struct {
		urlStr string
		want   string
	}{
		{"https://example.com/", filepath.Join(baseDir, "example.com", "index.html")},
		{"https://example.com/path/", filepath.Join(baseDir, "example.com", "path", "index.html")},
		{"https://example.com/path/file", filepath.Join(baseDir, "example.com", "path", "file.html")},
		{"https://example.com/path/file.txt", filepath.Join(baseDir, "example.com", "path", "file.txt")},
		{"invalid:url", filepath.Join(baseDir, "86976ca4107f3db634efade7c97ebd66")},
	}

	for _, tt := range tests {
		got := s.getLocalPath(tt.urlStr)
		if got != tt.want {
			t.Errorf("getLocalPath(%q) = %q; want %q", tt.urlStr, got, tt.want)
		}
	}
}

func TestSave_and_saveFile(t *testing.T) {
	baseDir := t.TempDir()
	s := &FileStorage{baseDir: baseDir}

	urlStr := "https://example.com/path/to/page"
	content := []byte("test content")

	err := s.Save(urlStr, content)
	if err != nil {
		t.Fatalf("Save() error: %v", err)
	}

	localPath := s.getLocalPath(urlStr)

	info, err := os.Stat(localPath)
	if err != nil {
		t.Fatalf("Saved file not found: %v", err)
	}

	if info.IsDir() {
		t.Errorf("Saved file path is a directory, want a file")
	}

	data, err := os.ReadFile(localPath)
	if err != nil {
		t.Fatalf("Reading saved file error: %v", err)
	}

	if string(data) != string(content) {
		t.Errorf("File content = %q; want %q", data, content)
	}
}
