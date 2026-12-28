package tui

import (
	"fmt"
	"maps"
	"slices"
	"strings"
	"unicode"

	"charm.land/lipgloss/v2"

	"github.com/BeMuCa/jaira/core/inbox"
	"github.com/BeMuCa/jaira/core/ticket"
)

// suggestRows is the most suggestions on screen at once.
const suggestRows = 6

// suggestion is something the @ being typed can point at: what is written for
// it, and how the list shows it.
type suggestion struct{ insert, label string }

// chatAt is the place of an @ in the line being written in a chat, counted from
// 1; the zero value is none.
type chatAt struct {
	chat chatKey
	at   int
}

// peopleIn are the people a message points at with @.
func (m *Model) peopleIn(text string) []inbox.Ref {
	if !strings.Contains(text, "@") {
		return nil
	}
	return inbox.Circle{Names: m.chatNames, Slugs: m.chatPerson}.PersonRefs(boardPeople.Load(), text, m.isMe)
}

// onePerPerson drops the refs to a person an earlier one already leads to.
func onePerPerson(refs []inbox.Ref) []inbox.Ref {
	seen := map[string]bool{}
	return slices.DeleteFunc(refs, func(r inbox.Ref) bool {
		was := seen[r.Person]
		seen[r.Person] = r.Person != ""
		return was
	})
}

// openChatPartner opens the conversation with a person by their slug. Somebody
// not active here joins the people for as long as the cursor is on them.
func (m *Model) openChatPartner(slug string) {
	i := slices.Index(m.chatPartners, slug)
	if i < 0 {
		i = len(m.chatPartners)
		m.chatPartners = append(m.chatPartners, slug)
	}
	m.chatIdx, m.chatFocus, m.chatStatus = i, chatConversation, ""
	m.loadChat()
}

// markPeople colours in lines, which is clean wrapped, every @ and name of the
// refs to people. Wrapping moves only spaces, so the n-th letter stays the n-th.
func markPeople(lines []string, clean string, refs []inbox.Ref) {
	if len(refs) == 0 {
		return
	}
	names := make([]string, len(refs))
	for i, r := range refs {
		names[i] = r.Name
	}
	var marked []bool
	spans, at := inbox.PeopleSpans(clean, names), 0
	for i, r := range clean {
		for at < len(spans) && i >= spans[at][1] {
			at++
		}
		if !unicode.IsSpace(r) {
			marked = append(marked, at < len(spans) && i >= spans[at][0])
		}
	}
	n := 0
	for i, line := range lines {
		var out, run strings.Builder
		flush := func() {
			if run.Len() > 0 {
				out.WriteString(styMention.Render(run.String()))
				run.Reset()
			}
		}
		for _, r := range line {
			if unicode.IsSpace(r) {
				flush()
				out.WriteRune(r)
				continue
			}
			if n < len(marked) && marked[n] {
				run.WriteRune(r)
			} else {
				flush()
				out.WriteRune(r)
			}
			n++
		}
		flush()
		lines[i] = out.String()
	}
}

var styMention = lipgloss.NewStyle().Foreground(colAccent).Underline(true)

// suggestions is what the @ at the end of the line being written can become:
// people, then milestones, then tickets, by the start of a name, a word of it or
// a handle. There are none once a whole name is followed by a space, or when the
// line already says the only one: enter sends then.
func (m *Model) suggestions() []suggestion {
	if m.mode != modeComms || m.commsTab != commsChat || m.chatFocus != chatTyping {
		return nil
	}
	at, typed, ok := inbox.OpenMention(m.chatInput())
	if !ok || m.chatPickOff == (chatAt{m.chatKey(), at + 1}) || strings.HasPrefix(typed, " ") {
		return nil
	}
	listed := boardPeople.Load()
	known := inbox.PeopleNames(listed, slices.Collect(maps.Values(m.chatNames))...)
	if strings.Contains(typed, " ") && inbox.NameLeads(typed, known) {
		return nil
	}
	typed = strings.ToLower(typed)
	starts := func(name string) bool {
		name = strings.ToLower(name)
		return strings.HasPrefix(name, typed) || typed != "" && strings.Contains(name, " "+typed)
	}
	var out []suggestion
	seen := map[string]bool{}
	for _, n := range known {
		who := listed.Canonical(n)
		if key := strings.ToLower(who); starts(n) && !seen[key] && !m.isMe(who) {
			seen[key] = true
			out = append(out, suggestion{who, inbox.Clean(who)})
		}
	}
	slices.SortFunc(out, func(a, b suggestion) int { return strings.Compare(strings.ToLower(a.label), strings.ToLower(b.label)) })
	names := map[string]int{}
	for _, ms := range m.milestones {
		names[ms.Name]++
	}
	for _, ms := range m.milestones {
		if starts(ms.Name) || strings.HasPrefix(strings.ToLower(ms.ID), typed) {
			insert := ms.Name
			if names[ms.Name] > 1 {
				insert = ms.ID
			}
			out = append(out, suggestion{insert, "milestone " + inbox.Clean(ms.Name)})
		}
	}
	for _, t := range m.allTickets {
		h := ticket.Handle(t.ID)
		if strings.HasPrefix(strings.ToLower(h), typed) || !strings.Contains(typed, " ") && starts(t.Title) {
			out = append(out, suggestion{h, h + "  " + inbox.Clean(t.Title)})
		}
	}
	if len(out) == 1 && strings.EqualFold(out[0].insert, typed) {
		return nil
	}
	return out
}

// keySuggest is a key while suggestions are shown, and says whether it was
// theirs: the arrows pick, enter and tab take, esc closes the list for this @.
func (m *Model) keySuggest(s string) bool {
	list := m.suggestions()
	if len(list) == 0 {
		return false
	}
	pick := min(m.chatPick, len(list)-1)
	at, _, _ := inbox.OpenMention(m.chatInput())
	switch s {
	case "down":
		m.chatPick = (pick + 1) % len(list)
	case "up":
		m.chatPick = (pick + len(list) - 1) % len(list)
	case "enter", "tab":
		m.setChatInput(m.chatInput()[:at+1] + list[pick].insert + " ")
		m.chatPick = 0
	case "esc":
		m.chatPick, m.chatPickOff = 0, chatAt{m.chatKey(), at + 1}
	default:
		return false
	}
	return true
}

// typedOn is the line being written having changed: the list starts at its top
// again, and one closed with esc stays closed only while its @ is the last.
func (m *Model) typedOn() {
	m.chatPick = 0
	if at, _, ok := inbox.OpenMention(m.chatInput()); !ok || m.chatPickOff != (chatAt{m.chatKey(), at + 1}) {
		m.chatPickOff = chatAt{}
	}
}

// overSuggestions draws the suggestions over the foot of the chat, next to the
// line being written.
func (m *Model) overSuggestions(chat string, rows int, list []suggestion) string {
	pick := min(m.chatPick, len(list)-1)
	start, end := fitWindow(pick, rowCosts(len(list)), max(1, min(suggestRows, rows-3)))
	labels := make([]string, 0, end-start)
	for _, s := range list[start:end] {
		labels = append(labels, s.label)
	}
	return m.overChatList(chat, rows, rows, fmt.Sprintf("@ %d of %d", pick+1, len(list)), labels, pick-start)
}
