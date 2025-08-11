# CLAUDE.md

This file provides guidance to Claude Code (claude.ai/code) when working with code in this repository.

## Project Overview

Sheath is a macOS menubar application written in Go that integrates with Kanata keyboard remapping and Karabiner virtual HID device support. It provides a system tray interface for toggling keyboard configurations.

## Development Commands

### Build and Run
- `go build .` - Build the application (creates `sheath` binary)
- `go run main.go` - Run the application directly without building
- `./sheath` - Run the compiled binary from terminal
- `go build . && cp sheath Sheath.app/Contents/MacOS/` - Build and update app bundle

### macOS App Bundle
- Double-click `Sheath.app` to launch from Finder
- App bundle structure: `Sheath.app/Contents/MacOS/sheath`

### Code Quality
- `go fmt ./...` - Format all Go code
- `go vet ./...` - Run static analysis

### Dependencies
- `go mod tidy` - Clean up dependencies
- `go get <package>` - Add new dependencies

## Architecture

The application follows an event-driven architecture with privilege escalation support:

1. **Entry Point** (`main.go`): 
   - Sets up logging to `/tmp/sheath.log`
   - Detects terminal vs GUI launch
   - Initializes Karabiner daemon
   - Starts systray interface

2. **Menu Setup** (`onReady`): 
   - Creates "Canary" toggle for Kanata keyboard configuration
   - Provides Quit option
   - Handles menu events via Go channels

3. **Kanata Integration** (`startKanata`/`stopKanata`):
   - Checks for Kanata binary at `~/.config/kanata/kanata`
   - Uses config at `~/.config/kanata/ronini.kbd`
   - Terminal launch: Uses `sudo -n` for privilege escalation
   - GUI launch: Uses `osascript` with admin privileges dialog
   - Creates launcher script for proper backgrounding

4. **Cleanup** (`onExit`): 
   - Stops Kanata process
   - Cleans up resources

## Key Features

- **Canary Mode**: Toggle Kanata keyboard remapping on/off
- **Karabiner Integration**: Automatically starts VirtualHIDDevice daemon
- **Dual Launch Support**: Works from both terminal and Finder
- **Admin Privilege Handling**: Prompts for password when needed
- **Process Management**: Proper start/stop of background processes
- **Logging**: Debug logs written to `/tmp/sheath.log`

## Key Dependencies

- `github.com/getlantern/systray` - Core menubar/system tray functionality for macOS

## macOS Security Requirements

**IMPORTANT**: For Kanata to work properly, it must be added to:
- System Preferences → Security & Privacy → Privacy → Input Monitoring
- Add `/Users/[username]/.config/kanata/kanata` to the allowed list

## Technical Details

### Privilege Escalation
- Terminal launches use `sudo -n` (non-interactive)
- GUI launches use `osascript` with `with administrator privileges`
- Creates temporary launcher scripts in `/tmp/` for proper backgrounding

### Process Management
- Kanata PID tracked in `/tmp/kanata.pid`
- Kanata logs written to `/tmp/kanata.log`
- Uses `killall -9 kanata` for clean shutdown

### Environment Detection
- Checks `TERM` environment variable to detect terminal vs GUI launch
- Adjusts authorization strategy accordingly

## Notes

- This is a macOS-specific application
- Requires Kanata binary installed at `~/.config/kanata/kanata`
- Requires sudo/admin privileges for HID device access
- Logs are written to `/tmp/sheath.log` for debugging