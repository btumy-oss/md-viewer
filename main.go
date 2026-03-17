package main

import (
	"flag"
	"fmt"
	"os"

	"github.com/btumy/md-viewer/viewer"
)

func main() {
	watchFlag := flag.Bool("watch", false, "Watch files for changes and auto-reload")
	styleFlag := flag.String("style", "dark", "Rendering style: auto, dark, light, notty, ascii")
	flag.Parse()

	args := flag.Args()
	if len(args) < 1 {
		fmt.Fprintf(os.Stderr, "Usage: %s [--watch] [--style STYLE] <markdown-file> [<markdown-file> ...]\n", os.Args[0])
		fmt.Fprintf(os.Stderr, "Styles: auto, dark, light, notty, ascii\n")
		fmt.Fprintf(os.Stderr, "Multiple files will open in tabs\n")
		os.Exit(1)
	}

	// Validate all files exist
	for _, filePath := range args {
		if _, err := os.Stat(filePath); os.IsNotExist(err) {
			fmt.Fprintf(os.Stderr, "Error: file '%s' does not exist\n", filePath)
			os.Exit(1)
		}
	}

	// Launch viewer with all files
	if err := viewer.Start(args, *watchFlag, *styleFlag); err != nil {
		fmt.Fprintf(os.Stderr, "Error: %v\n", err)
		os.Exit(1)
	}
}
