// viewmodel is a package of reactive, binding-backed UI state
package viewmodel

import (
	"fmt"
	"time"

	"fyne.io/fyne/v2/data/binding"

	"github.com/bensoncarlb/GoScan-ui/internal/async"
	"github.com/bensoncarlb/GoScan-ui/internal/client"
)

// Status tracks the server connection state reactively.
type Status struct {
	Connected binding.Bool
	Message   binding.String
	LastCheck binding.String

	client client.GoScanClient
}

// NewStatus returns a Status bound to the given API client.
func NewStatus(c client.GoScanClient) *Status {
	s := &Status{
		Connected: binding.NewBool(),
		Message:   binding.NewString(),
		LastCheck: binding.NewString(),
		client:    c,
	}
	s.Message.Set("Checking...")
	return s
}

// Refresh pings the server off-thread and updates the bindings.
func (s *Status) Refresh() {
	async.Do(func() (time.Duration, error) {
		start := time.Now()
		err := s.client.Ping()
		return time.Since(start), err
	}, func(latency time.Duration, err error) {
		if err != nil {
			s.Connected.Set(false)
			s.Message.Set("Disconnected: " + err.Error())
		} else {
			s.Connected.Set(true)
			s.Message.Set(fmt.Sprintf("Connected (%s)", latency.Round(time.Millisecond)))
		}
		s.LastCheck.Set(time.Now().Format("15:04:05"))
	})
}
