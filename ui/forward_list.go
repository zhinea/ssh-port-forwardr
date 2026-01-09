package ui

import (
	"fmt"
	"image/color"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/dialog"
	"fyne.io/fyne/v2/layout"
	"fyne.io/fyne/v2/theme"
	"fyne.io/fyne/v2/widget"
	"github.com/zhinea/ssh-port-forwardr/models"
)

func (mw *MainWindow) ShowServerDetail(server models.Server) {
	forwards := mw.Storage.GetForwards(server.ID)

	list := widget.NewList(
		func() int {
			return len(forwards)
		},
		func() fyne.CanvasObject {
			// Layout:
			// [Local -> Remote]  (Status)  [Start] [Stop] [Edit] [Delete]

			label := widget.NewLabelWithStyle("", fyne.TextAlignLeading, fyne.TextStyle{Monospace: true})
			status := widget.NewLabel("")

			startBtn := widget.NewButton("Start", nil)
			startBtn.Importance = widget.HighImportance // Blue

			stopBtn := widget.NewButton("Stop", nil)
			stopBtn.Importance = widget.DangerImportance // Red

			editBtn := widget.NewButtonWithIcon("", theme.SettingsIcon(), nil)
			deleteBtn := widget.NewButtonWithIcon("", theme.DeleteIcon(), nil)

			// Actions container
			actions := container.NewHBox(startBtn, stopBtn, editBtn, deleteBtn)

			// Main content
			content := container.NewBorder(nil, nil, label, actions, container.NewCenter(status))

			bg := canvas.NewRectangle(color.Transparent)
			bg.StrokeColor = theme.DisabledColor()
			bg.StrokeWidth = 1
			bg.CornerRadius = 4

			wrapper := container.NewPadded(content)
			return container.NewStack(bg, wrapper)
		},
		func(i widget.ListItemID, o fyne.CanvasObject) {
			stack := o.(*fyne.Container)
			wrapper := stack.Objects[1].(*fyne.Container)
			border := wrapper.Objects[0].(*fyne.Container)

			label := border.Objects[1].(*widget.Label)     // Left
			actions := border.Objects[2].(*fyne.Container) // Right
			center := border.Objects[0].(*fyne.Container)  // Center
			status := center.Objects[0].(*widget.Label)

			startBtn := actions.Objects[0].(*widget.Button)
			stopBtn := actions.Objects[1].(*widget.Button)
			editBtn := actions.Objects[2].(*widget.Button)
			deleteBtn := actions.Objects[3].(*widget.Button)

			fwd := forwards[i]

			label.SetText(fmt.Sprintf("%d -> %s:%d", fwd.LocalPort, fwd.RemoteHost, fwd.RemotePort))

			// State Helper
			updateState := func() {
				_, active := mw.SSHManager.Tunnels[fwd.ID]
				if active {
					status.SetText("ACTIVE")
					// Greenish text if possible, or just text
					startBtn.Disable()
					stopBtn.Enable()
				} else {
					status.SetText("INACTIVE")
					startBtn.Enable()
					stopBtn.Disable()
				}
			}
			updateState()

			startBtn.OnTapped = func() {
				status.SetText("Connecting...")
				startBtn.Disable()
				stopBtn.Disable()

				go func() {
					err := mw.SSHManager.StartTunnel(server, fwd)
					if err != nil {
						dialog.ShowError(err, mw.Window)
						status.SetText("ERROR")
						startBtn.Enable()
					} else {
						updateState()
					}
				}()
			}

			stopBtn.OnTapped = func() {
				err := mw.SSHManager.StopTunnel(fwd.ID)
				if err != nil {
					dialog.ShowError(err, mw.Window)
				}
				updateState()
			}

			editBtn.OnTapped = func() {
				mw.ShowForwardForm(server, &fwd)
			}

			deleteBtn.OnTapped = func() {
				dialog.ShowConfirm("Delete Forward", "Are you sure?", func(confirm bool) {
					if confirm {
						// Stop if active
						if _, active := mw.SSHManager.Tunnels[fwd.ID]; active {
							mw.SSHManager.StopTunnel(fwd.ID)
						}
						mw.Storage.DeleteForward(server.ID, fwd.ID)
						mw.Storage.SaveData()
						mw.ShowServerDetail(server)
					}
				}, mw.Window)
			}
		},
	)

	addBtn := widget.NewButtonWithIcon("Add Forward", theme.ContentAddIcon(), func() {
		mw.ShowForwardForm(server, nil)
	})

	backBtn := widget.NewButtonWithIcon("Back", theme.NavigateBackIcon(), func() {
		mw.ShowServerList()
	})

	title := widget.NewLabel(fmt.Sprintf("Server: %s", server.Name))
	title.TextStyle = fyne.TextStyle{Bold: true, Monospace: true}

	topBar := container.NewHBox(backBtn, layout.NewSpacer(), title, layout.NewSpacer(), addBtn)
	topContainer := container.NewVBox(topBar, widget.NewSeparator())

	mw.Window.SetContent(container.NewBorder(container.NewPadded(topContainer), nil, nil, nil, list))
}
