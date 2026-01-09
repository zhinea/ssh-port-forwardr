package main

import (
	"log"
	"os"
	"path/filepath"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/app"
	"github.com/zhinea/ssh-port-forwardr/logger"
	"github.com/zhinea/ssh-port-forwardr/ssh"
	"github.com/zhinea/ssh-port-forwardr/storage"
	mytheme "github.com/zhinea/ssh-port-forwardr/theme"
	"github.com/zhinea/ssh-port-forwardr/ui"
)

func main() {
	a := app.NewWithID("com.zhinea.sshportforwardr")
	a.Settings().SetTheme(&mytheme.MyTheme{})
	w := a.NewWindow("SSH Port Forwardr")

	// Store data in user config dir
	configDir, err := os.UserConfigDir()
	if err != nil {
		log.Println("Could not find user config dir, using current dir")
		configDir = "."
	}
	dataPath := filepath.Join(configDir, "ssh-forwardr", "data.json")

	store, err := storage.NewStorage(dataPath)
	if err != nil {
		log.Fatal("Failed to load storage:", err)
	}

	// Init Logger
	appLog := logger.NewLogger()

	sshManager := ssh.NewManager(appLog)

	mainWindow := ui.NewMainWindow(a, w, store, sshManager, appLog)
	mainWindow.ShowServerList()

	w.Resize(fyne.NewSize(600, 500)) // Slightly wider for tabs
	w.ShowAndRun()
}
