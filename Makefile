-include .env

# ============================================================
# BUILD
# ============================================================

## build: builds both binaries for current platform
.PHONY: build
build:
	go build -o bin/imgcp cmd/imgcp/main.go
	go build -o bin/imgpaste cmd/imgpaste/main.go

## build-all: builds binaries for all platforms (mac, linux, windows)
.PHONY: build-all
build-all: build-mac build-linux build-windows

## build-mac: builds binary for macOS (Intel and Apple Silicon)
.PHONY: build-mac
build-mac:
	mkdir -p bin
	GOOS=darwin GOARCH=amd64 go build -o bin/imgcp-darwin-amd64 cmd/imgcp/main.go
	GOOS=darwin GOARCH=arm64 go build -o bin/imgcp-darwin-arm64 cmd/imgcp/main.go
	GOOS=darwin GOARCH=amd64 \
		go build -o bin/imgpaste-darwin-amd64 cmd/imgpaste/main.go
	GOOS=darwin GOARCH=arm64 \
		go build -o bin/imgpaste-darwin-arm64 cmd/imgpaste/main.go

## build-linux: builds binary for Linux (amd64 and arm64)
.PHONY: build-linux
build-linux:
	mkdir -p bin
	GOOS=linux GOARCH=amd64 go build -o bin/imgcp-linux-amd64 cmd/imgcp/main.go
	GOOS=linux GOARCH=arm64 go build -o bin/imgcp-linux-arm64 cmd/imgcp/main.go
	GOOS=linux GOARCH=amd64 \
		go build -o bin/imgpaste-linux-amd64 cmd/imgpaste/main.go
	GOOS=linux GOARCH=arm64 \
	  go build -o bin/imgpaste-linux-arm64 cmd/imgpaste/main.go

## build-windows: builds binary for Windows (amd64 and arm64)
.PHONY: build-windows
build-windows:
	mkdir -p bin
	GOOS=windows GOARCH=amd64 \
		go build -o bin/imgcp-windows-amd64.exe cmd/imgcp/main.go
	GOOS=windows GOARCH=arm64 \
		go build -o bin/imgcp-windows-arm64.exe cmd/imgcp/main.go
	GOOS=windows GOARCH=amd64 \
		go build -o bin/imgpaste-windows-amd64.exe cmd/imgpaste/main.go
	GOOS=windows GOARCH=arm64 \
	  go build -o bin/imgpaste-windows-arm64.exe cmd/imgpaste/main.go

## install: builds binary and moves to ~/.local/bin
.PHONY: install
install: build
	mv bin/imgcp ~/.local/bin
	mv bin/imgpaste ~/.local/bin

# ============================================================
# HELPERS
# ============================================================

## help: print this help message
.PHONY: help
help:
	@echo "\nUsage: \n"
	@sed -n 's/^##//p' ${MAKEFILE_LIST} | column -t -s ':' | sed -e 's/^/ /'
	@echo "\nFlags: \n"
	@echo "  Command line flags are supported for run/api and run/air.\n  Specify them like this: "
	@echo "\n\t  make FLAGS=\"-x -y\" command"
	@echo "\n  For a list of implemented flags for the ./cmd/api application, \n  run 'make help/web'\n"
	@echo "\nEnvironmental Variables:\n"
	@echo "  Environmental variables are supported for run/api and run/air.\n  They can be exported to the environment, or stored in a .env file.\n"

.PHONY: confirm
confirm:
	@echo 'Are you sure? [y/N] ' && read ans && [ $${ans:-N} = y ]

# ============================================================
# TESTS
# ============================================================

.PHONY: test cover

## test: run Go tests verbosely
test:
	go test -v ./...

## cover: run tests with coverage report
cover:
	go test -coverprofile=coverage.out ./...
	go tool cover -func=coverage.out | tail -n 1

# ============================================================
# GIT HOOKS
# ============================================================

## hooks: enable local git hooks to prevent pushing if tests fail
hooks:
	git config core.hooksPath .githooks
	chmod +x .githooks/pre-push
