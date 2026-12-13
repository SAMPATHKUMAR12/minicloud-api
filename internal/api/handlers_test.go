package api

import (
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/SAMPATHKUMAR12/minicloud-api/internal/server"
	"github.com/SAMPATHKUMAR12/minicloud-api/internal/store"
)

const serversURL = "/v1/projects/p1/servers"

// newTestAPI returns the full router with a fresh, empty in-memory store.
func newTestAPI() http.Handler {
	return NewHandler(store.NewMemoryStore()).Routes()
}

// do sends one request to the handler and returns the recorded response.
func do(t *testing.T, h http.Handler, method, url, body string) *httptest.ResponseRecorder {
	t.Helper()
	req := httptest.NewRequest(method, url, strings.NewReader(body))
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	return rec
}

func TestHealthz(t *testing.T) {
	rec := do(t, newTestAPI(), http.MethodGet, "/healthz", "")

	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, want 200", rec.Code)
	}
	if ct := rec.Header().Get("Content-Type"); ct != "application/json" {
		t.Errorf("Content-Type = %q, want application/json", ct)
	}
}

func TestCreateServer(t *testing.T) {
	tests := []struct {
		name       string
		body       string
		wantStatus int
	}{
		{"valid", `{"name":"web-1","machineType":"small","image":"ubuntu"}`, 201},
		{"invalid JSON", `{"name":`, 400},
		{"empty body", ``, 400},
		{"unknown field", `{"name":"web-1","machineType":"small","image":"u","x":1}`, 400},
		{"invalid name", `{"name":"Web 1","machineType":"small","image":"ubuntu"}`, 400},
		{"bad machine type", `{"name":"web-1","machineType":"huge","image":"ubuntu"}`, 400},
		{"missing image", `{"name":"web-1","machineType":"small"}`, 400},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			rec := do(t, newTestAPI(), http.MethodPost, serversURL, tt.body)

			if rec.Code != tt.wantStatus {
				t.Fatalf("status = %d, want %d; body: %s",
					rec.Code, tt.wantStatus, rec.Body.String())
			}
		})
	}
}

func TestCreateServerResponse(t *testing.T) {
	body := `{"name":"web-1","machineType":"small","image":"ubuntu"}`
	rec := do(t, newTestAPI(), http.MethodPost, serversURL, body)

	var got server.Server
	if err := json.Unmarshal(rec.Body.Bytes(), &got); err != nil {
		t.Fatalf("response is not valid JSON: %v", err)
	}
	if got.ID == "" || got.Name != "web-1" || got.Status != "running" {
		t.Errorf("unexpected server: %+v", got)
	}
	wantLocation := serversURL + "/" + got.ID
	if loc := rec.Header().Get("Location"); loc != wantLocation {
		t.Errorf("Location = %q, want %q", loc, wantLocation)
	}
}

func TestCreateDuplicateName(t *testing.T) {
	h := newTestAPI()
	body := `{"name":"web-1","machineType":"small","image":"ubuntu"}`

	if rec := do(t, h, http.MethodPost, serversURL, body); rec.Code != 201 {
		t.Fatalf("first create: status = %d, want 201", rec.Code)
	}
	if rec := do(t, h, http.MethodPost, serversURL, body); rec.Code != 409 {
		t.Fatalf("second create: status = %d, want 409", rec.Code)
	}
}

func TestListServersEmpty(t *testing.T) {
	rec := do(t, newTestAPI(), http.MethodGet, serversURL, "")

	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, want 200", rec.Code)
	}
	want := `{"items":[]}`
	if got := strings.TrimSpace(rec.Body.String()); got != want {
		t.Errorf("body = %s, want %s", got, want)
	}
}

// TestServerLifecycle walks through create -> get -> rename -> delete -> get.
func TestServerLifecycle(t *testing.T) {
	h := newTestAPI()

	// create
	rec := do(t, h, http.MethodPost, serversURL,
		`{"name":"web-1","machineType":"small","image":"ubuntu"}`)
	var created server.Server
	json.Unmarshal(rec.Body.Bytes(), &created)
	url := serversURL + "/" + created.ID

	steps := []struct {
		name       string
		method     string
		body       string
		wantStatus int
	}{
		{"get", http.MethodGet, "", 200},
		{"rename", http.MethodPatch, `{"name":"api-1"}`, 200},
		{"rename invalid", http.MethodPatch, `{"name":"API 1"}`, 400},
		{"rename bad JSON", http.MethodPatch, `{"name":`, 400},
		{"wrong method", http.MethodPut, "", 405},
		{"delete", http.MethodDelete, "", 204},
		{"get after delete", http.MethodGet, "", 404},
		{"delete again", http.MethodDelete, "", 404},
	}

	for _, s := range steps {
		rec := do(t, h, s.method, url, s.body)
		if rec.Code != s.wantStatus {
			t.Fatalf("%s: status = %d, want %d; body: %s",
				s.name, rec.Code, s.wantStatus, rec.Body.String())
		}
	}
}

func TestRenameConflict(t *testing.T) {
	h := newTestAPI()
	rec := do(t, h, http.MethodPost, serversURL,
		`{"name":"web-1","machineType":"small","image":"ubuntu"}`)
	var first server.Server
	json.Unmarshal(rec.Body.Bytes(), &first)
	do(t, h, http.MethodPost, serversURL,
		`{"name":"web-2","machineType":"small","image":"ubuntu"}`)

	rec = do(t, h, http.MethodPatch, serversURL+"/"+first.ID, `{"name":"web-2"}`)
	if rec.Code != http.StatusConflict {
		t.Fatalf("status = %d, want 409", rec.Code)
	}
}

// failingStore pretends the storage is broken. It satisfies the Store interface.
type failingStore struct{}

var errDBDown = errors.New("connection to database lost")

func (failingStore) Create(string, server.CreateServerRequest) (server.Server, error) {
	return server.Server{}, errDBDown
}
func (failingStore) Get(string, string) (server.Server, error) {
	return server.Server{}, errDBDown
}
func (failingStore) List(string) []server.Server { return nil }
func (failingStore) Rename(string, string, string) (server.Server, error) {
	return server.Server{}, errDBDown
}
func (failingStore) Delete(string, string) error { return errDBDown }

func TestStoreFailureReturns500(t *testing.T) {
	h := NewHandler(failingStore{}).Routes()
	rec := do(t, h, http.MethodGet, serversURL+"/srv-1", "")

	if rec.Code != http.StatusInternalServerError {
		t.Fatalf("status = %d, want 500", rec.Code)
	}
	if strings.Contains(rec.Body.String(), "database") {
		t.Errorf("internal error leaked to client: %s", rec.Body.String())
	}
}
