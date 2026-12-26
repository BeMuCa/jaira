package shipped

import (
	"bytes"
	"compress/gzip"
	"embed"
	"fmt"
	"io"
	"strings"
)

// laneFS holds the content of every built-in lane version a release shipped,
// one gzip file per version, written by scripts/shipped-history.sh. The
// manifest's hashes say that a file is one of ours; telling which version an
// edited file was made from needs the text.
//
//go:embed lanes/*.md.gz
var laneFS embed.FS

// LaneVersions returns every archived version of the built-in lane id, this
// binary's own among them, in no meaningful order.
func LaneVersions(id string) ([][]byte, error) {
	names, err := laneFS.ReadDir("lanes")
	if err != nil {
		return nil, err
	}
	var out [][]byte
	for _, n := range names {
		if !strings.HasPrefix(n.Name(), id+".") {
			continue
		}
		b, err := unzip("lanes/" + n.Name())
		if err != nil {
			return nil, fmt.Errorf("%s: %w", n.Name(), err)
		}
		out = append(out, b)
	}
	return out, nil
}

func unzip(name string) ([]byte, error) {
	z, err := laneFS.ReadFile(name)
	if err != nil {
		return nil, err
	}
	r, err := gzip.NewReader(bytes.NewReader(z))
	if err != nil {
		return nil, err
	}
	return io.ReadAll(r)
}
