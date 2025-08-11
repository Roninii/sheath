package main

import (
	"fmt"
	"log"
	"os"
	"os/exec"
	"path/filepath"
	"time"

	"github.com/getlantern/systray"
)

var (
	kanataProcess *exec.Cmd
	canaryEnabled bool
)

func main() {
	// Set up logging to file
	logFile, err := os.OpenFile("/tmp/sheath.log", os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0644)
	if err != nil {
		log.Printf("Failed to open log file: %v", err)
	} else {
		// Log to both file and stdout
		log.SetOutput(logFile)
		defer logFile.Close()
	}
	
	log.Println("===== Sheath starting =====")
	log.Printf("Running as user: %s", os.Getenv("USER"))
	log.Printf("SUDO_USER: %s", os.Getenv("SUDO_USER"))
	log.Printf("Executable: %s", os.Args[0])
	
	// Start the Karabiner VirtualHIDDevice Daemon
	go startKarabinerDaemon()

	systray.Run(onReady, onExit)
}

func startKarabinerDaemon() {
	daemonPath := "/Library/Application Support/org.pqrs/Karabiner-DriverKit-VirtualHIDDevice/Applications/Karabiner-VirtualHIDDevice-Daemon.app/Contents/MacOS/Karabiner-VirtualHIDDevice-Daemon"
	
	// First try with sudo -n
	cmd := exec.Command("sudo", "-n", daemonPath)
	
	if err := cmd.Start(); err != nil {
		log.Printf("Failed to start Karabiner daemon with sudo -n: %v", err)
		// Skip osascript for daemon - it will prompt on first Kanata enable instead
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
	
	// Check if we're running from Terminal (TERM environment variable is set)
	// or if we have valid sudo credentials
	isTerminal := os.Getenv("TERM") != ""
	log.Printf("TERM env: %s, isTerminal: %v", os.Getenv("TERM"), isTerminal)
	
	// Only try sudo -n if we're in a terminal
	if isTerminal {
		log.Println("Running from terminal, trying sudo -n...")
		kanataProcess = exec.Command("sudo", "-n", kanataPath, "--cfg", configPath)
		kanataProcess.Stdout = os.Stdout
		kanataProcess.Stderr = os.Stderr
		
		err = kanataProcess.Start()
		if err == nil {
			log.Printf("Kanata started with PID: %d", kanataProcess.Process.Pid)
			
			// Monitor the process in a goroutine
			go func() {
				if err := kanataProcess.Wait(); err != nil {
					log.Printf("Kanata process exited: %v", err)
				}
				kanataProcess = nil
			}()
			return
		}
		log.Printf("sudo -n failed: %v", err)
	}
	
	// For GUI launches or if sudo -n failed, use osascript
	log.Println("Using osascript approach for GUI launch...")
	
	// For GUI launches, use osascript with a proper detached background process
	// Let's try a different approach - write a launcher script and execute it
	launcherScript := fmt.Sprintf(`#!/bin/bash
%s --cfg %s &>/tmp/kanata.log &
echo $! > /tmp/kanata.pid
`, kanataPath, configPath)
	
	launcherPath := "/tmp/kanata_launcher.sh"
	if err := os.WriteFile(launcherPath, []byte(launcherScript), 0755); err != nil {
		log.Printf("Failed to write launcher script: %v", err)
		return
	}
	
	script := fmt.Sprintf(`do shell script "bash %s" with administrator privileges`, launcherPath)
	log.Printf("Running osascript with script: %s", script)
	
	oscaCmd := exec.Command("osascript", "-e", script)
	output, err := oscaCmd.CombinedOutput()
	if err != nil {
		log.Printf("Failed to start Kanata with osascript: %v", err)
		log.Printf("Osascript stderr/stdout: %s", string(output))
		kanataProcess = nil
		return
	}
	
	log.Printf("Osascript completed. Output: %s", string(output))
	
	// Check if PID file was created
	time.Sleep(1 * time.Second)
	if pidData, err := os.ReadFile("/tmp/kanata.pid"); err == nil {
		log.Printf("Kanata started via osascript, PID: %s", string(pidData))
	} else {
		log.Printf("Could not read PID file: %v", err)
	}
	
	kanataProcess = nil
}

func stopKanata() {
	// First try with sudo -n
	cmd := exec.Command("sudo", "-n", "killall", "-9", "kanata")
	err := cmd.Run()
	
	if err != nil {
		log.Printf("Failed with sudo -n, trying osascript...")
		
		// Use osascript for GUI launches
		// Also kill caffeinate if we used it
		script := `do shell script "killall -9 kanata 2>/dev/null; killall caffeinate 2>/dev/null; true" with administrator privileges`
		oscaCmd := exec.Command("osascript", "-e", script)
		
		output, err := oscaCmd.CombinedOutput()
		if err != nil {
			log.Printf("Failed to stop Kanata: %v", err)
			log.Printf("Output: %s", string(output))
			return
		}
	}
	
	// Clean up tracked process if any
	if kanataProcess != nil && kanataProcess.Process != nil {
		kanataProcess.Process.Kill()
		kanataProcess = nil
	}
	
	log.Println("Kanata stopped")
}

func onExit() {
	// Clean up any running processes
	stopKanata()
	fmt.Println("Sheath menubar app exited")
}
