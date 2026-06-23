package gui

import (
	"fmt"
	"path/filepath"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/dialog"
	"fyne.io/fyne/v2/widget"
	"popugai-agent/internal/manager"
)

type GUI struct {
	app     fyne.App
	window  fyne.Window
	manager *manager.Manager
}

func NewGUI(app fyne.App, window fyne.Window, mgr *manager.Manager) *GUI {
	return &GUI{
		app:     app,
		window:  window,
		manager: mgr,
	}
}

func (g *GUI) BuildUI() fyne.CanvasObject {
	keysTab := g.buildKeysTab()
	connTab := g.buildConnectionsTab()

	tabs := container.NewAppTabs(
		container.NewTabItem("Keys", keysTab),
		container.NewTabItem("Connections", connTab),
	)

	return tabs
}

func (g *GUI) buildKeysTab() fyne.CanvasObject {
	keysList := widget.NewList(
		func() int { return 0 },
		func() fyne.CanvasObject { return widget.NewLabel("Template") },
		func(i widget.ListItemID, o fyne.CanvasObject) {},
	)

	var currentKeys []manager.KeyInfo

	refreshList := func() {
		keys, err := g.manager.ListKeys()
		if err != nil {
			dialog.ShowError(err, g.window)
			return
		}
		currentKeys = keys
		keysList.Length = func() int { return len(currentKeys) }
		keysList.UpdateItem = func(i widget.ListItemID, o fyne.CanvasObject) {
			o.(*widget.Label).SetText(currentKeys[i].Name)
		}
		keysList.Refresh()
	}

	keysList.OnSelected = func(id widget.ListItemID) {
		// Could show details
	}

	btnAdd := widget.NewButton("Add Key", func() {
		fd := dialog.NewFileOpen(func(reader fyne.URIReadCloser, err error) {
			if err != nil || reader == nil {
				return
			}
			path := reader.URI().Path()
			name := filepath.Base(path)
			
			entry := widget.NewEntry()
			entry.SetText(name)
			dialog.ShowForm("Name new key", "Save", "Cancel", []*widget.FormItem{
				widget.NewFormItem("Name", entry),
			}, func(b bool) {
				if b {
					err := g.manager.AddKey(path, entry.Text)
					if err != nil {
						dialog.ShowError(err, g.window)
					} else {
						refreshList()
					}
				}
			}, g.window)

		}, g.window)
		fd.Show()
	})

	btnDelete := widget.NewButton("Delete Key", func() {
		entry := widget.NewEntry()
		dialog.ShowForm("Delete Key", "Delete", "Cancel", []*widget.FormItem{
			widget.NewFormItem("Name", entry),
		}, func(b bool) {
			if b {
				err := g.manager.DeleteKey(entry.Text)
				if err != nil {
					dialog.ShowError(err, g.window)
				} else {
					refreshList()
				}
			}
		}, g.window)
	})

	buttons := container.NewHBox(btnAdd, btnDelete)

	refreshList()

	return container.NewBorder(nil, buttons, nil, nil, keysList)
}

func (g *GUI) buildConnectionsTab() fyne.CanvasObject {
	hostsList := widget.NewList(
		func() int { return 0 },
		func() fyne.CanvasObject { return widget.NewLabel("Template") },
		func(i widget.ListItemID, o fyne.CanvasObject) {},
	)

	var currentHosts []manager.HostConfig

	refreshList := func() {
		hosts, err := g.manager.ListConfiguredHosts()
		if err != nil {
			dialog.ShowError(err, g.window)
			return
		}
		currentHosts = hosts
		hostsList.Length = func() int { return len(currentHosts) }
		hostsList.UpdateItem = func(i widget.ListItemID, o fyne.CanvasObject) {
			h := currentHosts[i]
			text := fmt.Sprintf("%s (Key: %s)", h.Host, h.IdentityFile)
			if h.IdentityFile == "" {
				text = fmt.Sprintf("%s (Default)", h.Host)
			}
			o.(*widget.Label).SetText(text)
		}
		hostsList.Refresh()
	}

	btnAssign := widget.NewButton("Assign Key to Host", func() {
		hostEntry := widget.NewEntry()
		keyEntry := widget.NewEntry()
		
		dialog.ShowForm("Assign Key", "Save", "Cancel", []*widget.FormItem{
			widget.NewFormItem("Host", hostEntry),
			widget.NewFormItem("Key Path (~/.ssh/id_rsa)", keyEntry),
		}, func(b bool) {
			if b {
				err := g.manager.AssignKeyToHost(hostEntry.Text, keyEntry.Text)
				if err != nil {
					dialog.ShowError(err, g.window)
				} else {
					refreshList()
				}
			}
		}, g.window)
	})

	buttons := container.NewHBox(btnAssign)

	refreshList()

	return container.NewBorder(nil, buttons, nil, nil, hostsList)
}
