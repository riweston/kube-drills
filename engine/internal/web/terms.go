package web

import (
	"errors"
	"net/http"
	"slices"
	"strconv"
	"sync"
)

// terms is the set of shells behind the terminal's tabs. Shell "1" always
// exists (it is created on first attach and restarted if it exits); others
// are created by the UI and live until their tab is closed or they exit.
type terms struct {
	user string

	mu    sync.Mutex
	hubs  map[string]*termHub
	order []string
	next  int
}

const maxTerms = 8

func newTerms(user string) *terms {
	t := &terms{user: user, hubs: map[string]*termHub{}, next: 2}
	t.hubs["1"] = newTermHub(user)
	t.order = []string{"1"}
	return t
}

func (t *terms) get(id string) *termHub {
	t.mu.Lock()
	defer t.mu.Unlock()
	return t.hubs[id]
}

func (t *terms) list() []string {
	t.mu.Lock()
	defer t.mu.Unlock()
	return slices.Clone(t.order)
}

func (t *terms) add() (string, error) {
	t.mu.Lock()
	defer t.mu.Unlock()
	if len(t.order) >= maxTerms {
		return "", errors.New("too many terminals: close one first")
	}
	id := strconv.Itoa(t.next)
	t.next++
	h := newTermHub(t.user)
	h.onExit = func() { t.remove(id) } // typing exit closes the tab
	t.hubs[id] = h
	t.order = append(t.order, id)
	return id, nil
}

// remove ends a shell and forgets it. Shell 1 is only stopped: it restarts
// on the next attach.
func (t *terms) remove(id string) {
	t.mu.Lock()
	h := t.hubs[id]
	if h != nil && id != "1" {
		delete(t.hubs, id)
		t.order = slices.DeleteFunc(t.order, func(x string) bool { return x == id })
	}
	t.mu.Unlock()
	if h != nil {
		h.stop()
	}
}

func (s *Server) termList(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, map[string]any{"terms": s.terms.list()})
}

func (s *Server) termAdd(w http.ResponseWriter, r *http.Request) {
	id, err := s.terms.add()
	if err != nil {
		http.Error(w, err.Error(), http.StatusConflict)
		return
	}
	writeJSON(w, map[string]string{"id": id})
}

func (s *Server) termRemove(w http.ResponseWriter, r *http.Request) {
	s.terms.remove(r.PathValue("id"))
	writeJSON(w, map[string]bool{"ok": true})
}
