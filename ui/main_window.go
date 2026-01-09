package ui

import (
	"fmt"
	"image/color"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/dialog"
	"fyne.io/fyne/v2/layout"
	"fyne.io/fyne/v2/widget"
	"github.com/zhinea/ssh-port-forwardr/logger"
	"github.com/zhinea/ssh-port-forwardr/ssh"
	"github.com/zhinea/ssh-port-forwardr/storage"
)

type MainWindow struct {
	App        fyne.App
	Window     fyne.Window
	Storage    *storage.Storage
	SSHManager *ssh.Manager
	Logger     *logger.Logger

	// UI Elements
	logEntry *widget.Entry
}

func NewMainWindow(app fyne.App, w fyne.Window, s *storage.Storage, sm *ssh.Manager, log *logger.Logger) *MainWindow {
	mw := &MainWindow{
		App:        app,
		Window:     w,
		Storage:    s,
		SSHManager: sm,
		Logger:     log,
	}

	// Initialize Log Entry once
	mw.logEntry = widget.NewMultiLineEntry()
	mw.logEntry.TextStyle = fyne.TextStyle{Monospace: true}
	mw.logEntry.Disable() // Read-only

	// Setup Logger Callback
	log.SetCallback(func(msg string) {
		if mw.logEntry != nil {
			mw.logEntry.Append(msg)
			mw.logEntry.Refresh() // Scroll/Refresh
		}
	})

	return mw
}

func (mw *MainWindow) ShowServerList() {
	// 1. Logs Tab Content
	// mw.logEntry is now initialized in NewMainWindow

	// 2. Servers Tab Content
	// ... logic from old ShowServerList ...

	servers := mw.Storage.GetServers()

	srvList := widget.NewList(
		func() int {
			return len(servers)
		},
		func() fyne.CanvasObject {
			// Card-like container
			nameLabel := widget.NewLabelWithStyle("", fyne.TextAlignLeading, fyne.TextStyle{Bold: true})
			hostLabel := widget.NewLabel("")
			hostLabel.TextStyle = fyne.TextStyle{Italic: true}

			editBtn := widget.NewButton("Edit", nil)     // Use text for now to be safe or icon
			deleteBtn := widget.NewButton("Delete", nil) // Icons if imports are right

			header := container.NewHBox(nameLabel, layout.NewSpacer(), editBtn, deleteBtn)
			content := container.NewVBox(header, hostLabel)

			card := container.NewPadded(content)
			bg := canvas.NewRectangle(color.Transparent)
			bg.StrokeColor = color.Gray{Y: 0x80} // fallback
			bg.StrokeWidth = 1
			bg.CornerRadius = 4

			return container.NewStack(bg, card)
		},
		func(i widget.ListItemID, o fyne.CanvasObject) {
			stack := o.(*fyne.Container)
			padded := stack.Objects[1].(*fyne.Container)
			vbox := padded.Objects[0].(*fyne.Container)
			header := vbox.Objects[0].(*fyne.Container)

			nameLabel := header.Objects[0].(*widget.Label)
			editBtn := header.Objects[2].(*widget.Button)
			deleteBtn := header.Objects[3].(*widget.Button)

			hostLabel := vbox.Objects[1].(*widget.Label)

			srv := servers[i]
			nameLabel.SetText(srv.Name)
			hostLabel.SetText(fmt.Sprintf("%s@%s:%d", srv.User, srv.Host, srv.Port))

			editBtn.OnTapped = func() {
				mw.ShowServerForm(&srv)
			}

			deleteBtn.OnTapped = func() {
				dialog.ShowConfirm("Delete Server", "Are you sure?", func(confirm bool) {
					if confirm {
						mw.Storage.DeleteServer(srv.ID)
						mw.Storage.SaveData()
						mw.ShowServerList() // Refresh whole view
					}
				}, mw.Window)
			}
		},
	)

	srvList.OnSelected = func(id widget.ListItemID) {
		mw.ShowServerDetail(servers[id])
	}

	addBtn := widget.NewButton("Add Server", func() {
		mw.ShowServerForm(nil)
	})

	serverTabContent := container.NewBorder(nil, container.NewPadded(addBtn), nil, nil, srvList)

	// Create Tabs
	tabs := container.NewAppTabs(
		container.NewTabItem("Servers", serverTabContent),
		container.NewTabItem("Logs", container.NewScroll(mw.logEntry)),
	)

	tabs.SetTabLocation(container.TabLocationTop)

	mw.Window.SetContent(tabs)
}
