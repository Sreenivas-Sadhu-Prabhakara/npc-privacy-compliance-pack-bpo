package main

import (
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"sync"

	"github.com/sreenivas-sadhu-prabhakara/npc-privacy-compliance-pack-bpo/internal/privacy"
)

// Store keeps the compliance pack in memory and on disk in one plain JSON file.
//
// There is no database and no server. The file sits wherever the owner points
// -data at, so it can live in a folder that is already being backed up or on an
// encrypted volume. Writes go to a temporary file in the same directory and are
// then renamed over the old one, so a crash, a full disk or a closed laptop
// leaves the previous good file intact rather than half of a new one.
//
// The file holds a real company's processing records, its Data Protection
// Officer's details and its breach register. It is written with owner-only
// permissions and it is in .gitignore. Who can read it is whoever can read that
// path on that machine — the README says so plainly.
type Store struct {
	mu       sync.RWMutex
	path     string
	register *privacy.Register
}

// OpenStore loads the data file, or starts an empty pack if there is not one
// yet. It does not create the file until something is saved, so running the
// tool to look at it leaves nothing behind.
func OpenStore(path string) (*Store, error) {
	absolute, err := filepath.Abs(path)
	if err != nil {
		return nil, fmt.Errorf("data file %s: %w", path, err)
	}
	s := &Store{path: absolute, register: privacy.New()}

	raw, err := os.ReadFile(absolute)
	if errors.Is(err, fs.ErrNotExist) {
		return s, nil
	}
	if err != nil {
		return nil, fmt.Errorf("could not read the data file %s: %w", absolute, err)
	}
	if len(raw) == 0 {
		return s, nil
	}
	loaded := privacy.New()
	if err := json.Unmarshal(raw, loaded); err != nil {
		return nil, fmt.Errorf("the data file %s is not valid JSON: %w", absolute, err)
	}
	loaded.Normalise()
	s.register = loaded
	return s, nil
}

// Path is where the data file lives, printed at startup and shown in the
// interface so the owner always knows which file they are editing.
func (s *Store) Path() string { return s.path }

// Read runs fn against the pack under a read lock. fn must not keep the
// pointer or change anything behind it.
func (s *Store) Read(fn func(r *privacy.Register)) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	fn(s.register)
}

// Write runs fn against the pack under a write lock and saves the file if fn
// succeeds. Nothing is saved if fn fails, and the domain validates every edit
// before it touches a record, so a rejected edit leaves memory untouched too.
//
// The breach register is append-only, and this is where that is enforced in
// practice as well as in the domain: a failed save leaves the previous file in
// place, and the entry that was being appended is not in it.
func (s *Store) Write(fn func(r *privacy.Register) error) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if err := fn(s.register); err != nil {
		return err
	}
	return s.save()
}

// ReplaceActivities swaps every record of processing for the ones given, used
// by an import that replaces the records rather than merging into them.
//
// The breach register is never touched by an import, whatever the mode. An
// append-only register that a spreadsheet can overwrite is not append-only.
// The owner's own settings, the organisation's details and the Data Protection
// Officer are kept too, because a CSV of processing activities says nothing
// about any of them.
func (s *Store) ReplaceActivities(replacement []privacy.Activity) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	fresh := privacy.New()
	fresh.Org = s.register.Org
	fresh.DPO = s.register.DPO
	fresh.Settings = s.register.Settings
	fresh.Incidents = s.register.Incidents
	fresh.Activities = replacement
	fresh.Normalise()
	s.register = fresh
	return s.save()
}

// save writes the data file atomically: a temporary file in the same
// directory, flushed to disk, then renamed over the target.
func (s *Store) save() error {
	raw, err := json.MarshalIndent(s.register, "", "  ")
	if err != nil {
		return fmt.Errorf("could not encode the pack: %w", err)
	}
	raw = append(raw, '\n')

	dir := filepath.Dir(s.path)
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return fmt.Errorf("could not create %s: %w", dir, err)
	}
	tmp, err := os.CreateTemp(dir, filepath.Base(s.path)+".tmp-*")
	if err != nil {
		return fmt.Errorf("could not write beside %s: %w", s.path, err)
	}
	tmpName := tmp.Name()
	defer os.Remove(tmpName) // harmless once the rename has happened

	// The pack holds personal data about a real company's staff and its
	// clients' customers. It is readable by its owner and nobody else.
	if err := tmp.Chmod(0o600); err != nil {
		tmp.Close()
		return fmt.Errorf("could not set permissions on %s: %w", tmpName, err)
	}
	if _, err := tmp.Write(raw); err != nil {
		tmp.Close()
		return fmt.Errorf("could not write %s: %w", tmpName, err)
	}
	if err := tmp.Sync(); err != nil {
		tmp.Close()
		return fmt.Errorf("could not flush %s: %w", tmpName, err)
	}
	if err := tmp.Close(); err != nil {
		return fmt.Errorf("could not close %s: %w", tmpName, err)
	}
	if err := os.Rename(tmpName, s.path); err != nil {
		return fmt.Errorf("could not replace %s: %w", s.path, err)
	}
	return nil
}
