// client is a package for communicating with a GoScan server over HTTP
package client

import (
	"bytes"
	"encoding/json"
	"fmt"
	"net/http"
	"time"

	"github.com/bensoncarlb/GoScan/structs"
)

// GoScanClient is the interface the UI packages depend on, allowing a fake
// implementation to be substituted in tests.
type GoScanClient interface {
	Ping() error
	GetItems() ([]string, error)
	RetrieveItem(name string) (structs.RspRetrieveItem, error)
	GetDocumentTypes() (structs.RspGetDocumentTypes, error)
	AddDocumentType(doc structs.DocumentType) error
	DeleteDocumentType(identifier string) error
}

// StatusError indicates the server responded with an unexpected status code.
type StatusError struct {
	Code int
}

func (e *StatusError) Error() string {
	return fmt.Sprintf("Server responded with unexpected code: %d", e.Code)
}

// Client is an HTTP client for the GoScan server API.
type Client struct {
	baseURL string
	http    *http.Client
}

// New returns a Client targeting the given server base URL.
func New(baseURL string) *Client {
	return &Client{
		baseURL: baseURL,
		http:    &http.Client{Timeout: 10 * time.Second},
	}
}

// SetBaseURL updates the server base URL the client targets.
func (c *Client) SetBaseURL(url string) {
	c.baseURL = url
}

// Ping checks that the server's /ping endpoint is reachable.
func (c *Client) Ping() error {
	res, err := c.http.Get(c.baseURL + "/ping")
	if err != nil {
		return err
	}
	defer res.Body.Close()

	if res.StatusCode != http.StatusOK {
		return &StatusError{Code: res.StatusCode}
	}
	return nil
}

// GetItems returns the list of currently processed items.
func (c *Client) GetItems() ([]string, error) {
	res, err := c.http.Get(c.baseURL + "/getitems")
	if err != nil {
		return nil, err
	}
	defer res.Body.Close()

	var rsp structs.RspGetItems
	if err := json.NewDecoder(res.Body).Decode(&rsp); err != nil {
		return nil, err
	}
	return rsp.Items, nil
}

// RetrieveItem returns the fields and image data for a processed item.
func (c *Client) RetrieveItem(name string) (structs.RspRetrieveItem, error) {
	req := structs.ReqRetrieveItem{ItemName: name}
	b, err := json.Marshal(req)
	if err != nil {
		return structs.RspRetrieveItem{}, err
	}

	res, err := c.http.Post(c.baseURL+"/retrieveitem", "application/json", bytes.NewReader(b))
	if err != nil {
		return structs.RspRetrieveItem{}, err
	}
	defer res.Body.Close()

	var doc structs.RspRetrieveItem
	if err := json.NewDecoder(res.Body).Decode(&doc); err != nil {
		return structs.RspRetrieveItem{}, err
	}
	return doc, nil
}

// GetDocumentTypes returns the list of configured Document Types.
func (c *Client) GetDocumentTypes() (structs.RspGetDocumentTypes, error) {
	res, err := c.http.Get(c.baseURL + "/getdoctypes")
	if err != nil {
		return structs.RspGetDocumentTypes{}, err
	}
	defer res.Body.Close()

	var rsp structs.RspGetDocumentTypes
	if err := json.NewDecoder(res.Body).Decode(&rsp); err != nil {
		return structs.RspGetDocumentTypes{}, err
	}
	return rsp, nil
}

// AddDocumentType saves a new Document Type to the server.
func (c *Client) AddDocumentType(doc structs.DocumentType) error {
	if !doc.IsValid() {
		return fmt.Errorf("invalid document type")
	}

	b, err := json.Marshal(doc)
	if err != nil {
		return err
	}

	res, err := c.http.Post(c.baseURL+"/adddoctype", "application/json", bytes.NewReader(b))
	if err != nil {
		return err
	}
	defer res.Body.Close()

	if res.StatusCode != http.StatusAccepted {
		return &StatusError{Code: res.StatusCode}
	}
	return nil
}

// DeleteDocumentType removes a Document Type from the server.
func (c *Client) DeleteDocumentType(identifier string) error {
	req := structs.ReqDeleteDocumentType{DocumentType: identifier}
	b, err := json.Marshal(req)
	if err != nil {
		return err
	}

	res, err := c.http.Post(c.baseURL+"/deletedoctype", "application/json", bytes.NewReader(b))
	if err != nil {
		return err
	}
	defer res.Body.Close()

	return nil
}
