// viewmodel is a package of reactive, binding-backed UI state
package viewmodel

import (
	"strings"

	"fyne.io/fyne/v2/data/binding"

	"github.com/bensoncarlb/GoScan-ui/internal/async"
	"github.com/bensoncarlb/GoScan-ui/internal/client"
)

// Items tracks the list of processed items reactively.
type Items struct {
	List    binding.StringList
	Loading binding.Bool
	Error   binding.String

	client   client.GoScanClient
	all      []string
	filtered []string
	query    string
}

// NewItems returns an Items bound to the given API client.
func NewItems(c client.GoScanClient) *Items {
	return &Items{
		List:    binding.NewStringList(),
		Loading: binding.NewBool(),
		Error:   binding.NewString(),
		client:  c,
	}
}

// Refresh fetches the item list off-thread and updates the bindings.
func (i *Items) Refresh() {
	i.Loading.Set(true)
	i.Error.Set("")

	async.Do(i.client.GetItems, func(names []string, err error) {
		i.Loading.Set(false)
		if err != nil {
			i.Error.Set(err.Error())
			return
		}
		i.all = names
		i.applyFilter()
	})
}

// SetQuery filters the list by the given search text.
func (i *Items) SetQuery(q string) {
	i.query = q
	i.applyFilter()
}

// ItemAt returns the item name at the given filtered list index.
func (i *Items) ItemAt(idx int) (string, bool) {
	if idx < 0 || idx >= len(i.filtered) {
		return "", false
	}
	return i.filtered[idx], true
}

func (i *Items) applyFilter() {
	i.filtered = i.filtered[:0]
	for _, n := range i.all {
		if i.query == "" || strings.Contains(strings.ToLower(n), strings.ToLower(i.query)) {
			i.filtered = append(i.filtered, n)
		}
	}
	i.List.Set(i.filtered)
}
