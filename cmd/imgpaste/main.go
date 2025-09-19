// Package main implements the imgpaste command line utility.
// imgpaste pastes an image from the system clipboard to a file.
package main

import (
	"fmt"
	"os"

	"golang.design/x/clipboard"
)

// main is the entry point for the imgpaste command.
// It reads an image from the clipboard and saves it to a file.
func main() {
	// Check command line arguments
	if len(os.Args) != 2 {
		fmt.Fprintf(os.Stderr, "Usage: %s <output-file>\n", os.Args[0])
		os.Exit(1)
	}

	filename := os.Args[1]

	// Initialize clipboard
	err := clipboard.Init()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Failed to initialize clipboard: %v\n", err)
		os.Exit(1)
	}

	// Paste image from clipboard to file
	if err := pasteImageFromClipboard(filename); err != nil {
		fmt.Fprintf(os.Stderr, "Error: %v\n", err)
		os.Exit(1)
	}
}

// pasteImageFromClipboard reads an image from the clipboard and saves it to a file.
// The clipboard image data is expected to be PNG encoded.
func pasteImageFromClipboard(filename string) error {
	// Read image data from clipboard
	imageData := clipboard.Read(clipboard.FmtImage)
	if len(imageData) == 0 {
		return fmt.Errorf("no image data found in clipboard")
	}

	// Create the output file
	file, err := os.Create(filename)
	if err != nil {
		return fmt.Errorf("failed to create file %s: %w", filename, err)
	}
	defer file.Close()

	// Write the image data to the file
	// The clipboard library provides PNG encoded data
	_, err = file.Write(imageData)
	if err != nil {
		return fmt.Errorf("failed to write image data to %s: %w", filename, err)
	}

	return nil
}