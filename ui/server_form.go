package ui

import (
	"strconv"

	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/widget"
	"github.com/google/uuid"
	"github.com/zhinea/ssh-port-forwardr/models"
)

func (mw *MainWindow) ShowServerForm(existing *models.Server) {
	nameEntry := widget.NewEntry()
	nameEntry.SetPlaceHolder("My Server")

	userEntry := widget.NewEntry()
	userEntry.SetPlaceHolder("username")

	hostEntry := widget.NewEntry()
	hostEntry.SetPlaceHolder("192.168.1.1")

	portEntry := widget.NewEntry()
	portEntry.SetText("22")

	authSelect := widget.NewSelect([]string{"password", "key"}, nil)
	authSelect.SetSelected("password")

	passEntry := widget.NewPasswordEntry()
	passEntry.SetPlaceHolder("Password")

	keyEntry := widget.NewEntry()
	keyEntry.SetPlaceHolder("/path/to/private/key")
	keyEntry.Hide()

	// Pre-fill if editing
	if existing != nil {
		nameEntry.SetText(existing.Name)
		userEntry.SetText(existing.User)
		hostEntry.SetText(existing.Host)
		portEntry.SetText(strconv.Itoa(existing.Port))
		authSelect.SetSelected(existing.AuthType)
		passEntry.SetText(existing.Password)
		keyEntry.SetText(existing.KeyPath)
	}

	authSelect.OnChanged = func(selected string) {
		if selected == "password" {
			passEntry.Show()
			keyEntry.Hide()
		} else {
			passEntry.Hide()
			keyEntry.Show()
		}
	}
	// Initial state for auth fields
	authSelect.OnChanged(authSelect.Selected)

	form := &widget.Form{
		Items: []*widget.FormItem{
			{Text: "Name", Widget: nameEntry},
			{Text: "User", Widget: userEntry},
			{Text: "Host", Widget: hostEntry},
			{Text: "Port", Widget: portEntry},
			{Text: "Auth Type", Widget: authSelect},
			{Text: "Password", Widget: passEntry},
			{Text: "Key Path", Widget: keyEntry},
		},
		OnSubmit: func() {
			port, _ := strconv.Atoi(portEntry.Text)

			srv := models.Server{
				Name:     nameEntry.Text,
				User:     userEntry.Text,
				Host:     hostEntry.Text,
				Port:     port,
				AuthType: authSelect.Selected,
				Password: passEntry.Text,
				KeyPath:  keyEntry.Text,
			}

			if existing != nil {
				srv.ID = existing.ID
				if mw.Storage.UpdateServer(srv) == nil {
					mw.Storage.SaveData()
					mw.ShowServerList()
				}
			} else {
				srv.ID = uuid.New().String()
				if mw.Storage.AddServer(srv) == nil {
					mw.Storage.SaveData()
					mw.ShowServerList()
				}
			}
		},
		OnCancel: func() {
			mw.ShowServerList()
		},
	}

	title := "Add New Server"
	if existing != nil {
		title = "Edit Server"
	}

	mw.Window.SetContent(container.NewVBox(
		widget.NewLabel(title),
		form,
	))
}
