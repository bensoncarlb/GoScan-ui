package gui

import (
	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/data/binding"
	"fyne.io/fyne/v2/theme"
	"fyne.io/fyne/v2/widget"
)

func (a *App) buildStatusPane() fyne.CanvasObject {
	icon := widget.NewIcon(theme.ConfirmIcon())
	message := widget.NewLabelWithData(a.statusVM.Message)
	lastCheck := widget.NewLabelWithData(a.statusVM.LastCheck)

	a.statusVM.Connected.AddListener(binding.NewDataListener(func() {
		connected, _ := a.statusVM.Connected.Get()
		if connected {
			icon.SetResource(theme.ConfirmIcon())
		} else {
			icon.SetResource(theme.CancelIcon())
		}
	}))

	retry := widget.NewButtonWithIcon("Retry now", theme.ViewRefreshIcon(), func() {
		a.statusVM.Refresh()
	})

	return container.NewCenter(container.NewVBox(
		icon,
		message,
		lastCheck,
		retry,
	))
}
