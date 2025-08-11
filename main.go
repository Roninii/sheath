package main

import (
	"fmt"
	"log"
	"os"
	"os/exec"
	"path/filepath"

	"github.com/getlantern/systray"
)

var (
	kanataProcess *exec.Cmd
	canaryEnabled bool
)

func main() {
	// Start the Karabiner VirtualHIDDevice Daemon
	go startKarabinerDaemon()

	systray.Run(onReady, onExit)
}

func startKarabinerDaemon() {
	daemonPath := "/Library/Application Support/org.pqrs/Karabiner-DriverKit-VirtualHIDDevice/Applications/Karabiner-VirtualHIDDevice-Daemon.app/Contents/MacOS/Karabiner-VirtualHIDDevice-Daemon"
	cmd := exec.Command("sudo", daemonPath)
	
	if err := cmd.Start(); err != nil {
		log.Printf("Failed to start Karabiner daemon: %v", err)
		return
	}
	
	log.Println("Karabiner VirtualHIDDevice Daemon started")
	
	// Wait for the process in a goroutine to prevent blocking
	go func() {
		if err := cmd.Wait(); err != nil {
			log.Printf("Karabiner daemon exited with error: %v", err)
		}
	}()
}

func onReady() {
	systray.SetTitle("Sheath")
	systray.SetTooltip("Sheath Menubar App")

	mCanary := systray.AddMenuItem("Canary", "Toggle Kanata keyboard configuration")
	systray.AddSeparator()
	mQuit := systray.AddMenuItem("Quit", "Quit the application")

	go func() {
		for {
			select {
			case <-mCanary.ClickedCh:
				toggleCanary(mCanary)
			case <-mQuit.ClickedCh:
				systray.Quit()
			}
		}
	}()
}

func toggleCanary(menuItem *systray.MenuItem) {
	canaryEnabled = !canaryEnabled
	
	if canaryEnabled {
		menuItem.Check()
		startKanata()
		fmt.Println("Canary enabled")
	} else {
		menuItem.Uncheck()
		stopKanata()
		fmt.Println("Canary disabled")
	}
}

func startKanata() {
	// Get home directory for the config path
	homeDir, err := os.UserHomeDir()
	if err != nil {
		log.Printf("Failed to get home directory: %v", err)
		return
	}
	
	kanataPath := filepath.Join(homeDir, ".config", "kanata", "kanata")
	configPath := filepath.Join(homeDir, ".config", "kanata", "ronini.kbd")
	
	// Check if files exist
	if _, err := os.Stat(kanataPath); os.IsNotExist(err) {
		log.Printf("Kanata binary not found at: %s", kanataPath)
		return
	}
	if _, err := os.Stat(configPath); os.IsNotExist(err) {
		log.Printf("Kanata config not found at: %s", configPath)
		return
	}
	
	// On macOS, Kanata requires sudo to access HID devices
	kanataProcess = exec.Command("sudo", "-n", kanataPath, "--cfg", configPath)
	
	// Capture stdout and stderr for debugging
	kanataProcess.Stdout = os.Stdout
	kanataProcess.Stderr = os.Stderr
	
	if err := kanataProcess.Start(); err != nil {
		log.Printf("Failed to start Kanata with sudo: %v", err)
		log.Println("Note: Kanata requires sudo access to keyboard devices on macOS.")
		log.Println("Please ensure you've granted sudo permissions or run the app with appropriate privileges.")
		kanataProcess = nil
		return
	}
	
	log.Printf("Kanata started with PID: %d", kanataProcess.Process.Pid)
	
	// Monitor the process in a goroutine
	go func() {
		if err := kanataProcess.Wait(); err != nil {
			log.Printf("Kanata process exited: %v", err)
			if exitErr, ok := err.(*exec.ExitError); ok {
				log.Printf("Exit code: %d", exitErr.ExitCode())
			}
		}
		kanataProcess = nil
	}()
}

func stopKanata() {
	// Use killall -9 to forcefully kill all kanata processes
	killCmd := exec.Command("sudo", "-n", "killall", "-9", "kanata")
	if err := killCmd.Run(); err != nil {
		// killall returns error if no process found, which is okay
		log.Printf("killall result: %v", err)
	}
	
	// Also kill the sudo process if we have it
	if kanataProcess != nil && kanataProcess.Process != nil {
		if err := kanataProcess.Process.Kill(); err != nil {
			log.Printf("Failed to kill sudo process: %v", err)
		}
		kanataProcess = nil
	}
	
	log.Println("Kanata stopped")
}

func onExit() {
	// Clean up any running processes
	stopKanata()
	fmt.Println("Sheath menubar app exited")
}
