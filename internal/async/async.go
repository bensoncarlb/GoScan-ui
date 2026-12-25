// async is a package of helpers for running work off the UI thread
package async

import "fyne.io/fyne/v2"

// Do runs fn on a background goroutine and delivers its result to onDone on
// the UI thread, keeping the interface responsive during I/O.
func Do[T any](fn func() (T, error), onDone func(T, error)) {
	go func() {
		result, err := fn()
		fyne.Do(func() {
			onDone(result, err)
		})
	}()
}

// Run executes fn on a background goroutine and invokes onDone on the UI
// thread when it completes.
func Run(fn func(), onDone func()) {
	go func() {
		fn()
		fyne.Do(onDone)
	}()
}
