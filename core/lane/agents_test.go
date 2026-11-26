package lane

import (
	"strings"
	"testing"
)

// agents is read as a whole number from 1 to 9. Anything else is refused when
// the lane loads, naming the file and the key, rather than read as one agent.
func TestParseAgents(t *testing.T) {
	cases := []struct {
		line    string
		want    int
		wantErr bool
	}{
		{"", 1, false},
		{"agents: 1", 1, false},
		{"agents: 3", 3, false},
		{"agents: 9", 9, false},
		{`agents: "4"`, 4, false},
		{"agents: 0", 0, true},
		{"agents: -1", 0, true},
		{"agents: 10", 0, true},
		{"agents: three", 0, true},
		{"agents: 2.5", 0, true},
		{"agents:", 0, true},
		{`agents: ""`, 0, true},
		{"agents: [3]", 0, true},
		{"agents: 99999999999999999999", 0, true},
	}
	for _, c := range cases {
		t.Run(c.line, func(t *testing.T) {
			src := "---\nid: review\nname: Review\n" + c.line + "\n---\n"
			l, err := Parse([]byte(src), "review.md")
			if c.wantErr {
				if err == nil {
					t.Fatalf("accepted, Agents=%d", l.Agents)
				}
				if !strings.Contains(err.Error(), "agents") || !strings.Contains(err.Error(), "review.md") {
					t.Errorf("error does not name file and key: %v", err)
				}
				return
			}
			if err != nil {
				t.Fatal(err)
			}
			if l.Agents != c.want {
				t.Errorf("Agents = %d, want %d", l.Agents, c.want)
			}
		})
	}
}

// Several agents on one lane are refused where the lane writes the ticket's
// outcome or its plan: N agents in one worktree would collide.
func TestParseAgentsRefusedOnWritingLane(t *testing.T) {
	for _, produces := range []string{"[outcome-what, outcome-why, outcome-resolves]", "[plan]", "[review-summary, plan]"} {
		src := "---\nid: writer\nname: Writer\nagents: 2\noutput-produces: " + produces + "\n---\n"
		_, err := Parse([]byte(src), "writer.md")
		if err == nil {
			t.Errorf("output-produces %s: agents 2 accepted", produces)
			continue
		}
		if !strings.Contains(err.Error(), "agents") || !strings.Contains(err.Error(), "writer.md") {
			t.Errorf("output-produces %s: error does not name file and key: %v", produces, err)
		}
	}
	src := "---\nid: reader\nname: Reader\nagents: 5\noutput-produces: [review-summary, review-gaps]\n---\n"
	if _, err := Parse([]byte(src), "reader.md"); err != nil {
		t.Errorf("read-only lane with agents 5 refused: %v", err)
	}
}
