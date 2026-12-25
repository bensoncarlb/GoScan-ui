package gui

import (
	"fmt"
	"strings"
	"time"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/theme"
	"fyne.io/fyne/v2/widget"

	"github.com/bensoncarlb/GoScan-ui/internal/async"
	"github.com/bensoncarlb/GoScan-ui/internal/client"
)

func (a *App) buildSettingsPane() fyne.CanvasObject {
	urlEntry := widget.NewEntry()
	urlEntry.SetText(a.config.ServerURL)

	status := widget.NewLabel("")

	test := widget.NewButtonWithIcon("Test Connection", theme.ViewRefreshIcon(), func() {
		status.SetText("Testing...")
		testClient := client.New(urlEntry.Text)

		async.Do(func() (time.Duration, error) {
			start := time.Now()
			err := testClient.Ping()
			return time.Since(start), err
		}, func(latency time.Duration, err error) {
			if err != nil {
				status.SetText("Failed: " + err.Error())
			} else {
				status.SetText(fmt.Sprintf("Connected (%s)", latency.Round(time.Millisecond)))
			}
		})
	})

	save := widget.NewButtonWithIcon("Save", theme.DocumentSaveIcon(), func() {
		url := strings.TrimSpace(urlEntry.Text)
		if url == "" {
			status.SetText("Server URL cannot be empty")
			return
		}

		a.config.ServerURL = url
		if err := a.config.Save(); err != nil {
			status.SetText("Failed to save: " + err.Error())
			return
		}

		a.client.SetBaseURL(url)
		a.statusVM.Refresh()
		status.SetText("Saved")
	})

	form := &widget.Form{
		Items: []*widget.FormItem{
			{Text: "Server URL", Widget: urlEntry},
		},
	}

	return container.NewVBox(
		widget.NewLabelWithStyle("Settings", fyne.TextAlignLeading, fyne.TextStyle{Bold: true}),
		form,
		container.NewHBox(test, save),
		status,
	)
}
