// Package store is this service's persistence layer — the one place the daemon OWNS state.
// It is the template's reference "data pool": a pure, PASSIVE store that only holds records
// and hands them back. It never interprets, filters, evaluates or applies policy to what it
// keeps — every such decision lives in the caller (the api layer), never in here. Swap the
// example Note entity for your own; keep the shape.
//
// The pool is a single flat JSON file written atomically (temp → fsync → rename) behind one
// in-memory snapshot guarded by one mutex. The daemon is the only writer, so that is the whole
// concurrency story. Two axioms drive the design:
//
//   - Passive Speicher — the store holds data; it does not reason about it. Append and List, no more.
//   - Atomare Zugriffe — every read and write is one indivisible critical section with no
//     observable intermediate state: readers get a private copy of a consistent snapshot, and a
//     write that fails to persist rolls the snapshot back so a partial change is never observable,
//     in memory or on disk.
//
// A missing file means "no data yet", not an error.
package store

import (
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"os"
	"path/filepath"
	"sync"
	"time"
)

// DefaultPath is where the daemon keeps its owned state. `service setup` provisions this
// directory and whitelists it writable in the systemd unit (ReadWritePaths).
const DefaultPath = "/var/lib/myservice/notes.json"

// Note is the example record this pool holds: a short piece of text a user saved, owned
// privately by whoever created it. Replace it with your service's own entity — the storage
// mechanics below do not care what the record is.
type Note struct {
	ID      string `json:"id"`
	Text    string `json:"text"`
	Created int64  `json:"created"`
}

// state is the whole on-disk document: every owner's notes, keyed by username.
type state struct {
	Notes map[string][]Note `json:"notes"`
}

// Store is the atomic, in-memory-cached persistence for the state. The daemon is the only writer.
type Store struct {
	path string
	mu   sync.Mutex
	st   state
}

// Open loads the store from path (DefaultPath if empty). A missing file is not an error.
func Open(path string) (*Store, error) {
	if path == "" {
		path = DefaultPath
	}
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return nil, err
	}
	s := &Store{path: path, st: state{Notes: map[string][]Note{}}}
	b, err := os.ReadFile(path)
	if err != nil {
		if os.IsNotExist(err) {
			return s, nil
		}
		return nil, err
	}
	var st state
	if err := json.Unmarshal(b, &st); err != nil {
		return nil, err
	}
	if st.Notes == nil {
		st.Notes = map[string][]Note{}
	}
	s.st = st
	return s, nil
}

// save writes the state atomically: temp file in the same dir → fsync → rename. The fsync is what
// makes the rename durable — without it a crash can land the rename while the data blocks are still
// unwritten, leaving a truncated notes.json (an observable intermediate state). With it, a crash
// mid-write leaves the previous good state, never a partial one. The caller must hold s.mu.
func (s *Store) save() error {
	b, err := json.MarshalIndent(s.st, "", "  ")
	if err != nil {
		return err
	}
	dir := filepath.Dir(s.path)
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return err
	}
	f, err := os.CreateTemp(dir, ".notes-*.tmp")
	if err != nil {
		return err
	}
	tmp := f.Name()
	defer os.Remove(tmp) // no-op once the rename succeeds
	if _, err := f.Write(b); err != nil {
		f.Close()
		return err
	}
	if err := f.Sync(); err != nil {
		f.Close()
		return err
	}
	if err := f.Close(); err != nil {
		return err
	}
	if err := os.Chmod(tmp, 0o600); err != nil {
		return err
	}
	return os.Rename(tmp, s.path)
}

// List returns a copy of the owner's notes in creation order. Passive: it hands back exactly what
// is stored — no filtering, ordering policy or shaping. That is the caller's job, outside the pool.
// The copy is what keeps the read atomic: callers never hold a reference into the live snapshot.
func (s *Store) List(owner string) []Note {
	s.mu.Lock()
	defer s.mu.Unlock()
	src := s.st.Notes[owner]
	out := make([]Note, len(src))
	copy(out, src)
	return out
}

// Append stores a new note for the owner with a fresh id and creation time, and persists it. The
// read-modify-write runs under the lock as one unit, and if the persist fails the snapshot is rolled
// back to its prior value — so a rejected write leaves no trace, on disk or in memory.
func (s *Store) Append(owner, text string) (Note, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	n := Note{ID: newID(), Text: text, Created: time.Now().Unix()}
	prev := s.st.Notes[owner]
	// Build the next slice off a fresh backing array so a failed save cannot have mutated prev.
	s.st.Notes[owner] = append(append([]Note{}, prev...), n)
	if err := s.save(); err != nil {
		s.st.Notes[owner] = prev
		return Note{}, err
	}
	return n, nil
}

// newID returns a short, unguessable id for a note.
func newID() string {
	var b [8]byte
	_, _ = rand.Read(b[:])
	return hex.EncodeToString(b[:])
}
