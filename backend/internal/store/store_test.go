package store

import (
	"os"
	"path/filepath"
	"strconv"
	"sync"
	"testing"
	"time"
)

func open(t *testing.T) *Store {
	t.Helper()
	s, err := Open(filepath.Join(t.TempDir(), "data", "notes.json"))
	if err != nil {
		t.Fatal(err)
	}
	return s
}

// appendNote builds a complete record outside the pool — exactly as the api layer does — and hands
// it to the passive Append. The pool authors nothing itself.
func appendNote(t *testing.T, s *Store, owner, text string) Note {
	t.Helper()
	n := Note{ID: NewID(), Text: text, Created: time.Now().Unix()}
	if err := s.Append(owner, n); err != nil {
		t.Fatalf("Append: %v", err)
	}
	return n
}

// A save must round-trip through disk with no loss: the store is reopened from the same file and
// the reloaded state must equal what was written. This is the end-to-end proof that the atomic
// temp→fsync→rename actually persists what it claims to.
func TestPersistRoundTrip(t *testing.T) {
	path := filepath.Join(t.TempDir(), "data", "notes.json")
	s, err := Open(path)
	if err != nil {
		t.Fatal(err)
	}
	a := appendNote(t, s, "ada", "first")
	appendNote(t, s, "ada", "second")
	appendNote(t, s, "grace", "hers")

	// Reopen from disk — a fresh Store that only knows what save() persisted.
	s2, err := Open(path)
	if err != nil {
		t.Fatal(err)
	}
	notes := s2.List("ada")
	if len(notes) != 2 || notes[0].ID != a.ID || notes[0].Text != "first" || notes[1].Text != "second" {
		t.Fatalf("ada's notes did not survive reload in order: %+v", notes)
	}
	if other := s2.List("grace"); len(other) != 1 || other[0].Text != "hers" {
		t.Fatalf("owner isolation did not survive reload: %+v", other)
	}
}

// ── passive storage (Passive Speicher) ───────────────────────────────────────────────────

// The pool must hand back exactly what was stored, in storage order, with no reordering, filtering
// or shaping applied inside it — any such evaluation belongs to the caller, outside the pool. List
// must also return a copy: mutating the result must not disturb the next read.
func TestListIsPassiveAndCopied(t *testing.T) {
	s := open(t)
	appendNote(t, s, "ada", "one")
	appendNote(t, s, "ada", "two")
	appendNote(t, s, "ada", "three")

	got := s.List("ada")
	if len(got) != 3 || got[0].Text != "one" || got[2].Text != "three" {
		t.Fatalf("pool did not return notes verbatim in storage order: %+v", got)
	}
	// Mutating the returned slice must not leak back into the pool.
	got[0].Text = "tampered"
	if again := s.List("ada"); again[0].Text != "one" {
		t.Fatalf("List handed out a reference into the live snapshot: %+v", again)
	}
}

// ── atomic access (Atomare Zugriffe) ─────────────────────────────────────────────────────

// Every write is one critical section, so a failed persist must leave NO observable change: the
// store rolls the in-memory snapshot back to exactly what it was. Here save() is forced to fail
// deterministically (its parent directory is replaced by a regular file, so MkdirAll fails for any
// user, root included), and the append must both error and leave the prior state untouched.
func TestFailedSaveRollsBack(t *testing.T) {
	root := t.TempDir()
	dir := filepath.Join(root, "data")
	path := filepath.Join(dir, "notes.json")
	s, err := Open(path)
	if err != nil {
		t.Fatal(err)
	}
	keep := appendNote(t, s, "ada", "keep")

	// Break the write path: turn the data directory into a regular file so save()'s MkdirAll fails.
	if err := os.RemoveAll(dir); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(dir, []byte("x"), 0o600); err != nil {
		t.Fatal(err)
	}

	if err := s.Append("ada", Note{ID: NewID(), Text: "lost", Created: time.Now().Unix()}); err == nil {
		t.Fatal("Append succeeded despite a broken write path")
	}
	got := s.List("ada")
	if len(got) != 1 || got[0].ID != keep.ID {
		t.Fatalf("failed save left an observable intermediate state: %+v", got)
	}
}

