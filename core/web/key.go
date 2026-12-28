package web

import (
	"crypto/sha256"
	"encoding/hex"
	"strings"
)

// ProjectKey is the name a project has in an address, /api/repos/{key}/ and
// /p/{key}/: a slug of its
// directory name and the first six hex digits of a hash of its canonical path
// (core/project.Canonical), as in "jaira-3f9a1c". The slug is for the person
// reading the address; the hash is what keeps two checkouts called "app" apart
// and the key the same after a restart.
func ProjectKey(canonicalPath string) string {
	sum := sha256.Sum256([]byte(canonicalPath))
	return slug(baseName(canonicalPath)) + "-" + hex.EncodeToString(sum[:])[:6]
}

// ProjectNames is what each of these projects is called to a person: its directory,
// with the whole path where two have the same.
func ProjectNames(roots []string) []string {
	out, count := make([]string, len(roots)), map[string]int{}
	for _, root := range roots {
		count[baseName(root)]++
	}
	for i, root := range roots {
		if out[i] = baseName(root); count[out[i]] > 1 {
			out[i] += " (" + root + ")"
		}
	}
	return out
}

// baseName is the last element of a path in either spelling: a copied
// projects.json may carry another system's, and filepath.Base only knows its own.
func baseName(p string) string {
	p = strings.TrimRight(p, `/\`)
	if i := strings.LastIndexAny(p, `/\`); i >= 0 {
		p = p[i+1:]
	}
	return p
}

// slug lowercases s and squeezes every run of characters outside [a-z0-9]
// into one dash. A name with nothing left is "project".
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
		return "project"
	}
	return b.String()
}
