package merge

import (
	"regexp"
	"slices"
	"strings"
)

// Body brings two versions of a ticket's text together without dropping a line of
// either, where Merge leaves two changed bodies to a person. A line only one side
// changed is taken as it is there, and notes both sides wrote stand one after the
// other. Where both changed the same line, and where theirs takes away what ours
// has, ours stands and lost says what theirs has instead.
//
// Without a base ("") what the two have in common stands for it.
func Body(base, ours, theirs string) (merged string, lost []string) {
	o, t := strings.Split(ours, "\n"), strings.Split(theirs, "\n")
	b := strings.Split(base, "\n")
	if base == "" {
		b = nil
		for i, at := range match(o, t) {
			if at >= 0 {
				b = append(b, o[i])
			}
		}
	}
	m := bodyMerge{base: b, ours: o, inOurs: match(b, o), gone: map[int]bool{}, add: map[int][]string{}, items: map[string]bool{}}
	at := map[string]int{}
	for i, l := range o {
		if key, _ := ItemOf(l); key != "" {
			m.items[key] = true
			at[key] = i
		}
	}
	last := -1
	m.near = slices.Clone(m.inOurs)
	for i, l := range b {
		// An item ours has ticked is still where that item is.
		if key, _ := ItemOf(l); key != "" && m.near[i] < 0 {
			next := slices.IndexFunc(m.inOurs[i:], func(n int) bool { return n >= 0 })
			if n, ok := at[key]; ok && n > last && (next < 0 || n < m.inOurs[i+next]) {
				m.near[i] = n
			}
		}
		last = max(last, m.near[i])
	}
	inTheirs := match(b, t)
	for i, k := 0, 0; i < len(b) || k < len(t); {
		from := i
		for i < len(b) && inTheirs[i] < 0 {
			i++
		}
		to := len(t)
		if i < len(b) {
			to = inTheirs[i]
		}
		m.hunk(from, i, t[k:to])
		i, k = i+1, to+1
	}
	var out []string
	for i := range len(o) + 1 {
		out = append(out, m.add[i]...)
		if i < len(o) && !m.gone[i] {
			out = append(out, o[i])
		}
	}
	return strings.Join(out, "\n"), m.lost
}

// Gone are the lines of a body that a merge of it no longer has. An item that is
// there with a tick it did not have is not gone.
func Gone(body, merged string) (gone []string) {
	left, items := map[string]int{}, map[string]bool{}
	for _, l := range strings.Split(merged, "\n") {
		left[l]++
		if key, _ := ItemOf(l); key != "" {
			items[key] = true
		}
	}
	for _, l := range strings.Split(body, "\n") {
		if left[l]--; left[l] >= 0 || strings.TrimSpace(l) == "" {
			continue
		}
		if key, open := ItemOf(l); !open || !items[key] {
			gone = append(gone, l)
		}
	}
	return gone
}

type bodyMerge struct {
	base, ours []string
	inOurs     []int            // where a line of base is in ours, -1 when it is not
	near       []int            // inOurs, and an item ours has changed where it is there
	gone       map[int]bool     // lines of ours that are replaced
	add        map[int][]string // lines that go before this one of ours
	items      map[string]bool  // the checklist items ours has
	lost       []string
}

// hunk takes over that theirs has the lines now in place of base[from:to]. A
// checklist is taken item by item: a tick is one line, and two people tick
// different ones.
func (m *bodyMerge) hunk(from, to int, now []string) {
	for i := from; i < to; i++ {
		key, _ := ItemOf(m.base[i])
		if key == "" {
			continue
		}
		at := slices.IndexFunc(now, func(l string) bool { k, _ := ItemOf(l); return k == key })
		if at < 0 {
			continue
		}
		end, nowEnd := i+1, at+1
		for end < to && isContinued(m.base[end]) {
			end++
		}
		for nowEnd < len(now) && isContinued(now[nowEnd]) {
			nowEnd++
		}
		m.hunk(from, i, now[:at])
		m.change(i, end, now[at:nowEnd])
		m.hunk(end, to, now[nowEnd:])
		return
	}
	m.change(from, to, now)
}

