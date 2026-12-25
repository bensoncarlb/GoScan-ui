package client

import (
	"encoding/json"
	"errors"
	"image"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/bensoncarlb/GoScan/structs"
)

func TestStatusError_Error(t *testing.T) {
	e := &StatusError{Code: 500}
	want := "Server responded with unexpected code: 500"
	if e.Error() != want {
		t.Fatalf("Error() = %q, want %q", e.Error(), want)
	}
}

func TestPing_Success(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/ping" {
			t.Errorf("unexpected path %q", r.URL.Path)
		}
		w.WriteHeader(http.StatusOK)
	}))
	defer srv.Close()

	c := New(srv.URL)
	if err := c.Ping(); err != nil {
		t.Fatalf("Ping() error: %v", err)
	}
}

func TestPing_UnexpectedStatus(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusInternalServerError)
	}))
	defer srv.Close()

	c := New(srv.URL)
	err := c.Ping()
	var se *StatusError
	if !errors.As(err, &se) {
		t.Fatalf("Ping() = %v, want *StatusError", err)
	}
	if se.Code != http.StatusInternalServerError {
		t.Fatalf("StatusError.Code = %d, want %d", se.Code, http.StatusInternalServerError)
	}
}

func TestPing_ConnectionError(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {}))
	url := srv.URL
	srv.Close()

	c := New(url)
	if err := c.Ping(); err == nil {
		t.Fatal("Ping() expected connection error, got nil")
	}
}

func TestGetItems(t *testing.T) {
	want := []string{"a", "b", "c"}
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/getitems" {
			t.Errorf("unexpected path %q", r.URL.Path)
		}
		json.NewEncoder(w).Encode(structs.RspGetItems{Items: want})
	}))
	defer srv.Close()

	c := New(srv.URL)
	got, err := c.GetItems()
	if err != nil {
		t.Fatalf("GetItems() error: %v", err)
	}
	if len(got) != len(want) {
		t.Fatalf("GetItems() returned %d items, want %d", len(got), len(want))
	}
	for i := range want {
		if got[i] != want[i] {
			t.Fatalf("GetItems()[%d] = %q, want %q", i, got[i], want[i])
		}
	}
}

func TestGetItems_InvalidJSON(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Write([]byte("not json"))
	}))
	defer srv.Close()

	c := New(srv.URL)
	if _, err := c.GetItems(); err == nil {
		t.Fatal("GetItems() expected error for invalid JSON, got nil")
	}
}

func TestRetrieveItem(t *testing.T) {
	want := structs.RspRetrieveItem{
		Fields:  map[string]string{"name": "value"},
		ImgData: []byte{1, 2, 3},
	}
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var req structs.ReqRetrieveItem
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			t.Errorf("decode request: %v", err)
		}
		if req.ItemName != "doc1" {
			t.Errorf("ReqRetrieveItem.ItemName = %q, want %q", req.ItemName, "doc1")
		}
		json.NewEncoder(w).Encode(want)
	}))
	defer srv.Close()

	c := New(srv.URL)
	got, err := c.RetrieveItem("doc1")
	if err != nil {
		t.Fatalf("RetrieveItem() error: %v", err)
	}
	if got.Fields["name"] != "value" {
		t.Fatalf("Fields[\"name\"] = %q, want %q", got.Fields["name"], "value")
	}
	if len(got.ImgData) != 3 {
		t.Fatalf("len(ImgData) = %d, want 3", len(got.ImgData))
	}
}

func TestGetDocumentTypes(t *testing.T) {
	want := structs.RspGetDocumentTypes{
		DocumentTypes: []structs.DocumentType{
			{Title: "T1", Identifier: "t1"},
			{Title: "T2", Identifier: "t2"},
		},
	}
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/getdoctypes" {
			t.Errorf("unexpected path %q", r.URL.Path)
		}
		json.NewEncoder(w).Encode(want)
	}))
	defer srv.Close()

	c := New(srv.URL)
	got, err := c.GetDocumentTypes()
	if err != nil {
		t.Fatalf("GetDocumentTypes() error: %v", err)
	}
	if len(got.DocumentTypes) != 2 {
		t.Fatalf("GetDocumentTypes() returned %d types, want 2", len(got.DocumentTypes))
	}
	if got.DocumentTypes[0].Identifier != "t1" {
		t.Fatalf("DocumentTypes[0].Identifier = %q, want %q", got.DocumentTypes[0].Identifier, "t1")
	}
}

func validDoc() structs.DocumentType {
	return structs.DocumentType{
		Title:      "T",
		Identifier: "t",
		Regions: []structs.DocumentRegion{
			{FieldName: "f", RegionTitle: "f", Region: image.Rect(0, 0, 10, 10)},
		},
	}
}

func TestAddDocumentType_Invalid(t *testing.T) {
	c := New("http://example.com")
	if err := c.AddDocumentType(structs.DocumentType{}); err == nil {
		t.Fatal("AddDocumentType() expected error for invalid doc, got nil")
	}
}

func TestAddDocumentType_Success(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/adddoctype" {
			t.Errorf("unexpected path %q", r.URL.Path)
		}
		w.WriteHeader(http.StatusAccepted)
	}))
	defer srv.Close()

	c := New(srv.URL)
	if err := c.AddDocumentType(validDoc()); err != nil {
		t.Fatalf("AddDocumentType() error: %v", err)
	}
}

func TestAddDocumentType_UnexpectedStatus(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusBadRequest)
	}))
	defer srv.Close()

	c := New(srv.URL)
	err := c.AddDocumentType(validDoc())
	var se *StatusError
	if !errors.As(err, &se) {
		t.Fatalf("AddDocumentType() = %v, want *StatusError", err)
	}
	if se.Code != http.StatusBadRequest {
		t.Fatalf("StatusError.Code = %d, want %d", se.Code, http.StatusBadRequest)
	}
}

func TestDeleteDocumentType(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/deletedoctype" {
			t.Errorf("unexpected path %q", r.URL.Path)
		}
		var req structs.ReqDeleteDocumentType
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			t.Errorf("decode request: %v", err)
		}
		if req.DocumentType != "t1" {
			t.Errorf("ReqDeleteDocumentType.DocumentType = %q, want %q", req.DocumentType, "t1")
		}
		w.WriteHeader(http.StatusOK)
	}))
	defer srv.Close()

	c := New(srv.URL)
	if err := c.DeleteDocumentType("t1"); err != nil {
		t.Fatalf("DeleteDocumentType() error: %v", err)
	}
}

func TestSetBaseURL(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
	}))
	defer srv.Close()

	c := New("http://old.example.com")
	c.SetBaseURL(srv.URL)
	if err := c.Ping(); err != nil {
		t.Fatalf("Ping() after SetBaseURL error: %v", err)
	}
}
