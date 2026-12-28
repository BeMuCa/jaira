package importer_test

import (
	"errors"
	"os"
	"strings"
	"testing"

	"toolshed/internal/desk"
	"toolshed/internal/importer"
	"toolshed/internal/model"
	"toolshed/internal/testlib"
)

func TestItems(t *testing.T) {
	lib := testlib.New(t, "2026-03-02T09:00:00Z")
	file := "\uFEFFDeposit,name,tags,copies,daily_fee\n" +
		"20.00,Saw,wood;Hand Tool,2,\"1,25\"\n" +
		"\n" +
		",\"Drill, cordless\",,,\n"
	n, err := importer.Items(lib.Desk, strings.NewReader(file))
	if err != nil || n != 2 {
		t.Fatalf("imported %d, %v", n, err)
	}
	saw, _ := lib.Store.Item("I-0001")
	if saw.Name != "Saw" || saw.Copies != 2 || saw.DailyFeeCents != 125 || saw.DepositCents != 2000 ||
		strings.Join(saw.Tags, ",") != "wood,hand-tool" {
		t.Errorf("first item: %+v", saw)
	}
	if drill, _ := lib.Store.Item("I-0002"); drill.Name != "Drill, cordless" || drill.Copies != 1 {
		t.Errorf("second item: %+v", drill)
	}
}

func TestMembers(t *testing.T) {
	lib := testlib.New(t, "2026-03-02T09:00:00Z")
	file := "name,email,tier,joined_on\nAda,ada@example.org,plus,2024-05-01\nBela,,,\n"
	n, err := importer.Members(lib.Desk, lib.Cfg.Location(), strings.NewReader(file))
	if err != nil || n != 2 {
		t.Fatalf("imported %d, %v", n, err)
	}
	ada, _ := lib.Store.Member("M-0001", lib.Desk.Today())
	if got := model.DateOf(ada.JoinedAt, lib.Cfg.Location()).String(); got != "2024-05-01" || ada.Tier != model.TierPlus {
		t.Errorf("Ada joined on %s: %+v", got, ada)
	}
	bela, _ := lib.Store.Member("M-0002", lib.Desk.Today())
	if !bela.JoinedAt.Equal(lib.Clock.Now()) || bela.Tier != model.TierBasic {
		t.Errorf("Bela: %+v", bela)
	}
}

func TestMistakesNameTheLine(t *testing.T) {
	for file, want := range map[string]string{
		"":                               "header",
		"name,colour\n":                  "unknown column \"colour\"",
		"name,name\n":                    "twice",
		"copies\n1\n":                    "\"name\" is missing",
		"name\n\"\"\n":                   "line 2: name",
		"name,copies\nSaw,two\n":         "line 2: copies",
		"name,copies\nSaw,0\n":           "line 2: copies",
		"name,daily_fee\nSaw,-1\n":       "line 2: daily_fee",
		"name,deposit\n\"a\n\",1\n":      "",
		"name,notes\nSaw,\"a\nb\"\n,x\n": "line 4: name",
		"name,copies\nSaw\n":             "line 2: wrong number of fields",
	} {
		lib := testlib.New(t, "2026-03-02T09:00:00Z")
		_, err := importer.Items(lib.Desk, strings.NewReader(file))
		if want == "" {
			if err != nil {
				t.Errorf("%q: %v", file, err)
			}
			continue
		}
		if err == nil || !strings.Contains(err.Error(), want) {
			t.Errorf("%q\n  got %v, want something about %q", file, err, want)
		}
	}
}

func TestRefusalOfTheDeskKeepsItsCode(t *testing.T) {
	lib := testlib.New(t, "2026-03-02T09:00:00Z")
	file := "name,email\nAda,ada@example.org\nEve,ada@example.org\n"
	_, err := importer.Members(lib.Desk, lib.Cfg.Location(), strings.NewReader(file))
	var line *importer.LineError
	var answer *desk.Error
	if !errors.As(err, &line) || line.Line != 3 || !errors.As(err, &answer) || answer.Code != desk.CodeEmailTaken {
		t.Errorf("got %v", err)
	}
}

func TestExampleFiles(t *testing.T) {
	lib := testlib.New(t, "2026-03-02T09:00:00Z")
	items, err := os.Open("../../examples/items.csv")
	if err != nil {
		t.Fatal(err)
	}
	defer items.Close()
	if n, err := importer.Items(lib.Desk, items); err != nil || n < 20 {
		t.Errorf("items.csv: %d, %v", n, err)
	}
	members, err := os.Open("../../examples/members.csv")
	if err != nil {
		t.Fatal(err)
	}
	defer members.Close()
	if n, err := importer.Members(lib.Desk, lib.Cfg.Location(), members); err != nil || n < 8 {
		t.Errorf("members.csv: %d, %v", n, err)
	}
}