func (m *bodyMerge) change(from, to int, now []string) {
	if from == to && len(now) == 0 {
		return
	}
	// The part of ours between the neighbours of the change.
	start, end := 0, len(m.ours)
	for i := from - 1; i >= 0; i-- {
		if m.near[i] >= 0 {
			start = m.near[i] + 1
			for m.inOurs[i] < 0 && start < len(m.ours) && isContinued(m.ours[start]) {
				start++
			}
			break
		}
	}
	for i := to; i < len(m.base); i++ {
		if m.near[i] >= 0 {
			end = m.near[i]
			break
		}
	}
	end = max(start, end)
	was, here := m.base[from:to], m.ours[start:end]
	if slices.Equal(here, now) {
		return
	}
	untouched := slices.Equal(was, here)
	if untouched && len(was) > 0 && len(now) > 0 && !slices.ContainsFunc(was, isNote) && !unticks(was, now) {
		for i := start; i < end; i++ {
			m.gone[i] = true
		}
		m.add[start] = append(m.add[start], now...)
		return
	}
	if untouched && len(was) > 0 {
		for _, l := range was {
			if strings.TrimSpace(l) != "" && !slices.Contains(now, l) {
				m.lost = append(m.lost, "without the line: "+l)
			}
		}
	}
	for _, bl := range blocks(now) {
		key, open := ItemOf(bl[0])
		switch {
		case holds(here, bl), strings.TrimSpace(strings.Join(bl, "")) == "":
		case key != "" && m.items[key]:
			if !open || len(bl) > 1 {
				m.lost = append(m.lost, bl...)
			}
		case len(was) == 0 || untouched || key != "" || isNote(bl[0]):
			m.add[end] = append(m.add[end], bl...)
		default:
			m.lost = append(m.lost, bl...)
		}
	}
}

// unticks says that a change takes nothing but a tick or its proof away.
func unticks(was, now []string) bool {
	key, open := ItemOf(was[0])
	nowKey, nowOpen := ItemOf(now[0])
	return key != "" && key == nowKey && !open && nowOpen
}

var (
	item     = regexp.MustCompile(`^\s*[-*+] \[(.)\] (.*)$`)
	noteHead = regexp.MustCompile(`^- \*\*\d{4}-\d\d-\d\d `)
)

func isNote(line string) bool { return noteHead.MatchString(line) }

// ItemOf is the text of a checklist item, "" for any other line, and whether its
// box is empty.
func ItemOf(line string) (text string, open bool) {
	f := item.FindStringSubmatch(line)
	if f == nil {
		return "", false
	}
	return strings.TrimSpace(f[2]), f[1] == " "
}

// isContinued says that a line belongs to the item or the note above it.
func isContinued(line string) bool {
	return line != "" && (line[0] == ' ' || line[0] == '\t') && !item.MatchString(line)
}

// blocks cuts lines before every item and every note.
func blocks(lines []string) (out [][]string) {
	for i, l := range lines {
		if key, _ := ItemOf(l); i == 0 || key != "" || isNote(l) {
			out = append(out, nil)
		}
		out[len(out)-1] = append(out[len(out)-1], l)
	}
	return out
}

// holds reports whether lines has all of part in one piece, blank ends aside.
func holds(lines, part []string) bool {
	for len(part) > 0 && strings.TrimSpace(part[len(part)-1]) == "" {
		part = part[:len(part)-1]
	}
	for i := 0; i+len(part) <= len(lines); i++ {
		if len(part) > 0 && slices.Equal(lines[i:i+len(part)], part) {
			return true
		}
	}
	return false
}

// matchMax bounds the table match builds. Two texts beyond it, once their common
// ends are off, have nothing in common for it.
const matchMax = 16 << 20

// match says for every line of a which line of b it is, -1 for none: a longest
// common subsequence.
func match(a, b []string) []int {
	out := make([]int, len(a))
	for i := range out {
		out[i] = -1
	}
	head := 0
	for head < len(a) && head < len(b) && a[head] == b[head] {
		out[head] = head
		head++
	}
	na, nb := len(a), len(b)
	for na > head && nb > head && a[na-1] == b[nb-1] {
		na, nb = na-1, nb-1
		out[na] = nb
	}
	h, w := na-head, nb-head
	if h == 0 || w == 0 || h > matchMax/w {
		return out
	}
	length := make([]int32, (h+1)*(w+1))
	for i := h - 1; i >= 0; i-- {
		for j := w - 1; j >= 0; j-- {
			if a[head+i] == b[head+j] {
				length[i*(w+1)+j] = length[(i+1)*(w+1)+j+1] + 1
			} else {
				length[i*(w+1)+j] = max(length[(i+1)*(w+1)+j], length[i*(w+1)+j+1])
			}
		}
	}
	for i, j := 0, 0; i < h && j < w; {
		switch {
		case a[head+i] == b[head+j]:
			out[head+i] = head + j
			i, j = i+1, j+1
		case length[(i+1)*(w+1)+j] >= length[i*(w+1)+j+1]:
			i++
		default:
			j++
		}
	}
	return out
}
