package refsync

import "github.com/BeMuCa/jaira/core/gitref"

// Refs is one reading of the ticket refs of this clone. The board keeps it and
// lists from it again until something says a ref moved, so that showing the same
// refs twice starts no git process. It never changes; a write must not be judged
// by it but by the Syncer, which reads the refs anew each time.
type Refs struct {
	y  *Syncer
	of map[string]gitref.Local // nil: this board carries no tickets on refs
}

// ReadRefs reads the refs of every ticket this clone knows, in one git
// invocation.
func (y *Syncer) ReadRefs() (*Refs, error) {
	if y == nil || y.Usable() != nil {
		return &Refs{y: y}, nil
	}
	of, err := y.Repo.States()
	if err != nil {
		return nil, err
	}
	return &Refs{y: y, of: of}, nil
}

// newest is the commit each ticket is read from, by id.
func (r *Refs) newest() map[string]string {
	out := make(map[string]string, len(r.of))
	for id, l := range r.of {
		if sha := l.Newest(); sha != "" {
			out[id] = sha
		}
	}
	return out
}
