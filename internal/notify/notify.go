// notify is a package for showing transient toast notifications
package notify

import (
	"time"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/theme"
	"fyne.io/fyne/v2/widget"
)

// Toaster shows transient toast messages over a window.
type Toaster struct {
	win fyne.Window
}

// NewToaster returns a Toaster bound to the given window.
func NewToaster(win fyne.Window) *Toaster {
	return &Toaster{win: win}
}

// Show displays a toast message that auto-hides after a short delay.
func (t *Toaster) Show(message string) {
	label := widget.NewLabel(message)
	label.Alignment = fyne.TextAlignCenter
	label.Wrapping = fyne.TextWrapWord

	bg := canvas.NewRectangle(theme.Color(theme.ColorNameOverlayBackground))
	content := container.NewStack(bg, container.NewPadded(label))

	popup := widget.NewPopUp(content, t.win.Canvas())
	popup.Show()

	go func() {
		time.Sleep(3 * time.Second)
		fyne.Do(popup.Hide)
	}()
}
