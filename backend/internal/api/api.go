// Package api serves this service's HTTP surface under /api/services/myservice/, behind
// the shared holistic session. It demonstrates the three shapes a holistic service needs:
// a public read, a rights-gated read, and a rights-gated write protected by CSRF. The two
// rights-gated routes read and write the service's data pool (internal/store) through its
// single access point, so the example is a working demonstration of atomic, passive-pool
// data access — not an echo. Error bodies match holistic's contract: {"detail": "..."}.
package api

import (
	"encoding/json"
	"io"
	"net/http"
	"strings"
	"time"

	"myservice/internal/auth"
	"myservice/internal/rights"
	"myservice/internal/store"
)

const (
	base    = "/api/services/myservice/"
	service = "myservice"
	version = "0.1.0"
)

// Server wires the session verifier and the data pool into HTTP handlers.
type Server struct {
	v     *auth.Verifier
	notes *store.Store
}

// New builds a server over the session verifier and the notes pool (the single access point
// to this service's owned state).
func New(v *auth.Verifier, notes *store.Store) *Server { return &Server{v: v, notes: notes} }

type handler func(w http.ResponseWriter, r *http.Request, u *auth.User)

// Handler returns the routed http.Handler (Go 1.22 method+path patterns).
func (s *Server) Handler() http.Handler {
	mux := http.NewServeMux()
	// Public to any signed-in holistic user.
	mux.HandleFunc("GET "+base+"info", s.guard("", false, s.info))
	// Rights-gated read: admin OR the hp_myservice_demo group.
	mux.HandleFunc("GET "+base+"data", s.guard(rights.GroupDemo, false, s.data))
	// Rights-gated write: same right, plus the CSRF double-submit guard.
	mux.HandleFunc("POST "+base+"action", s.guard(rights.GroupDemo, true, s.action))
	mux.HandleFunc("GET "+base+"health", func(w http.ResponseWriter, _ *http.Request) {
		writeJSON(w, http.StatusOK, map[string]bool{"ok": true})
	})
	return mux
}

// guard authenticates, optionally requires a fine-grained right (perm != "" ⇒ admin or
// membership in the backing group), and optionally enforces CSRF.
func (s *Server) guard(perm string, csrf bool, h handler) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		u, err := s.v.User(r)
		if err != nil {
			writeErr(w, http.StatusUnauthorized, "Not authenticated")
			return
		}
		if perm != "" && !u.Can(perm) {
			writeErr(w, http.StatusForbidden, "You do not have permission for this action")
			return
		}
		if csrf && !s.v.CheckCSRF(r) {
			writeErr(w, http.StatusForbidden, "CSRF check failed")
			return
		}
		h(w, r, u)
	}
}

// info is public to any authenticated user. It echoes the resolved identity so the UI
// can show who it thinks you are.
func (s *Server) info(w http.ResponseWriter, _ *http.Request, u *auth.User) {
	writeJSON(w, http.StatusOK, map[string]any{
		"service": service,
		"version": version,
		"user":    u.Username,
		"isAdmin": u.IsAdmin,
	})
}

// data is the privileged read, gated by rights.GroupDemo. It returns the caller's own notes
// from the pool. The pool hands back a consistent snapshot in storage order; presentation
// choices — here, newest-first — are made in this layer, outside the passive pool.
func (s *Server) data(w http.ResponseWriter, _ *http.Request, u *auth.User) {
	notes := s.notes.List(u.Username)
	for i, j := 0, len(notes)-1; i < j; i, j = i+1, j-1 {
		notes[i], notes[j] = notes[j], notes[i]
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"for":   u.Username,
		"notes": notes,
	})
}

// action is the privileged write: it appends a note to the caller's own records in the pool.
// Identity and creation time are stamped HERE, outside the passive pool — every such evaluation
// lives in this layer, never in the store. The append is atomic — it lands whole or not at all —
// so a failure leaves the reader's next snapshot unchanged. This is where a real service does its
// mutating work (this one persists).
func (s *Server) action(w http.ResponseWriter, r *http.Request, u *auth.User) {
	var body struct {
		Note string `json:"note"`
	}
	if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 4096)).Decode(&body); err != nil && err != io.EOF {
		writeErr(w, http.StatusBadRequest, "Invalid request body")
		return
	}
	text := strings.TrimSpace(body.Note)
	if text == "" {
		writeErr(w, http.StatusBadRequest, "Note must not be empty")
		return
	}
	// Author the complete record outside the pool, then hand it over for passive storage.
	n := store.Note{ID: store.NewID(), Text: text, Created: time.Now().Unix()}
	if err := s.notes.Append(u.Username, n); err != nil {
		writeErr(w, http.StatusInternalServerError, "Could not save the note")
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"ok":   true,
		"by":   u.Username,
		"note": n,
	})
}

func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.Header().Set("Cache-Control", "no-store")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(v)
}

func writeErr(w http.ResponseWriter, status int, detail string) {
	writeJSON(w, status, map[string]string{"detail": detail})
}
