package main

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"

	"github.com/goose-org/catalog-lib/catalog"
)

// apiBaseURL is hardcoded — this is a demo, the backend always runs on :8080.
const apiBaseURL = "http://localhost:8080"

// httpStore is a catalog.Store that talks to the Gin backend over HTTP instead
// of the local JSON file. Commands don't know the difference — they only ever
// call the Store interface methods.
type httpStore struct {
	client *http.Client
}

func newHTTPStore() *httpStore {
	return &httpStore{client: http.DefaultClient}
}

// envelope mirrors the backend's {success, data, error} response shape.
type envelope struct {
	Success bool            `json:"success"`
	Data    json.RawMessage `json:"data"`
	Error   string          `json:"error"`
}

// do sends the request and returns the raw `data` payload. It maps backend
// status codes back to the same sentinel errors the JSON store uses, so the
// commands' friendly messages keep working unchanged.
func (s *httpStore) do(req *http.Request) (json.RawMessage, error) {
	resp, err := s.client.Do(req)
	if err != nil {
		return nil, fmt.Errorf("call backend: %w", err)
	}
	defer resp.Body.Close()

	switch resp.StatusCode {
	case http.StatusNoContent:
		return nil, nil
	case http.StatusNotFound:
		return nil, catalog.ErrNotFound
	case http.StatusConflict:
		return nil, catalog.ErrDuplicate
	}

	body, _ := io.ReadAll(resp.Body)
	var env envelope
	_ = json.Unmarshal(body, &env)

	if resp.StatusCode >= 300 || !env.Success {
		if env.Error != "" {
			return nil, errors.New(env.Error)
		}
		return nil, fmt.Errorf("backend returned %s", resp.Status)
	}
	return env.Data, nil
}

func (s *httpStore) List(ctx context.Context) ([]catalog.API, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, apiBaseURL+"/apis", nil)
	if err != nil {
		return nil, err
	}
	data, err := s.do(req)
	if err != nil {
		return nil, err
	}
	var apis []catalog.API
	if err := json.Unmarshal(data, &apis); err != nil {
		return nil, fmt.Errorf("decode list: %w", err)
	}
	return apis, nil
}

func (s *httpStore) Get(ctx context.Context, id string) (*catalog.API, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, apiBaseURL+"/apis/"+id, nil)
	if err != nil {
		return nil, err
	}
	data, err := s.do(req)
	if err != nil {
		return nil, err
	}
	var api catalog.API
	if err := json.Unmarshal(data, &api); err != nil {
		return nil, fmt.Errorf("decode get: %w", err)
	}
	return &api, nil
}

func (s *httpStore) Create(ctx context.Context, api catalog.API) error {
	body, err := json.Marshal(api)
	if err != nil {
		return err
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, apiBaseURL+"/apis", bytes.NewReader(body))
	if err != nil {
		return err
	}
	req.Header.Set("Content-Type", "application/json")
	_, err = s.do(req)
	return err
}

func (s *httpStore) Delete(ctx context.Context, id string) error {
	req, err := http.NewRequestWithContext(ctx, http.MethodDelete, apiBaseURL+"/apis/"+id, nil)
	if err != nil {
		return err
	}
	_, err = s.do(req)
	return err
}

// Update isn't used by any command; stubbed to satisfy the Store interface.
func (s *httpStore) Update(ctx context.Context, api catalog.API) error {
	return errors.New("update is not supported over --api")
}
