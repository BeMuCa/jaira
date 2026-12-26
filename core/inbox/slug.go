package inbox

import (
	"crypto/sha1"
	"encoding/hex"
	"regexp"
	"strings"

	"github.com/BeMuCa/jaira/core/identity"
)

// slugHash is the trailing hash Slug adds.
var slugHash = regexp.MustCompile(`-[0-9a-f]{8}$`)

// Slug names the inbox of the person called name: identity.Slug, then the first
// eight hex digits of a hash of the name itself. identity.Slug alone folds
// different names together, and the hash keeps their inboxes apart. Sending and
// reading both go through here, so they always agree on the name.
func Slug(name string) string {
	sum := sha1.Sum([]byte(strings.ToLower(strings.TrimSpace(name))))
	return identity.Slug(name) + "-" + hex.EncodeToString(sum[:])[:8]
}

// Unslug is a slug without the hash Slug adds: the name it was made from, as
// far as a slug keeps it. A slug without a hash is returned as it is.
func Unslug(slug string) string {
	return slugHash.ReplaceAllString(slug, "")
}