// A rejected write must leave the in-memory snapshot exactly as it was — down to the map key. When
// the failing append is an owner's very first record, a naive rollback that restores the prior (nil)
// slice would still leave a ghost key behind: an observable trace of a write that never committed
// (it would even serialize as "ghost": null on the next successful save). The exact rollback drops
// the key, so nothing survives a failed first write.
func TestFailedSaveOnNewOwnerLeavesNoTrace(t *testing.T) {
	root := t.TempDir()
	dir := filepath.Join(root, "data")
	path := filepath.Join(dir, "notes.json")
	s, err := Open(path)
	if err != nil {
		t.Fatal(err)
	}

	// Break the write path before any record exists, so the first append for a new owner fails.
	if err := os.RemoveAll(dir); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(dir, []byte("x"), 0o600); err != nil {
		t.Fatal(err)
	}

	if err := s.Append("ghost", Note{ID: NewID(), Text: "lost", Created: time.Now().Unix()}); err == nil {
		t.Fatal("Append succeeded despite a broken write path")
	}
	if _, ok := s.st.Notes["ghost"]; ok {
		t.Fatalf("failed first write left a ghost key in the snapshot: %+v", s.st.Notes)
	}
	if got := s.List("ghost"); len(got) != 0 {
		t.Fatalf("failed first write left observable state: %+v", got)
	}
}

// Many writers hitting one owner concurrently must all land: the per-store mutex makes each
// read-modify-write atomic, so no append clobbers another. Run under -race this also pins the
// absence of a data race on the shared snapshot.
func TestConcurrentAppendsAllLand(t *testing.T) {
	s := open(t)
	const n = 40
	var wg sync.WaitGroup
	for i := 0; i < n; i++ {
		wg.Add(1)
		go func(i int) {
			defer wg.Done()
			if err := s.Append("ada", Note{ID: NewID(), Text: "n" + strconv.Itoa(i), Created: time.Now().Unix()}); err != nil {
				t.Errorf("Append: %v", err)
			}
		}(i)
	}
	wg.Wait()

	got := s.List("ada")
	if len(got) != n {
		t.Fatalf("concurrent appends lost updates: got %d, want %d", len(got), n)
	}
	seen := map[string]bool{}
	for _, c := range got {
		if seen[c.ID] {
			t.Fatalf("duplicate id %q from concurrent appends", c.ID)
		}
		seen[c.ID] = true
	}
}

// fsyncDir is the second half of the atomic-durable replace: after the rename it flushes the
// directory so the new name survives a crash. It must succeed on a real directory and must surface
// an error — never silently pass — when handed a path it cannot open, so a failed seal is reported
// rather than mistaken for a durable one.
func TestFsyncDir(t *testing.T) {
	dir := t.TempDir()
	if err := fsyncDir(dir); err != nil {
		t.Fatalf("fsyncDir on a real directory: %v", err)
	}
	if err := fsyncDir(filepath.Join(dir, "no-such-dir")); err == nil {
		t.Fatal("fsyncDir returned nil for a missing directory; a failed seal must not look sealed")
	}
}

// The atomic write must not leave its temp file behind: after a successful save the data directory
// holds exactly the state file, so no partial artifact is ever observable to a reader.
func TestSaveLeavesNoTempFile(t *testing.T) {
	dir := filepath.Join(t.TempDir(), "data")
	s, err := Open(filepath.Join(dir, "notes.json"))
	if err != nil {
		t.Fatal(err)
	}
	appendNote(t, s, "ada", "a")
	appendNote(t, s, "ada", "b")

	entries, err := os.ReadDir(dir)
	if err != nil {
		t.Fatal(err)
	}
	if len(entries) != 1 || entries[0].Name() != "notes.json" {
		var names []string
		for _, e := range entries {
			names = append(names, e.Name())
		}
		t.Fatalf("data dir holds %v, want exactly [notes.json]", names)
	}
}
