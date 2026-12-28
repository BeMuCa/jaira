package store

import "fmt"

// Forgotten returns the IDs of the members whose personal data must not be in
// any file.
func (s *Store) Forgotten() map[string]bool {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return s.forgotten()
}

func (s *Store) forgotten() map[string]bool {
	ids := map[string]bool{}
	for id, m := range s.members {
		if m.Forgotten {
			ids[id] = true
		}
	}
	return ids
}

// EraseForgotten removes the personal data of the forgotten members from the
// snapshot and the journal. It looks at what is in the files and not at what an
// earlier run may have done, so it can be repeated after a crash at any point.
func (s *Store) EraseForgotten() error {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.eraseForgotten()
}

func (s *Store) eraseForgotten() error {
	forgotten := s.forgotten()
	if len(forgotten) == 0 {
		return nil
	}
	if err := eraseFromSnapshot(s.dir, forgotten); err != nil {
		return fmt.Errorf("%s: erase forgotten members: %w", SnapshotFile, err)
	}
	if err := s.journal.Forget(forgotten); err != nil {
		return fmt.Errorf("journal: erase forgotten members: %w", err)
	}
	return nil
}

func eraseFromSnapshot(dir string, forgotten map[string]bool) error {
	snap, err := readSnapshot(dir)
	if err != nil {
		return err
	}
	changed := false
	for i, m := range snap.Members {
		if clean := m.Forget(); forgotten[m.ID] && m != clean {
			snap.Members[i], changed = clean, true
		}
	}
	if !changed {
		return nil
	}
	return writeSnapshot(dir, snap)
}
