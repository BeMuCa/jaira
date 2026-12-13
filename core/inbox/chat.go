package inbox

import (
	"errors"
	"regexp"
	"sort"
	"strings"

	"github.com/BeMuCa/jaira/core/gitref"
)

// ChatRepo is what Chat and Partners read from. *gitref.Repo implements it.
type ChatRepo interface {
	ReadInbox(to, from string) ([]byte, string, error)
	ListInboxPairs() ([]string, error)
}

// ChatLine is one message of a conversation. Out says whether the reader wrote
// it.
type ChatLine struct {
	Mail
	Out bool
}

// Chat is the conversation between the reader and the person with slug other:
// what other wrote to any of the reader's slugs, and what the reader wrote to
// other, oldest first. It reads the refs the clone has and does not fetch. A
// missing ref is empty, and an unreadable ref or line is skipped, so one bad
// ref does not hide the rest of the conversation.
func Chat(r ChatRepo, mine []string, other string) ([]ChatLine, error) {
	var lines []ChatLine
	for _, me := range mine {
		incoming, err := readMail(r, me, other)
		if err != nil {
			return nil, err
		}
		outgoing, err := readMail(r, other, me)
		if err != nil {
			return nil, err
		}
		for _, m := range incoming {
			lines = append(lines, ChatLine{Mail: m})
		}
		for _, m := range outgoing {
			lines = append(lines, ChatLine{Mail: m, Out: true})
		}
	}
	sort.SliceStable(lines, func(i, j int) bool { return lines[i].At.Before(lines[j].At) })
	return lines, nil
}

// Partners lists the slugs of the people the reader has a ref to or from, sorted.
// It reads the refs the clone has and does not fetch.
func Partners(r ChatRepo, mine []string) ([]string, error) {
	isMine := map[string]bool{}
	for _, m := range mine {
		isMine[m] = true
	}
	pairs, err := r.ListInboxPairs()
	if err != nil {
		return nil, err
	}
	seen := map[string]bool{}
	var out []string
	for _, p := range pairs {
		to, from, ok := strings.Cut(p, "/")
		if !ok {
			continue
		}
		var partner string
		switch {
		case isMine[to] && !isMine[from]:
			partner = from
		case isMine[from] && !isMine[to]:
			partner = to
		default:
			continue
		}
		if !seen[partner] {
			seen[partner] = true
			out = append(out, partner)
		}
	}
	sort.Strings(out)
	return out, nil
}

// readMail is the messages on the ref to <- from. A missing or unreadable ref
// gives none; only a missing git binary is an error, since then no ref can be
// read at all.
func readMail(r ChatRepo, to, from string) ([]Mail, error) {
	content, _, err := r.ReadInbox(to, from)
	if errors.Is(err, gitref.ErrNoGit) {
		return nil, err
	}
	if err != nil {
		return nil, nil
	}
	var out []Mail
	for _, rc := range Parse(content) {
		if !rc.Unreadable {
			out = append(out, rc.Mail)
		}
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
