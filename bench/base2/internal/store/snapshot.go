package store

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"time"

	"toolshed/internal/fsutil"
	"toolshed/internal/model"
	"toolshed/internal/textutil"
)

// SnapshotFile is the name of the snapshot in the data directory.
const SnapshotFile = "snapshot.json"

// snapshotVersion is the format that is written. Older ones can still be read:
// a snapshot of version 1 has no log, so the history of its records begins with
// the first event after it.
const snapshotVersion = 2

// snapshot is the state after the event Seq.
type snapshot struct {
	Version int            `json:"version"`
	Seq     int64          `json:"seq"`
	TakenAt time.Time      `json:"taken_at"`
	Items   []model.Item   `json:"items"`
	Members []model.Member `json:"members"`
	Loans   []model.Loan   `json:"loans"`
	Log     []LogEntry     `json:"log"`
}

func readSnapshot(dir string) (snapshot, error) {
	raw, err := os.ReadFile(filepath.Join(dir, SnapshotFile))
	if errors.Is(err, os.ErrNotExist) {
		return snapshot{Version: snapshotVersion}, nil
	}
	if err != nil {
		return snapshot{}, err
	}
	var snap snapshot
	if err := json.Unmarshal(raw, &snap); err != nil {
		return snapshot{}, fmt.Errorf("%s: %w", SnapshotFile, err)
	}
	if snap.Version < 1 || snap.Version > snapshotVersion {
		return snapshot{}, fmt.Errorf("%s: version %d is not supported", SnapshotFile, snap.Version)
	}
	return snap, nil
}

func writeSnapshot(dir string, snap snapshot) error {
	snap.Version = snapshotVersion
	raw, err := json.Marshal(snap)
	if err != nil {
		return err
	}
	return fsutil.WriteFile(filepath.Join(dir, SnapshotFile), append(raw, '\n'), 0o644)
}

// snapshot collects the state in the order of the IDs, so that two snapshots
// can be compared with diff.
func (s *Store) snapshot(at time.Time) snapshot {
	return snapshot{
		Seq:     s.journal.Seq(),
		TakenAt: at,
		Items:   sortedRecords(s.items),
		Members: sortedRecords(s.members),
		Loans:   sortedRecords(s.loans),
		Log:     s.log,
	}
}

func (s *Store) restore(snap snapshot) {
	for _, it := range snap.Items {
		s.putItem(it)
	}
	for _, m := range snap.Members {
		s.putMember(m)
	}
	for _, l := range snap.Loans {
		s.putLoan(l)
	}
	s.log = append(s.log, snap.Log...)
}

func sortedRecords[T any](records map[string]T) []T {
	ids := sortedIDs(records)
	list := make([]T, len(ids))
	for i, id := range ids {
		list[i] = records[id]
	}
	return list
}

func sortedIDs[T any](records map[string]T) []string {
	ids := make([]string, 0, len(records))
	for id := range records {
		ids = append(ids, id)
	}
	slices.SortFunc(ids, textutil.NaturalCompare)
	return ids
}
