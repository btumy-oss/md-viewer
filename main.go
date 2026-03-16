package main

import (
	"flag"
	"fmt"
	"os"

	"github.com/btumy/md-viewer/viewer"
)

func main() {
	watchFlag := flag.Bool("watch", false, "Watch file for changes and auto-reload")
	styleFlag := flag.String("style", "dark", "Rendering style: auto, dark, light, notty, ascii")
	flag.Parse()

	args := flag.Args()
	if len(args) < 1 {
		fmt.Fprintf(os.Stderr, "Usage: %s [--watch] [--style STYLE] <markdown-file>\n", os.Args[0])
		fmt.Fprintf(os.Stderr, "Styles: auto, dark, light, notty, ascii\n")
		os.Exit(1)
	}

	filePath := args[0]

	// Check if file exists
	if _, err := os.Stat(filePath); os.IsNotExist(err) {
		fmt.Fprintf(os.Stderr, "Error: file '%s' does not exist\n", filePath)
		os.Exit(1)
	}

	// Read file contents
	content, err := os.ReadFile(filePath)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error reading file: %v\n", err)
		os.Exit(1)
	}

	// Launch viewer
	if err := viewer.Start(string(content), filePath, *watchFlag, *styleFlag); err != nil {
		fmt.Fprintf(os.Stderr, "Error: %v\n", err)
		os.Exit(1)
	}
}
