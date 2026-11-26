package inbox

import (
	"crypto/sha1"
	"encoding/hex"
	"strings"

	"github.com/BeMuCa/jaira/core/identity"
)

// Slug names the inbox of the person called name: identity.Slug, then the first
// eight hex digits of a hash of the name itself. identity.Slug alone folds
// different names together, and the hash keeps their inboxes apart. Sending and
// reading both go through here, so they always agree on the name.
func Slug(name string) string {
	sum := sha1.Sum([]byte(strings.ToLower(strings.TrimSpace(name))))
	return identity.Slug(name) + "-" + hex.EncodeToString(sum[:])[:8]
}
