package refsync

import "github.com/BeMuCa/jaira/core/outbox"

// SetListBox swaps the outbox listing Flush uses, and returns what puts the
// real one back.
func SetListBox(f func(*outbox.Box) ([]outbox.Entry, error)) (restore func()) {
	old := listBox
	listBox = f
	return func() { listBox = old }
}

// MergeRefused is what Flush does with a refused ticket write.
func MergeRefused(y *Syncer, rep *Report) { y.mergeRefusedTicket(rep) }

// SendForTest sends one ticket write as a flush that listed it earlier would.
func SendForTest(y *Syncer, id string, content []byte, lease string) (string, error) {
	return sender{y.Repo, y}.Write(id, content, lease)
}

// DeleteForTest is SendForTest for a delete.
func DeleteForTest(y *Syncer, id, lease string) error { return sender{y.Repo, y}.Delete(id, lease) }
