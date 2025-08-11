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
	
	kanataProcess = exec.Command("sudo", kanataPath, "--cfg", configPath)
	
	if err := kanataProcess.Start(); err != nil {
		log.Printf("Failed to start Kanata: %v", err)
		kanataProcess = nil
		return
	}
	
	log.Println("Kanata started")
	
	// Monitor the process in a goroutine
	go func() {
		if err := kanataProcess.Wait(); err != nil {
			log.Printf("Kanata process exited: %v", err)
		}
		kanataProcess = nil
	}()
}

func stopKanata() {
	if kanataProcess != nil && kanataProcess.Process != nil {
		if err := kanataProcess.Process.Kill(); err != nil {
			log.Printf("Failed to kill Kanata process: %v", err)
		} else {
			log.Println("Kanata stopped")
		}
		kanataProcess = nil
	}
}

func onExit() {
	// Clean up any running processes
	stopKanata()
	fmt.Println("Sheath menubar app exited")
}
