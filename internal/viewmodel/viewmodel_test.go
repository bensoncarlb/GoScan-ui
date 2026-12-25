package viewmodel

import (
	"os"
	"testing"

	"fyne.io/fyne/v2/test"

	"github.com/bensoncarlb/GoScan/structs"
)

// fakeClient is a minimal in-memory implementation of client.GoScanClient.
type fakeClient struct {
	items       []string
	itemsErr    error
	docTypes    structs.RspGetDocumentTypes
	docTypesErr error
	pingErr     error
}

func (f *fakeClient) Ping() error { return f.pingErr }

func (f *fakeClient) GetItems() ([]string, error) { return f.items, f.itemsErr }

func (f *fakeClient) RetrieveItem(name string) (structs.RspRetrieveItem, error) {
	return structs.RspRetrieveItem{}, nil
}

func (f *fakeClient) GetDocumentTypes() (structs.RspGetDocumentTypes, error) {
	return f.docTypes, f.docTypesErr
}

func (f *fakeClient) AddDocumentType(doc structs.DocumentType) error { return nil }

func (f *fakeClient) DeleteDocumentType(identifier string) error { return nil }

func TestMain(m *testing.M) {
	test.NewApp()
	os.Exit(m.Run())
}

func TestNewItems_InitialState(t *testing.T) {
	i := NewItems(&fakeClient{})
	if i.List.Length() != 0 {
		t.Fatalf("List.Length() = %d, want 0", i.List.Length())
	}
	if l, _ := i.Loading.Get(); l {
		t.Fatal("Loading = true, want false")
	}
	if e, _ := i.Error.Get(); e != "" {
		t.Fatalf("Error = %q, want empty", e)
	}
}

func TestItems_SetQuery_Filters(t *testing.T) {
	i := NewItems(&fakeClient{})
	i.all = []string{"Alpha", "beta", "alphabet", "gamma"}

	i.SetQuery("alp")
	got, _ := i.List.Get()
	want := []string{"Alpha", "alphabet"}
	if len(got) != len(want) {
		t.Fatalf("filtered %d items, want %d", len(got), len(want))
	}
	for idx := range want {
		if got[idx] != want[idx] {
			t.Fatalf("filtered[%d] = %q, want %q", idx, got[idx], want[idx])
		}
	}
}

func TestItems_SetQuery_Empty(t *testing.T) {
	i := NewItems(&fakeClient{})
	i.all = []string{"a", "b", "c"}
	i.SetQuery("")
	got, _ := i.List.Get()
	if len(got) != 3 {
		t.Fatalf("filtered %d items, want 3", len(got))
	}
}

func TestItems_ItemAt(t *testing.T) {
	i := NewItems(&fakeClient{})
	i.filtered = []string{"a", "b", "c"}

	if got, ok := i.ItemAt(1); !ok || got != "b" {
		t.Fatalf("ItemAt(1) = %q, %v; want b, true", got, ok)
	}
	if _, ok := i.ItemAt(-1); ok {
		t.Fatal("ItemAt(-1) should be out of bounds")
	}
	if _, ok := i.ItemAt(3); ok {
		t.Fatal("ItemAt(3) should be out of bounds")
	}
}

func TestNewTypes_InitialState(t *testing.T) {
	ts := NewTypes(&fakeClient{})
	if ts.List.Length() != 0 {
		t.Fatalf("List.Length() = %d, want 0", ts.List.Length())
	}
}

func TestTypes_SetQuery_Filters(t *testing.T) {
	ts := NewTypes(&fakeClient{})
	ts.all = []structs.DocumentType{
		{Title: "Invoice", Identifier: "invoice"},
		{Title: "Receipt", Identifier: "receipt"},
		{Title: "Invoice2", Identifier: "invoice2"},
	}

	ts.SetQuery("invoice")
	got, _ := ts.List.Get()
	want := []string{"Invoice", "Invoice2"}
	if len(got) != len(want) {
		t.Fatalf("filtered %d titles, want %d", len(got), len(want))
	}
	for idx := range want {
		if got[idx] != want[idx] {
			t.Fatalf("filtered[%d] = %q, want %q", idx, got[idx], want[idx])
		}
	}
}

func TestTypes_DocumentTypeAt(t *testing.T) {
	ts := NewTypes(&fakeClient{})
	ts.filtered = []structs.DocumentType{
		{Title: "A", Identifier: "a"},
		{Title: "B", Identifier: "b"},
	}

	doc, ok := ts.DocumentTypeAt(1)
	if !ok || doc.Identifier != "b" {
		t.Fatalf("DocumentTypeAt(1) = %+v, %v; want identifier b", doc, ok)
	}
	if _, ok := ts.DocumentTypeAt(5); ok {
		t.Fatal("DocumentTypeAt(5) should be out of bounds")
	}
}

func TestNewStatus_InitialState(t *testing.T) {
	s := NewStatus(&fakeClient{})
	if msg, _ := s.Message.Get(); msg != "Checking..." {
		t.Fatalf("Message = %q, want %q", msg, "Checking...")
	}
	if connected, _ := s.Connected.Get(); connected {
		t.Fatal("Connected = true, want false")
	}
}
