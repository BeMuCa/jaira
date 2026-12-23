package scripts_test

import (
	"encoding/csv"
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strconv"
	"strings"
	"testing"
)

// lane-eval/metrics.sh and the cockpit both write a cost_eq column, meant to
// be read side by side. Both take their factors from the cockpit's price table,
// and both are held to the one list of cases in the cockpit's tests: this test
// runs the script over it, tests/prices.test.ts there runs the cockpit's count.
func TestLaneEvalCostEq(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("lane-eval is a developer's tool; bash on a Windows runner may be WSL's")
	}
	for _, tool := range []string{"bash", "jq", "column"} {
		if _, err := exec.LookPath(tool); err != nil {
			t.Skipf("%s not found: %v", tool, err)
		}
	}

	raw, err := os.ReadFile("../core/mod/builtin/jaira-cockpit/tests/cost-cases.ts")
	if err != nil {
		t.Fatal(err)
	}
	_, list, ok := strings.Cut(string(raw), "export const CASES = ")
	if !ok {
		t.Fatal("cost-cases.ts has no 'export const CASES = '")
	}
	var cases []struct {
		Model  string
		Hour   *int
		CostEq int
	}
	if err := json.Unmarshal([]byte(list), &cases); err != nil {
		t.Fatal(err)
	}

	out := filepath.Join(t.TempDir(), "ev")
	transcripts := t.TempDir()
	if err := os.Mkdir(out, 0o755); err != nil {
		t.Fatal(err)
	}
	write := func(path string, lines ...any) {
		t.Helper()
		var b strings.Builder
		for _, l := range lines {
			j, err := json.Marshal(l)
			if err != nil {
				t.Fatal(err)
			}
			b.Write(j)
			b.WriteByte('\n')
		}
		if err := os.WriteFile(path, []byte(b.String()), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	type obj = map[string]any
	prompt := func(run int) obj {
		return obj{"type": "user", "timestamp": "2026-12-23T10:00:00.000Z", "message": obj{
			"content": fmt.Sprintf("[lane-eval id=ev arm=a ticket=T run=%d step=1 lane=l]", run)}}
	}
	answer := func(i int) obj {
		usage := obj{"input_tokens": 1000, "cache_creation_input_tokens": 2000, "cache_read_input_tokens": 10000, "output_tokens": 7}
		if h := cases[i].Hour; h != nil {
			usage["cache_creation"] = obj{"ephemeral_1h_input_tokens": *h, "ephemeral_5m_input_tokens": 2000 - *h}
		}
		return obj{"type": "assistant", "timestamp": "2026-12-23T10:01:00.000Z", "message": obj{
			"id": fmt.Sprintf("m%d", i), "model": cases[i].Model, "content": []any{}, "usage": usage}}
	}

	// A run per case, and one last run that had every model in turn.
	want := map[int]int{}
	all := []any{prompt(len(cases))}
	for i, c := range cases {
		write(filepath.Join(transcripts, fmt.Sprintf("agent-%d.jsonl", i)), prompt(i), answer(i), answer(i))
		want[i] = c.CostEq
		want[len(cases)] += c.CostEq
		all = append(all, answer(i))
	}
	write(filepath.Join(transcripts, "agent-all.jsonl"), all...)
	write(filepath.Join(out, "results.json"), obj{"runs": []any{}})

	if msg, err := exec.Command("bash", "lane-eval/metrics.sh", out, transcripts).CombinedOutput(); err != nil {
		t.Fatalf("metrics.sh: %v\n%s", err, msg)
	}
	f, err := os.Open(filepath.Join(out, "metrics.csv"))
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	rows, err := csv.NewReader(f).ReadAll()
	if err != nil {
		t.Fatal(err)
	}
	if len(rows) != len(want)+1 || rows[0][8] != "cost_eq" {
		t.Fatalf("%d rows for %d runs, column 9 is %q", len(rows)-1, len(want), rows[0][8])
	}
	for _, r := range rows[1:] {
		run, err := strconv.Atoi(r[2])
		if err != nil {
			t.Fatal(err)
		}
		if r[8] != strconv.Itoa(want[run]) {
			name := "every model in turn"
			if run < len(cases) {
				name = cases[run].Model
			}
			t.Errorf("run %d (%s): cost_eq %s, want %d", run, name, r[8], want[run])
		}
	}
}
