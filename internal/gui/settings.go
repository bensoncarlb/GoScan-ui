package gui

import (
	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/widget"
)

func (a *App) buildSettingsPane() fyne.CanvasObject {
	return container.NewCenter(widget.NewLabel("Settings coming soon"))
}
