package main

import (
	"log"
	"os"
	"path/filepath"
	"runtime"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/app"

	"popugai-agent/internal/agent"
	"popugai-agent/internal/gui"
	"popugai-agent/internal/manager"
)

func main() {
	// Start SSH Agent Server in background
	srv := agent.NewServer()
	
	// Load existing keys
	err := srv.LoadKeys()
	if err != nil {
		log.Printf("Warning: Failed to load keys automatically: %v", err)
	}

	if runtime.GOOS == "windows" {
		err = srv.StartWindows()
	} else {
		homeDir, _ := os.UserHomeDir()
		socketPath := filepath.Join(homeDir, ".popugai-agent.sock")
		
		// Set SSH_AUTH_SOCK env variable for the duration of this process 
		// (Users will need to export this in their shell config)
		os.Setenv("SSH_AUTH_SOCK", socketPath)
		
		err = srv.StartUnix(socketPath)
	}

	if err != nil {
		log.Fatalf("Failed to start SSH agent: %v", err)
	}
	defer srv.Stop()

	// Initialize Fyne App
	a := app.NewWithID("com.popugai.agent")
	w := a.NewWindow("Popugai Agent")

	mgr, err := manager.NewManager()
	if err != nil {
		log.Fatalf("Failed to initialize manager: %v", err)
	}

	g := gui.NewGUI(a, w, mgr)
	w.SetContent(g.BuildUI())
	
	w.Resize(fyne.NewSize(600, 400))
	w.ShowAndRun()
}
