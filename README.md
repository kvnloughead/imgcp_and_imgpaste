# imgcp and imgpaste

`imgcp` and `imgpaste` are paired command line utilities written in Go. They each do one very simple thing: `imgcp` copies an image from a file to the clipboard; `imgpaste` creates a file and "pastes" the image into it.

Note that `imgcp` copies the _image_ to the clipboard. Not the file itself.

## Usage

```bash
# Copies image from a file to the clipboard (not the file itself)
imgcp input.png

# Paste image from clipboard into a file (creating the file if needed)
imgpaste output.png
```

## Installation

Grab the [latest release](https://github.com/kvnloughead/imgcp_and_imgpaste/releases) and put the binaries somewhere in your `PATH`.