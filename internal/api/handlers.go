package api // Package api is the HTTP layer. It turns HTTP requests into store calls
// and store results into HTTP responses. No business rules, no storage code.

import (
	"net/http"

	"github.com/SAMPATHKUMAR12/minicloud-api/internal/server"
)

// Store is everything the handlers need from storage.
// Any type with these methods can be used: memory today, Postgres later.
type Store interface {
	Create(projectID string, req server.CreateServerRequest) (server.Server, error)
	Get(projectID, id string) (server.Server, error)
	List(projectID string) []server.Server
	Rename(projectID, id, newName string) (server.Server, error)
	Delete(projectID, id string) error
}

// Handler holds the dependencies the HTTP handlers use.
type Handler struct {
	store Store
}

// NewHandler creates a Handler. The store is passed in (dependency injection).
func NewHandler(store Store) *Handler {
	return &Handler{store: store}
}

// Routes connects URLs and methods to handler functions.
func (h *Handler) Routes() http.Handler {
	mux := http.NewServeMux()

	mux.HandleFunc("GET /healthz", h.healthz)

	const servers = "/v1/projects/{projectId}/servers"
	const oneServer = servers + "/{serverId}"

	mux.HandleFunc("POST "+servers, h.createServer)
	mux.HandleFunc("GET "+servers, h.listServers)
	mux.HandleFunc("GET "+oneServer, h.getServer)
	mux.HandleFunc("PATCH "+oneServer, h.updateServer)
	mux.HandleFunc("DELETE "+oneServer, h.deleteServer)

	return mux
}

func (h *Handler) healthz(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, http.StatusOK, map[string]string{"status": "ok"})
}

func (h *Handler) createServer(w http.ResponseWriter, r *http.Request) {
	var req server.CreateServerRequest
	if err := decodeJSON(w, r, &req); err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	if err := req.Validate(); err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}

	s, err := h.store.Create(r.PathValue("projectId"), req)
	if err != nil {
		writeStoreError(w, err)
		return
	}

	w.Header().Set("Location", "/v1/projects/"+s.ProjectID+"/servers/"+s.ID)
	writeJSON(w, http.StatusCreated, s)
}

func (h *Handler) listServers(w http.ResponseWriter, r *http.Request) {
	servers := h.store.List(r.PathValue("projectId"))
	writeJSON(w, http.StatusOK, map[string]any{"items": servers})
}

func (h *Handler) getServer(w http.ResponseWriter, r *http.Request) {
	s, err := h.store.Get(r.PathValue("projectId"), r.PathValue("serverId"))
	if err != nil {
		writeStoreError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, s)
}

func (h *Handler) updateServer(w http.ResponseWriter, r *http.Request) {
	var req server.UpdateServerRequest
	if err := decodeJSON(w, r, &req); err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	if err := req.Validate(); err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}

	projectID, id := r.PathValue("projectId"), r.PathValue("serverId")
	s, err := h.store.Rename(projectID, id, req.Name)
	if err != nil {
		writeStoreError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, s)
}

func (h *Handler) deleteServer(w http.ResponseWriter, r *http.Request) {
	err := h.store.Delete(r.PathValue("projectId"), r.PathValue("serverId"))
	if err != nil {
		writeStoreError(w, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}
