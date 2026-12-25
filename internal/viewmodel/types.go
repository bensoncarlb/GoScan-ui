// viewmodel is a package of reactive, binding-backed UI state
package viewmodel

import (
	"strings"

	"fyne.io/fyne/v2/data/binding"

	"github.com/bensoncarlb/GoScan-ui/internal/async"
	"github.com/bensoncarlb/GoScan-ui/internal/client"
	"github.com/bensoncarlb/GoScan/structs"
)

// Types tracks the list of configured Document Types reactively.
type Types struct {
	List    binding.StringList
	Loading binding.Bool
	Error   binding.String

	client   client.GoScanClient
	all      []structs.DocumentType
	filtered []structs.DocumentType
	query    string
}

// NewTypes returns a Types bound to the given API client.
func NewTypes(c client.GoScanClient) *Types {
	return &Types{
		List:    binding.NewStringList(),
		Loading: binding.NewBool(),
		Error:   binding.NewString(),
		client:  c,
	}
}

// Refresh fetches the Document Type list off-thread and updates the bindings.
func (t *Types) Refresh() {
	t.Loading.Set(true)
	t.Error.Set("")

	async.Do(t.client.GetDocumentTypes, func(rsp structs.RspGetDocumentTypes, err error) {
		t.Loading.Set(false)
		if err != nil {
			t.Error.Set(err.Error())
			return
		}
		t.all = rsp.DocumentTypes
		t.applyFilter()
	})
}

// SetQuery filters the list by the given search text.
func (t *Types) SetQuery(q string) {
	t.query = q
	t.applyFilter()
}

// DocumentTypeAt returns the DocumentType at the given filtered list index.
func (t *Types) DocumentTypeAt(idx int) (structs.DocumentType, bool) {
	if idx < 0 || idx >= len(t.filtered) {
		return structs.DocumentType{}, false
	}
	return t.filtered[idx], true
}

func (t *Types) applyFilter() {
	t.filtered = t.filtered[:0]
	for _, d := range t.all {
		if t.query == "" || strings.Contains(strings.ToLower(d.Title), strings.ToLower(t.query)) {
			t.filtered = append(t.filtered, d)
		}
	}

	titles := make([]string, len(t.filtered))
	for i, d := range t.filtered {
		titles[i] = d.Title
	}
	t.List.Set(titles)
}
