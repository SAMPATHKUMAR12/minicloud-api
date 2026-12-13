package store // Package store saves and loads servers.

import (
	"crypto/rand"
	"encoding/hex"
	"fmt"
	"sort"
	"sync"
	"time"

	"github.com/SAMPATHKUMAR12/minicloud-api/internal/server"
)

// MemoryStore keeps servers in memory. It is safe for concurrent use.
type MemoryStore struct {
	mu      sync.RWMutex
	servers map[string]map[string]server.Server // projectID -> serverID -> Server
}

// NewMemoryStore returns an empty, ready-to-use store.
func NewMemoryStore() *MemoryStore {
	return &MemoryStore{
		servers: make(map[string]map[string]server.Server),
	}
}

// Create adds a new server to a project.
func (m *MemoryStore) Create(
	projectID string, req server.CreateServerRequest,
) (server.Server, error) {
	m.mu.Lock()
	defer m.mu.Unlock()

	if m.nameTaken(projectID, req.Name, "") {
		return server.Server{},
			fmt.Errorf("create %q: %w", req.Name, server.ErrConflict)
	}

	now := time.Now().UTC()
	s := server.Server{
		ID:          newID(),
		ProjectID:   projectID,
		Name:        req.Name,
		MachineType: req.MachineType,
		Image:       req.Image,
		Status:      "running",
		CreatedAt:   now,
		UpdatedAt:   now,
	}

	if m.servers[projectID] == nil {
		m.servers[projectID] = make(map[string]server.Server)
	}
	m.servers[projectID][s.ID] = s
	return s, nil
}

// Get returns one server.
func (m *MemoryStore) Get(projectID, id string) (server.Server, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()

	s, ok := m.servers[projectID][id]
	if !ok {
		return server.Server{}, fmt.Errorf("get %q: %w", id, server.ErrNotFound)
	}
	return s, nil
}

// List returns all servers in a project, oldest first.
func (m *MemoryStore) List(projectID string) []server.Server {
	m.mu.RLock()
	defer m.mu.RUnlock()

	result := []server.Server{} // empty, not nil: JSON [] instead of null
	for _, s := range m.servers[projectID] {
		result = append(result, s)
	}
	sort.Slice(result, func(i, j int) bool {
		if result[i].CreatedAt.Equal(result[j].CreatedAt) {
			return result[i].Name < result[j].Name // tie-break: stable order
		}
		return result[i].CreatedAt.Before(result[j].CreatedAt)
	})
	return result
}

// Rename changes a server's name.
func (m *MemoryStore) Rename(projectID, id, newName string) (server.Server, error) {
	m.mu.Lock()
	defer m.mu.Unlock()

	s, ok := m.servers[projectID][id]
	if !ok {
		return server.Server{}, fmt.Errorf("rename %q: %w", id, server.ErrNotFound)
	}
	if m.nameTaken(projectID, newName, id) {
		return server.Server{},
			fmt.Errorf("rename to %q: %w", newName, server.ErrConflict)
	}

	s.Name = newName
	s.UpdatedAt = time.Now().UTC()
	m.servers[projectID][id] = s
	return s, nil
}

// Delete removes a server.
func (m *MemoryStore) Delete(projectID, id string) error {
	m.mu.Lock()
	defer m.mu.Unlock()

	if _, ok := m.servers[projectID][id]; !ok {
		return fmt.Errorf("delete %q: %w", id, server.ErrNotFound)
	}
	delete(m.servers[projectID], id)
	return nil
}

// nameTaken reports whether another server in the project already uses name.
// The caller must hold the lock.
func (m *MemoryStore) nameTaken(projectID, name, exceptID string) bool {
	for id, s := range m.servers[projectID] {
		if s.Name == name && id != exceptID {
			return true
		}
	}
	return false
}

// newID returns a random ID like "srv-3f9a1c0b7d2e4a61".
func newID() string {
	b := make([]byte, 8)
	rand.Read(b)
	return "srv-" + hex.EncodeToString(b)
}
