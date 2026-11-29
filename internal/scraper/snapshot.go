package scraper

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"
)

// Snapshot is a local map of previously seen events for list_new_events.
type Snapshot struct {
	Events    map[string]*Event `json:"events"`
	UpdatedAt string            `json:"updated_at"`
}

// NewSnapshot returns an empty snapshot.
func NewSnapshot() *Snapshot {
	return &Snapshot{Events: make(map[string]*Event)}
}

// SnapshotStore persists event snapshots under a data directory.
type SnapshotStore struct {
	Dir string
}

// NewSnapshotStore creates a store rooted at dir (created if needed).
func NewSnapshotStore(dir string) (*SnapshotStore, error) {
	if err := os.MkdirAll(dir, 0o750); err != nil {
		return nil, fmt.Errorf("creating data dir: %w", err)
	}
	return &SnapshotStore{Dir: dir}, nil
}

func (s *SnapshotStore) path(state string) string {
	state = strings.ToUpper(strings.TrimSpace(state))
	if state == "" || state == "ALL" {
		return filepath.Join(s.Dir, "snapshot.json")
	}
	return filepath.Join(s.Dir, fmt.Sprintf("snapshot_%s.json", state))
}

// Load loads a snapshot (empty if missing).
func (s *SnapshotStore) Load(state string) (*Snapshot, error) {
	data, err := os.ReadFile(s.path(state)) // #nosec G304 - path from validated state
	if err != nil {
		if os.IsNotExist(err) {
			return NewSnapshot(), nil
		}
		return nil, err
	}
	var snap Snapshot
	if err := json.Unmarshal(data, &snap); err != nil {
		return nil, err
	}
	if snap.Events == nil {
		snap.Events = make(map[string]*Event)
	}
	return &snap, nil
}

// Save writes a snapshot with mode 0600.
func (s *SnapshotStore) Save(state string, snap *Snapshot) error {
	snap.UpdatedAt = time.Now().UTC().Format(time.RFC3339)
	data, err := json.MarshalIndent(snap, "", "  ")
	if err != nil {
		return err
	}
	return os.WriteFile(s.path(state), data, 0o600)
}

// DiffNew returns events in current that are not in previous.
func DiffNew(previous *Snapshot, current []*Event) []*Event {
	out := make([]*Event, 0)
	for _, evt := range current {
		if _, ok := previous.Events[evt.ID]; !ok {
			out = append(out, evt)
		}
	}
	return out
}

// FromEvents builds a snapshot from a list.
func FromEvents(events []*Event) *Snapshot {
	snap := NewSnapshot()
	for _, evt := range events {
		snap.Events[evt.ID] = evt
	}
	return snap
}
