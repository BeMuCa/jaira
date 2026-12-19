package web

import (
	"crypto/sha256"
	"encoding/hex"
	"strings"
)

// RepoKey is the name a repository has in /api/repos/{repo}/: a slug of its
// directory name and the first six hex digits of a hash of its canonical path
// (core/project.Canonical), as in "jaira-3f9a1c". The slug is for the person
// reading the address; the hash is what keeps two checkouts called "app" apart
// and the key the same after a restart.
func RepoKey(canonicalPath string) string {
	sum := sha256.Sum256([]byte(canonicalPath))
	return slug(baseName(canonicalPath)) + "-" + hex.EncodeToString(sum[:])[:6]
}

// baseName is the last element of a path in either spelling: the registry
// holds the paths of the machine jaira runs on, but a test or a copied
// projects.json may carry the other kind, and filepath.Base only knows its own.
func baseName(p string) string {
	p = strings.TrimRight(p, `/\`)
	if i := strings.LastIndexAny(p, `/\`); i >= 0 {
		p = p[i+1:]
	}
	return p
}

// slug lowercases s and squeezes every run of characters outside [a-z0-9]
// into one dash. A name with nothing left is "repo".
func slug(s string) string {
	var b strings.Builder
	dash := false
	for _, r := range strings.ToLower(s) {
		if r >= 'a' && r <= 'z' || r >= '0' && r <= '9' {
			if dash && b.Len() > 0 {
				b.WriteByte('-')
			}
			dash = false
			b.WriteRune(r)
			continue
		}
		dash = true
	}
	if b.Len() == 0 {
		return "repo"
	}
	return b.String()
}
