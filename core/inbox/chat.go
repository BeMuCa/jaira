package inbox

import (
	"regexp"
	"sort"
	"strings"

	"github.com/BeMuCa/jaira/core/people"
)

// ChatLine is one message of a conversation. Out says whether the reader wrote
// it.
type ChatLine struct {
	Mail
	Out bool
	Key string // of the message, as of its inbox entry
}

// Chats is this computer's copy of the user's messages in this repository, by
// the slug of the name l gives the other person, each oldest first. It reads the
// copy and not the refs, so a conversation outlives them.
func (b *Box) Chats(l *people.List) (map[string][]ChatLine, error) {
	all, err := History(b.Home, b.Repo.Board())
	if err != nil {
		return nil, err
	}
	out, names := map[string][]ChatLine{}, b.namesOn(l)
	for _, s := range all {
		if s.Unproven {
			continue // it may not be theirs, and a chat is where one answers
		}
		me, other := s.To, s.From
		if s.Out {
			me, other = s.From, s.To
		}
		if !isOne(l, names, me) {
			continue // somebody else's, who uses this computer too
		}
		slug := Slug(l.Canonical(other))
		out[slug] = append(out[slug], ChatLine{Mail: *s.Mail, Out: s.Out, Key: s.Key})
	}
	for _, lines := range out {
		sort.SliceStable(lines, func(i, j int) bool { return lines[i].At.Before(lines[j].At) })
	}
	return out, nil
}

// mention is an @ followed by a name: letters, digits and . _ -.
var mention = regexp.MustCompile(`@([\p{L}\p{N}_.-]+)`)

// Mentions are the names a message text points at with @, in the order they
// first appear, each once, with trailing dots dropped ("@GK1QGT." is GK1QGT).
// They are names only: whether one is a ticket or a milestone is the reader's
// to find out, and a name that is neither points at nothing.
func Mentions(text string) []string {
	var out []string
	seen := map[string]bool{}
	for _, m := range mention.FindAllStringSubmatch(text, -1) {
		name := strings.TrimRight(m[1], ".")
		if name != "" && !seen[name] {
			seen[name] = true
			out = append(out, name)
		}
	}
	return out
}
