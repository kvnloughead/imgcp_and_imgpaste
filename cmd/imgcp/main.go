// Package main implements the imgcp command line utility.
// imgcp copies an image from a file to the system clipboard.
package main

import (
	"fmt"
	"image"
	"image/png"
	"os"

	"golang.design/x/clipboard"

	// Import image format decoders
	_ "image/gif"
	_ "image/jpeg"
	_ "image/png"

	// Import additional image format decoders
	_ "golang.org/x/image/bmp"
	_ "golang.org/x/image/tiff"
	_ "golang.org/x/image/webp"
)

// main is the entry point for the imgcp command.
// It reads an image file and copies it to the clipboard.
func main() {
	// Check command line arguments
	if len(os.Args) != 2 {
		fmt.Fprintf(os.Stderr, "Usage: %s <image-file>\n", os.Args[0])
		os.Exit(1)
	}

	filename := os.Args[1]

	// Initialize clipboard
	err := clipboard.Init()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Failed to initialize clipboard: %v\n", err)
		os.Exit(1)
	}

	// Read and copy image to clipboard
	if err := copyImageToClipboard(filename); err != nil {
		fmt.Fprintf(os.Stderr, "Error: %v\n", err)
		os.Exit(1)
	}
}

// copyImageToClipboard reads an image file and copies it to the clipboard.
// The image is encoded as PNG for clipboard compatibility.
func copyImageToClipboard(filename string) error {
	// Open the image file
	file, err := os.Open(filename)
	if err != nil {
		return fmt.Errorf("failed to open file %s: %w", filename, err)
	}
	defer file.Close()

	// Decode the image
	img, _, err := image.Decode(file)
	if err != nil {
		return fmt.Errorf("failed to decode image from %s: %w", filename, err)
	}

	// Create a buffer to hold the PNG data
	pngBuffer := &bytesBuffer{}

	// Encode the image as PNG
	if err := png.Encode(pngBuffer, img); err != nil {
		return fmt.Errorf("failed to encode image as PNG: %w", err)
	}

	// Copy the PNG data to clipboard
	clipboard.Write(clipboard.FmtImage, pngBuffer.Bytes())

	return nil
}

// bytesBuffer implements io.Writer and stores data in a byte slice.
type bytesBuffer struct {
	data []byte
}

// Write appends data to the buffer.
func (b *bytesBuffer) Write(p []byte) (n int, err error) {
	b.data = append(b.data, p...)
	return len(p), nil
}

// Bytes returns the accumulated data.
func (b *bytesBuffer) Bytes() []byte {
	return b.data
}