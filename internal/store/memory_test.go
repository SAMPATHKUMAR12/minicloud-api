package store

import (
	"errors"
	"fmt"
	"sync"
	"testing"

	"github.com/SAMPATHKUMAR12/minicloud-api/internal/server"
)

func newReq(name string) server.CreateServerRequest {
	return server.CreateServerRequest{
		Name: name, MachineType: "small", Image: "ubuntu-24.04",
	}
}

func TestCreateAndGet(t *testing.T) {
	st := NewMemoryStore()

	created, err := st.Create("p1", newReq("web-1"))
	if err != nil {
		t.Fatalf("Create: unexpected error: %v", err)
	}
	if created.ID == "" || created.Status != "running" {
		t.Errorf("server-set fields missing: %+v", created)
	}

	got, err := st.Get("p1", created.ID)
	if err != nil {
		t.Fatalf("Get: unexpected error: %v", err)
	}
	if got.Name != "web-1" {
		t.Errorf("Get: name = %q, want web-1", got.Name)
	}
}

func TestCreateDuplicateName(t *testing.T) {
	st := NewMemoryStore()
	st.Create("p1", newReq("web-1"))

	_, err := st.Create("p1", newReq("web-1"))
	if !errors.Is(err, server.ErrConflict) {
		t.Errorf("same project: got %v, want ErrConflict", err)
	}

	_, err = st.Create("p2", newReq("web-1"))
	if err != nil {
		t.Errorf("other project: got %v, want no error", err)
	}
}

func TestGetNotFound(t *testing.T) {
	st := NewMemoryStore()
	_, err := st.Get("p1", "srv-missing")
	if !errors.Is(err, server.ErrNotFound) {
		t.Errorf("got %v, want ErrNotFound", err)
	}
}

func TestList(t *testing.T) {
	st := NewMemoryStore()

	if got := st.List("p1"); got == nil || len(got) != 0 {
		t.Fatalf("empty project: got %#v, want empty non-nil slice", got)
	}

	st.Create("p1", newReq("web-1"))
	st.Create("p1", newReq("web-2"))
	st.Create("p2", newReq("other"))

	got := st.List("p1")
	if len(got) != 2 {
		t.Fatalf("got %d servers, want 2", len(got))
	}
	if got[0].Name != "web-1" || got[1].Name != "web-2" {
		t.Errorf("wrong order: %s, %s", got[0].Name, got[1].Name)
	}
}

func TestRename(t *testing.T) {
	st := NewMemoryStore()
	a, _ := st.Create("p1", newReq("web-1"))
	st.Create("p1", newReq("web-2"))

	renamed, err := st.Rename("p1", a.ID, "api-1")
	if err != nil || renamed.Name != "api-1" {
		t.Fatalf("Rename = %+v, %v; want api-1, nil", renamed, err)
	}

	_, err = st.Rename("p1", a.ID, "web-2")
	if !errors.Is(err, server.ErrConflict) {
		t.Errorf("rename to taken name: got %v, want ErrConflict", err)
	}

	_, err = st.Rename("p1", a.ID, "api-1")
	if err != nil {
		t.Errorf("rename to its own name: got %v, want no error", err)
	}

	_, err = st.Rename("p1", "srv-missing", "x")
	if !errors.Is(err, server.ErrNotFound) {
		t.Errorf("rename missing: got %v, want ErrNotFound", err)
	}
}

func TestDelete(t *testing.T) {
	st := NewMemoryStore()
	s, _ := st.Create("p1", newReq("web-1"))

	if err := st.Delete("p1", s.ID); err != nil {
		t.Fatalf("Delete: unexpected error: %v", err)
	}
	if _, err := st.Get("p1", s.ID); !errors.Is(err, server.ErrNotFound) {
		t.Errorf("after delete: got %v, want ErrNotFound", err)
	}
	if err := st.Delete("p1", s.ID); !errors.Is(err, server.ErrNotFound) {
		t.Errorf("delete twice: got %v, want ErrNotFound", err)
	}
}

func TestConcurrentAccess(t *testing.T) {
	st := NewMemoryStore()
	var wg sync.WaitGroup

	for i := 0; i < 100; i++ {
		wg.Add(2)
		go func() {
			defer wg.Done()
			st.Create("p1", newReq(fmt.Sprintf("web-%d", i)))
		}()
		go func() {
			defer wg.Done()
			st.List("p1")
		}()
	}
	wg.Wait()

	if got := len(st.List("p1")); got != 100 {
		t.Errorf("got %d servers, want 100", got)
	}
}
