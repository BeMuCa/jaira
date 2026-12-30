package ticket

import (
	"path/filepath"
	"slices"
	"strings"
)

// TitleHistory is a recorder that knows what a ticket was called before.
type TitleHistory interface{ PastTitles(id string) []string }

// retitle carries a new title into the heading NewBody wrote. A heading is
// jaira's own, and follows, when it says the title the ticket had, one it had
// before (past), or what named its file: a title set by an older jaira left the
// heading behind, and setting the title again brings it up. Any other heading
// somebody wrote by hand, and it stays.
func retitle(d *Doc, was, file string, past func() []string) {
	title, _, err := d.Scalar(FieldTitle)
	title = strings.Join(strings.Fields(title), " ")
	if err != nil || title == "" {
		return
	}
	body := d.Body()
	lines := strings.Split(body, "\n")
	i := 0
	for i < len(lines) && strings.TrimSpace(lines[i]) == "" {
		i++
	}
	if i == len(lines) {
		return
	}
	heading, ok := strings.CutPrefix(strings.TrimRight(lines[i], " \t\r"), "# ")
	heading = strings.Join(strings.Fields(heading), " ")
	if !ok || heading == title {
		return
	}
	same := func(t string) bool { return heading == strings.Join(strings.Fields(HideHomeIn(t)), " ") }
	_, slug, _ := strings.Cut(strings.TrimSuffix(filepath.Base(file), ".md"), "-")
	// A slug cut short says nothing about the words behind the cut, which
	// somebody may have added by hand.
	if !same(was) && (Slug(heading) != slug || len(slugAll(heading)) > slugMax) && !(past != nil && slices.ContainsFunc(past(), same)) {
		return
	}
	end := ""
	if strings.HasSuffix(lines[i], "\r") {
		end = "\r"
	}
	lines[i] = "# " + title + end
	d.SetBody(strings.Join(lines, "\n"))
}
