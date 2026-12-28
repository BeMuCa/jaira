package web

import (
	"encoding/json"
	"errors"
	"net/http/httptest"
	"slices"
	"strings"
	"testing"
)

func TestANewTicketNamesEveryFieldItMisses(t *testing.T) {
	const full = `{"title":"T","goal":"g","context":"c","dod":["d"],"assignee":"ada"}`
	cases := []struct {
		name, body string
		code       int
		missing    []string
	}{
		{"nothing", `{}`, 400, []string{"title", "goal", "context", "dod", "assignee"}},
		{"title only", `{"title":"T"}`, 400, []string{"goal", "context", "dod", "assignee"}},
		{"blanks count as empty", `{"title":"T","goal":" ","context":"\n","dod":[""," "],"assignee":"\t"}`, 400, []string{"goal", "context", "dod", "assignee"}},
		{"no goal", strings.Replace(full, `"g"`, `""`, 1), 400, []string{"goal"}},
		{"no context", strings.Replace(full, `"c"`, `""`, 1), 400, []string{"context"}},
		{"no definition of done", strings.Replace(full, `["d"]`, `[]`, 1), 400, []string{"dod"}},
		{"no assignee", strings.Replace(full, `"ada"`, `""`, 1), 400, []string{"assignee"}},
		{"a line break in the title", strings.Replace(full, `"T"`, `"T\nstatus: done"`, 1), 400, nil},
		{"a line break in an item", strings.Replace(full, `"d"`, `"d\n- [x] e"`, 1), 400, nil},
		{"no JSON", `x`, 400, nil},
		{"whole", full, 200, nil},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			src := &fakeSource{}
			w := do(t, (&Server{Source: src}).Handler(), "POST", "/api/tickets", c.body)
			var got struct {
				Error   string
				Missing []string
			}
			_ = json.Unmarshal(w.Body.Bytes(), &got)
			if w.Code != c.code || !slices.Equal(got.Missing, c.missing) {
				t.Fatalf("%d %s; want %d and missing %v", w.Code, w.Body, c.code, c.missing)
			}
			for _, f := range c.missing {
				if !strings.Contains(got.Error, fieldNames[f]) {
					t.Errorf("%q does not name %s", got.Error, fieldNames[f])
				}
			}
			if (len(src.assigned) > 0) != (c.code == 200) {
				t.Errorf("written: %v", src.assigned)
			}
		})
	}
}

// Empty rows of the form are no items.
func TestEmptyItemsAreLeftOut(t *testing.T) {
	src := &fakeSource{}
	do(t, (&Server{Source: src}).Handler(), "POST", "/api/tickets", `{"title":" T ","goal":"g","context":"c","dod":[""," a ","","b"],"assignee":"ada"}`)
	if want := `ticket:{Title:T Goal:g Context:c DoD:[a b] Tags:[] Assignee:ada Board:}`; len(src.assigned) != 1 || src.assigned[0] != want {
		t.Fatalf("%v; want %s", src.assigned, want)
	}
}

func TestSetAssignee(t *testing.T) {
	src := &fakeSource{}
	h := (&Server{Source: src}).Handler()
	for body, code := range map[string]int{`{"assignee":"grace","was":"ada"}`: 200, `{"was":"ada"}`: 400, `{"assignee":"a\nb"}`: 400} {
		if w := do(t, h, "PATCH", "/api/tickets/A", body); w.Code != code {
			t.Errorf("%s: %d %s; want %d", body, w.Code, w.Body, code)
		}
	}
	if len(src.assigned) != 1 || src.assigned[0] != "ada>grace@A" {
		t.Errorf("written: %v", src.assigned)
	}
	src.err = errors.Join(ErrRemote)
	if w := do(t, h, "PATCH", "/api/tickets/A", `{"assignee":""}`); w.Code != 502 {
		t.Errorf("the remote refused: %d; want 502", w.Code)
	}
}

func TestTheFormSaysWhereItOnlyReads(t *testing.T) {
	const phone = "board.example.ts.net"
	for _, c := range []struct {
		name, host, forwarded string
		want                  bool
	}{{"here", "127.0.0.1:1", "", false}, {"the phone", phone, "", true}, {"a proxy that rewrites Host", "127.0.0.1:1", "100.64.0.7", true}} {
		r := httptest.NewRequest("GET", "/api/form", nil)
		r.Host = c.host
		if c.forwarded != "" {
			r.Header.Set("X-Forwarded-For", c.forwarded)
		}
		w := httptest.NewRecorder()
		(&Server{Source: &fakeSource{}, AllowHost: phone}).Handler().ServeHTTP(w, r)
		var f Form
		if err := json.Unmarshal(w.Body.Bytes(), &f); err != nil || f.ReadOnly != c.want || f.Tags == nil || f.People == nil {
			t.Errorf("%s: %s %v; want read_only %v and lists", c.name, w.Body, err, c.want)
		}
	}
}
