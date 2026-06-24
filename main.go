package main

import (
	"context"
	"embed"
	"log"
	"os"
	"path/filepath"
	"runtime"

	"github.com/wailsapp/wails/v2"
	"github.com/wailsapp/wails/v2/pkg/options"
	"github.com/wailsapp/wails/v2/pkg/options/assetserver"

	"popugai-agent/internal/agent"
	"popugai-agent/internal/manager"
)

//go:embed all:frontend/dist
var assets embed.FS

// App struct
type App struct {
	ctx     context.Context
	manager *manager.Manager
}

// NewApp creates a new App application struct
func NewApp(mgr *manager.Manager) *App {
	return &App{manager: mgr}
}

// startup is called when the app starts. The context is saved
// so we can call the runtime methods
func (a *App) startup(ctx context.Context) {
	a.ctx = ctx
}

func (a *App) ListKeys() ([]manager.KeyInfo, error) {
	return a.manager.ListKeys()
}

func (a *App) AddKey(sourcePath string, name string) error {
	return a.manager.AddKey(sourcePath, name)
}

func (a *App) DeleteKey(name string) error {
	return a.manager.DeleteKey(name)
}

func (a *App) RenameKey(oldName, newName string) error {
	return a.manager.RenameKey(oldName, newName)
}

func (a *App) ListConfiguredHosts() ([]manager.HostConfig, error) {
	return a.manager.ListConfiguredHosts()
}

func (a *App) AssignKeyToHost(hostPattern, keyPath string) error {
	return a.manager.AssignKeyToHost(hostPattern, keyPath)
}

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

	mgr, err := manager.NewManager()
	if err != nil {
		log.Fatalf("Failed to initialize manager: %v", err)
	}

	// Create an instance of the app structure
	app := NewApp(mgr)

	// Create application with options
	err = wails.Run(&options.App{
		Title:  "Popugai Agent",
		Width:  1024,
		Height: 768,
		AssetServer: &assetserver.Options{
			Assets: assets,
		},
		BackgroundColour: &options.RGBA{R: 27, G: 38, B: 54, A: 1},
		OnStartup:        app.startup,
		Bind: []interface{}{
			app,
		},
	})

	if err != nil {
		println("Error:", err.Error())
	}
}
