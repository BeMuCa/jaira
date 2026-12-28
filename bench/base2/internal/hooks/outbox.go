package hooks

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"

	"toolshed/internal/fsutil"
)

// OutboxFile is the name of the file with the pending deliveries.
const OutboxFile = "outbox.json"

func outboxPath(dir string) string { return filepath.Join(dir, OutboxFile) }

func readOutbox(path string) ([]*delivery, error) {
	raw, err := os.ReadFile(path)
	if errors.Is(err, os.ErrNotExist) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	var pending []*delivery
	if err := json.Unmarshal(raw, &pending); err != nil {
		return nil, fmt.Errorf("%s: %w", OutboxFile, err)
	}
	return pending, nil
}

func writeOutbox(path string, pending []*delivery) error {
	if pending == nil {
		pending = []*delivery{}
	}
	raw, err := json.Marshal(pending)
	if err != nil {
		return err
	}
	// Bodies contain the data of members, so the file is private.
	return fsutil.WriteFile(path, append(raw, '\n'), 0o600)
}
