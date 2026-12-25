// dialog is a package for creating and handling popup dialogs and any events that spawn from actions taken on them
// e.g. Yes/No confirmations
package dialog

import (
	"errors"

	"fyne.io/fyne/v2"
	fynedialog "fyne.io/fyne/v2/dialog"
)

// Confirm shows a yes/no confirmation dialog and invokes onConfirm if the
// user accepts.
func Confirm(parent fyne.Window, title, message string, onConfirm func()) {
	fynedialog.ShowConfirm(title, message, func(ok bool) {
		if ok && onConfirm != nil {
			onConfirm()
		}
	}, parent)
}

// Error shows an error dialog with the given message.
func Error(parent fyne.Window, message string) {
	fynedialog.ShowError(errors.New(message), parent)
}
