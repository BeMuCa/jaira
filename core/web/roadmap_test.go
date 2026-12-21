package web

import (
	"encoding/json"
	"fmt"
	"strings"
	"testing"
)

// fakeRoadmap records the call it was given and answers what it was told to.
type fakeRoadmap struct {
	calls []string
	err   error
	data  *RoadmapData
}

func (f *fakeRoadmap) Roadmap() (*RoadmapData, error) { return f.data, nil }
func (f *fakeRoadmap) Connectable(kind, id string) (*Connectable, error) {
	f.calls = append(f.calls, "connectable "+kind+" "+id)
	return &Connectable{After: []string{id}, Choices: []RoadmapChoice{{ID: "X", Label: "x"}}}, f.err
}
func (f *fakeRoadmap) CreateMilestone(in MilestoneInput) (string, error) {
	f.calls = append(f.calls, fmt.Sprintf("create %s %q %v", in.Name, in.Goal, in.After))
	return "NEW000", f.err
}
func (f *fakeRoadmap) EditMilestone(id string, in MilestoneInput) error {
	f.calls = append(f.calls, fmt.Sprintf("edit %s %s %q %v", id, in.Name, in.Goal, in.After))
	return f.err
}
func (f *fakeRoadmap) ConnectMilestone(id string, after []string) error {
	f.calls = append(f.calls, fmt.Sprintf("connect %s %v", id, after))
	return f.err
}
func (f *fakeRoadmap) NextColour(id string) error {
	f.calls = append(f.calls, "colour "+id)
	return f.err
}
func (f *fakeRoadmap) Unplace(id string) error {
	f.calls = append(f.calls, "unplace "+id)
	return f.err
}

func roadmapFixture(t *testing.T, rm Roadmap) (*fixture, string) {
	t.Helper()
	f := newFixture(t, "alpha")
	inner := f.hub.Open
	f.hub.Open = func(root string) (*Handle, error) {
		hd, err := inner(root)
		if hd != nil {
			hd.Roadmap = rm
		}
		return hd, err
	}
	f.hub.Reconcile()
	return f, "/api/repos/" + f.repos()[0].Key
}

func TestRoadmapRoutesCallTheRoadmap(t *testing.T) {
	rm := &fakeRoadmap{data: &RoadmapData{Milestones: []RoadmapMilestone{{ID: "A", Name: "a"}}}}
	f, base := roadmapFixture(t, rm)
	h := f.hub.Handler()

	var got struct {
		Milestones []RoadmapMilestone `json:"milestones"`
		ID         string             `json:"id"`
	}
	for _, c := range []struct {
		method, path, body, call string
	}{
		{"POST", "/milestones", `{"name":"n","goal":"g","after":["A"]}`, `create n "g" [A]`},
		{"PATCH", "/milestones/A", `{"name":"n","goal":"g","after":[]}`, `edit A n "g" []`},
		{"POST", "/milestones/A/connect", `{"after":["B"]}`, `connect A [B]`},
		{"POST", "/milestones/A/colour", ``, `colour A`},
		{"POST", "/milestones/A/unplace", ``, `unplace A`},
	} {
		rm.calls = nil
		w := do(t, h, c.method, base+c.path, c.body)
		if w.Code != 200 {
			t.Fatalf("%s %s: %d %s", c.method, c.path, w.Code, w.Body)
		}
		if len(rm.calls) != 1 || rm.calls[0] != c.call {
			t.Errorf("%s %s: calls %v, want %q", c.method, c.path, rm.calls, c.call)
		}
		got.Milestones, got.ID = nil, ""
		if err := json.Unmarshal(w.Body.Bytes(), &got); err != nil || len(got.Milestones) != 1 {
			t.Errorf("%s %s answers %s, want the fresh roadmap", c.method, c.path, w.Body)
		}
	}
	// A create answers the id it wrote.
	w := do(t, h, "POST", base+"/milestones", `{"name":"n"}`)
	json.Unmarshal(w.Body.Bytes(), &got)
	if got.ID != "NEW000" {
		t.Errorf("create answers id %q", got.ID)
	}

	rm.calls = nil
	var rd RoadmapData
	if w := do(t, h, "GET", base+"/roadmap", ""); w.Code != 200 || json.Unmarshal(w.Body.Bytes(), &rd) != nil || len(rd.Milestones) != 1 {
		t.Errorf("GET roadmap: %d %s", w.Code, w.Body)
	}
	var cn Connectable
	if w := do(t, h, "GET", base+"/roadmap/connectable?kind=below&id=A", ""); w.Code != 200 || json.Unmarshal(w.Body.Bytes(), &cn) != nil || len(cn.Choices) != 1 || rm.calls[0] != "connectable below A" {
		t.Errorf("GET connectable: %d %s %v", w.Code, w.Body, rm.calls)
	}
}

func TestRoadmapWritesRefuseWhatTheHubRefuses(t *testing.T) {
	rm := &fakeRoadmap{data: &RoadmapData{}}
	f, base := roadmapFixture(t, rm)
	h := f.hub.Handler()

	if w := do(t, h, "POST", base+"/milestones", `{"name":"n"}`, "Origin", "https://evil.example"); w.Code != 403 {
		t.Errorf("foreign Origin: %d", w.Code)
	}
	if w := do(t, h, "POST", base+"/milestones", `{"name":"n"}`, "Content-Type", "text/plain"); w.Code != 415 {
		t.Errorf("text/plain: %d", w.Code)
	}
	for _, body := range []string{``, `{"name":"n","colour":3}`, `{"name":"n"} {}`, `not json`} {
		if w := do(t, h, "POST", base+"/milestones", body); w.Code != 400 {
			t.Errorf("body %q: %d, want 400", body, w.Code)
		}
	}
	if len(rm.calls) != 0 {
		t.Errorf("a refused request reached the roadmap: %v", rm.calls)
	}
}

func TestRoadmapRefusalsKeepTheirStatus(t *testing.T) {
	rm := &fakeRoadmap{data: &RoadmapData{}}
	f, base := roadmapFixture(t, rm)
	h := f.hub.Handler()
	for _, c := range []struct {
		err  error
		code int
	}{
		{fmt.Errorf("x: %w", ErrInvalid), 400},
		{fmt.Errorf("x: %w", ErrNotFound), 404},
		{fmt.Errorf("x: %w", ErrConflict), 409},
		{fmt.Errorf("boom"), 500},
	} {
		rm.err = c.err
		w := do(t, h, "PATCH", base+"/milestones/A", `{"name":"n"}`)
		if w.Code != c.code || !strings.Contains(w.Body.String(), "x: ") && c.code != 500 {
			t.Errorf("%v: %d %s", c.err, w.Code, w.Body)
		}
		if w := do(t, h, "GET", base+"/roadmap/connectable?kind=far", ""); w.Code != c.code {
			t.Errorf("connectable %v: %d", c.err, w.Code)
		}
	}
}

func TestRoadmapAnswers404WhenTheRepositoryHasNone(t *testing.T) {
	f, base := roadmapFixture(t, nil)
	h := f.hub.Handler()
	for _, c := range [][2]string{
		{"GET", "/roadmap"}, {"GET", "/roadmap/connectable?kind=far"}, {"POST", "/milestones"},
		{"PATCH", "/milestones/A"}, {"POST", "/milestones/A/connect"}, {"POST", "/milestones/A/colour"}, {"POST", "/milestones/A/unplace"},
	} {
		if w := do(t, h, c[0], base+c[1], `{}`); w.Code != 404 {
			t.Errorf("%s %s: %d, want 404", c[0], c[1], w.Code)
		}
	}
}
