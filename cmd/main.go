package main

import (
	"fmt"
	"os"

	"github.com/biryanim/wb_tech_wget/internal/config"
	"github.com/biryanim/wb_tech_wget/internal/downloader"
)

const (
	downloadDir = "download"
)

func main() {
	if len(os.Args) < 2 {
		fmt.Println("usage: wget <url> [max-depth]")
		fmt.Println("example: wget https://example.com 2")
		os.Exit(1)
	}

	targetURL := os.Args[1]
	maxDepth := 2
	if len(os.Args) == 3 {
		_, err := fmt.Sscanf(os.Args[2], "%d", &maxDepth)
		if err != nil {
			fmt.Println("usage: wget <url> [max-depth]")
			os.Exit(1)
		}
	}

	cfg := config.NewConfig(maxDepth, downloadDir)

	dl, err := downloader.New(targetURL, cfg)
	if err != nil {
		fmt.Printf("error creating downloader: %s\n", err)
		os.Exit(1)
	}

	fmt.Printf("Starting dowloading of %s (max depth: %d)...\n", targetURL, maxDepth)
	fmt.Printf("Files will be saved to: %s\n\n", cfg.SaveDir)

	if err = dl.Start(targetURL); err != nil {
		fmt.Printf("error during downloader: %s\n", err)
		os.Exit(1)
	}
}
