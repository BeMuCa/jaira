package cli

import (
	"encoding/json"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/BeMuCa/jaira/core/ticket"
)

// The page offers, in each place a ticket can lie, only what the API takes
// there. The table is the page's own (places.json, read by places.ts), so the
// two cannot drift apart: every place and action is written here for real.
func TestWebPlacesTableMatchesTheAPI(t *testing.T) {
	raw, err := os.ReadFile("../../core/web/ui/src/features/edit-ticket/model/places.json")
	if err != nil {
		t.Fatal(err)
	}
	var table map[string][]string
	if err := json.Unmarshal(raw, &table); err != nil {
		t.Fatal(err)
	}
	actions := []struct{ name, method, path, body string }{
		{"fields", "PATCH", "", `{"goal":"x"}`},
		{"assignee", "PATCH", "", `{"assignee":"x"}`},
		{"items", "PATCH", "/dod/1", `{"state":"doing"}`},
		{"add-item", "POST", "/dod", `{"items":["x"]}`},
		{"note", "POST", "/notes", `{"text":"x"}`},
		{"tags", "POST", "/tags", `{"add":["x"]}`},
		{"milestones", "POST", "/milestones", `{"add":["round"]}`},
		{"epics", "EPIC", "", ``},
		{"claim", "POST", "/claim", ``},
		{"follow-up", "FOLLOW", "", ``},
		{"reject", "POST", "/reject", `{"why":"x"}`},
		{"archive", "POST", "/archive", ``},
		{"delete", "DELETE", "", ``},
		{"restore", "POST", "/restore", ``},
		// A lane no placed ticket is in: a move to the lane it is in writes nothing.
		{"move", "POST", "/move", `{"to":"blocked","reason":"x"}`},
	}
	if len(table) != 6 {
		t.Fatalf("places = %v", table)
	}
	// An unknown lane is read only wherever the ticket lies.
	table["unknown-lane-ref"] = table["unknown-lane"]
	for place, takes := range table {
		for _, a := range actions {
			t.Run(place+"/"+a.name, func(t *testing.T) {
				b, id := placed(t, place)
				method, path, body, base := a.method, "/"+id+a.path, a.body, b.base
				switch a.method {
				case "EPIC":
					method, base, path, body = "POST", strings.TrimSuffix(b.base, "/tickets"), "/epics/big/tickets", `{"id":`+quote(id)+`}`
				case "FOLLOW":
					method, path, body = "POST", "", `{"title":"f","follows":`+quote(id)+`}`
				case "DELETE":
					body = `{"confirm":` + quote(ticket.Handle(id)) + `}`
				}
				// The page names the version it read with a decision, and with
				// what takes a ticket off the board.
				if slices.Contains([]string{"move", "reject", "archive", "delete"}, a.name) {
					if body == "" {
						body = "{}"
					}
					body = strings.Replace(strings.TrimSuffix(body, "}")+`,"version":`+quote(b.want(200, "GET", "/"+id, "")["version"].(string))+`}`, "{,", "{", 1)
				}
				w := webDo(t, b.h, method, base+path, body)
				if took := w.Code == 200; took != slices.Contains(takes, a.name) {
					t.Errorf("%s on %s: %d %s; the table says taken=%v", a.name, place, w.Code, w.Body, !took)
				}
			})
		}
	}
}

// placed is a fresh board with one ticket lying at place, and a milestone and
// an epic to put it into.
func placed(t *testing.T, place string) (*writeBoard, string) {
	t.Helper()
	var dir, id string
	if place == "behind" {
		dir, id, _, _ = staleOnDisk(t)
	} else {
		dir, _ = twoBoards(t)
		// Assigned: a move on a ref claims nobody, and the gate wants somebody.
		id = createTicket(t, dir, "Placed", "--assignee", "ada")
		if !strings.HasSuffix(place, "ref") {
			if out, err := runCLI(t, dir, "pull", id); err != nil {
				t.Fatalf("pull: %v\n%s", err, out)
			}
		}
	}
	for _, args := range [][]string{{"milestone", "create", "round"}, {"epic", "create", "big"}} {
		if out, err := runCLI(t, dir, args...); err != nil {
			t.Fatalf("%v: %v\n%s", args, err, out)
		}
	}
	b := hubOver(t, dir)
	switch place {
	case "logbook":
		fileAway(t, webSrc(t, dir).s, id, filepath.Join(ticket.LogbookSubdir, "al-20261001"), "")
	case "archive":
		fileAway(t, webSrc(t, dir).s, id, ticket.ArchiveSubdir, "")
	case "unknown-lane":
		editTicketFile(t, webSrc(t, dir), id, "elsewhere", "", "")
	case "unknown-lane-ref":
		if _, err := webSrc(t, dir).y.Rewrite(id, func(t *ticket.Ticket) error { return t.Doc().SetScalar(ticket.FieldStatus, "elsewhere") }); err != nil {
			t.Fatal(err)
		}
	}
	return b, id
}
