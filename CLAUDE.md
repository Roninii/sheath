# CLAUDE.md

This file provides guidance to Claude Code (claude.ai/code) when working with code in this repository.

## Project Overview

Sheath is a macOS menubar application written in Go that uses the systray library to provide system tray functionality.

## Development Commands

### Build and Run
- `go build .` - Build the application (creates `sheath` binary)
- `go run main.go` - Run the application directly without building
- `./sheath` - Run the compiled binary

### Code Quality
- `go fmt ./...` - Format all Go code
- `go vet ./...` - Run static analysis

### Dependencies
- `go mod tidy` - Clean up dependencies
- `go get <package>` - Add new dependencies

## Architecture

The application follows a simple event-driven architecture:

1. **Entry Point** (`main.go`): Initializes systray with callbacks
2. **Menu Setup** (`onReady`): Creates menubar items and starts event loop
3. **Event Handling**: Uses Go channels to handle menu clicks in a goroutine
4. **Cleanup** (`onExit`): Handles application shutdown

The menubar provides:
- Application title display
- Interactive menu items with click handlers
- Clean shutdown mechanism via Quit menu item

## Key Dependencies

- `github.com/getlantern/systray` - Core menubar/system tray functionality for macOS

## Notes

- This is a macOS-specific application due to systray requirements
- Menu interactions print to stdout for debugging
- Application runs as a background process when started