package ui

import (
	"strconv"

	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/widget"
	"github.com/google/uuid"
	"github.com/zhinea/ssh-port-forwardr/models"
)

func (mw *MainWindow) ShowForwardForm(server models.Server, existing *models.ForwardConfig) {
	localPortEntry := widget.NewEntry()
	localPortEntry.SetPlaceHolder("5432")

	remoteHostEntry := widget.NewEntry()
	remoteHostEntry.SetText("127.0.0.1")

	remotePortEntry := widget.NewEntry()
	remotePortEntry.SetPlaceHolder("5432")

	if existing != nil {
		localPortEntry.SetText(strconv.Itoa(existing.LocalPort))
		remoteHostEntry.SetText(existing.RemoteHost)
		remotePortEntry.SetText(strconv.Itoa(existing.RemotePort))
	}

	form := &widget.Form{
		Items: []*widget.FormItem{
			{Text: "Local Port", Widget: localPortEntry},
			{Text: "Remote Host", Widget: remoteHostEntry},
			{Text: "Remote Port", Widget: remotePortEntry},
		},
		OnSubmit: func() {
			lPort, _ := strconv.Atoi(localPortEntry.Text)
			rPort, _ := strconv.Atoi(remotePortEntry.Text)

			fwd := models.ForwardConfig{
				ServerID:   server.ID,
				LocalPort:  lPort,
				RemoteHost: remoteHostEntry.Text,
				RemotePort: rPort,
			}

			if existing != nil {
				fwd.ID = existing.ID
				if mw.Storage.UpdateForward(fwd) == nil {
					mw.Storage.SaveData()
					mw.ShowServerDetail(server)
				}
			} else {
				fwd.ID = uuid.New().String()
				if mw.Storage.AddForward(fwd) == nil {
					mw.Storage.SaveData()
					mw.ShowServerDetail(server)
				}
			}
		},
		OnCancel: func() {
			mw.ShowServerDetail(server)
		},
	}

	title := "Add Port Forward"
	if existing != nil {
		title = "Edit Port Forward"
	}

	mw.Window.SetContent(container.NewVBox(
		widget.NewLabel(title),
		form,
	))
}
