package journal

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"time"
)

// FileName is the name of the journal in the data directory.
const FileName = "journal.jsonl"

// Journal is the open journal file. It is not safe for concurrent use; the
// store serialises access.
type Journal struct {
	path string
	file *os.File
	size int64
	seq  int64
}

// Recovery reports what Open had to repair.
type Recovery struct {
	// CutBytes is the length of a torn last line that was cut off.
	CutBytes int64
	// Line is the number of that line.
	Line int
}

// Open opens the journal in dir, creating it if needed, and calls apply for
// every event in it. A last line that is not complete is the trace of a crash
// in the middle of a write: the change was never confirmed, so it is cut off.
// A broken line anywhere else means the file was damaged and is an error.
func Open(dir string, apply func(Event) error) (*Journal, Recovery, error) {
	path := filepath.Join(dir, FileName)
	f, err := os.OpenFile(path, os.O_RDWR|os.O_CREATE, 0o644)
	if err != nil {
		return nil, Recovery{}, err
	}
	j := &Journal{path: path, file: f}
	rec, err := j.replay(apply)
	if err != nil {
		f.Close()
		return nil, Recovery{}, fmt.Errorf("%s: %w", FileName, err)
	}
	return j, rec, nil
}

func (j *Journal) replay(apply func(Event) error) (Recovery, error) {
	raw, err := io.ReadAll(j.file)
	if err != nil {
		return Recovery{}, err
	}
	rest := raw
	for line := 1; len(rest) > 0; line++ {
		text, after, complete := bytes.Cut(rest, []byte("\n"))
		ev, err := parseLine(text)
		if err != nil && len(after) == 0 {
			cut := int64(len(rest))
			return Recovery{CutBytes: cut, Line: line}, j.truncate(int64(len(raw)) - cut)
		}
		if err != nil {
			return Recovery{}, fmt.Errorf("line %d: %w", line, err)
		}
		if line > 1 && ev.Seq != j.seq+1 {
			return Recovery{}, fmt.Errorf("line %d: event %d follows event %d", line, ev.Seq, j.seq)
		}
		if err := apply(ev); err != nil {
			return Recovery{}, fmt.Errorf("line %d: %w", line, err)
		}
		j.seq = ev.Seq
		if !complete {
			return Recovery{}, j.finishLine(int64(len(raw)))
		}
		rest = after
	}
	j.size = int64(len(raw))
	return Recovery{}, nil
}

func parseLine(text []byte) (Event, error) {
	var ev Event
	if err := json.Unmarshal(text, &ev); err != nil {
		return Event{}, fmt.Errorf("broken event: %w", err)
	}
	if ev.Seq < 1 || ev.Type == "" || len(ev.Data) == 0 {
		return Event{}, errors.New("broken event: seq, type or data missing")
	}
	return ev, nil
}

// finishLine adds the line end to a last event that is whole without it, as an
// editor may leave it.
func (j *Journal) finishLine(size int64) error {
	if _, err := j.file.WriteAt([]byte("\n"), size); err != nil {
		return err
	}
	j.size = size + 1
	return j.file.Sync()
}

func (j *Journal) truncate(size int64) error {
	if err := j.file.Truncate(size); err != nil {
		return err
	}
	j.size = size
	return j.file.Sync()
}

// Seq returns the number of the last event.
func (j *Journal) Seq() int64 { return j.seq }

// SetSeq continues numbering after seq when the journal itself is behind it,
// which is the case after its events have moved to a snapshot.
func (j *Journal) SetSeq(seq int64) { j.seq = max(j.seq, seq) }

// Append writes one event and returns once it is safely on disk.
func (j *Journal) Append(at time.Time, by, eventType string, data any) (Event, error) {
	ev, err := NewEvent(j.seq+1, at, by, eventType, data)
	if err != nil {
		return Event{}, err
	}
	line, err := json.Marshal(ev)
	if err != nil {
		return Event{}, fmt.Errorf("encode event: %w", err)
	}
	line = append(line, '\n')
	if _, err := j.file.WriteAt(line, j.size); err != nil {
		// Leave no half line behind, the next event would be glued to it.
		return Event{}, errors.Join(fmt.Errorf("write journal: %w", err), j.truncate(j.size))
	}
	if err := j.file.Sync(); err != nil {
		return Event{}, errors.Join(fmt.Errorf("sync journal: %w", err), j.truncate(j.size))
	}
	j.size += int64(len(line))
	j.seq = ev.Seq
	return ev, nil
}

// Reset empties the journal. Numbering goes on where it was.
func (j *Journal) Reset() error { return j.truncate(0) }

// Close closes the file.
func (j *Journal) Close() error { return j.file.Close() }
