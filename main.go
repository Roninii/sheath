package main

import (
	"fmt"
	"github.com/getlantern/systray"
)

func main() {
	systray.Run(onReady, onExit)
}

func onReady() {
	systray.SetTitle("Sheath")
	systray.SetTooltip("Sheath Menubar App")
	
	mShowMessage := systray.AddMenuItem("Show Message", "Display a test message")
	systray.AddSeparator()
	mQuit := systray.AddMenuItem("Quit", "Quit the application")
	
	go func() {
		for {
			select {
			case <-mShowMessage.ClickedCh:
				fmt.Println("Hello from Sheath menubar!")
			case <-mQuit.ClickedCh:
				systray.Quit()
			}
		}
	}()
}

func onExit() {
	fmt.Println("Sheath menubar app exited")
}