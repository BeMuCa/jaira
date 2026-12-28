package config

import (
	"errors"
	"os"
	"strings"
	"testing"

	"toolshed/internal/model"
)

func TestDefaultsFillWhatIsMissing(t *testing.T) {
	cfg, err := Parse([]byte(`{"loan_days": {"plus": 21}}`))
	if err != nil {
		t.Fatal(err)
	}
	if cfg.LoanDays[model.TierPlus] != 21 || cfg.LoanDays[model.TierBasic] != 7 {
		t.Errorf("loan_days = %v", cfg.LoanDays)
	}
	if cfg.Location().String() != "Europe/Berlin" || cfg.PageSize != 25 {
		t.Errorf("zone %s, page size %d", cfg.Location(), cfg.PageSize)
	}
}

func TestMistakesAreNamed(t *testing.T) {
	for text, want := range map[string]string{
		`{"pagesize": 3}`:                    "pagesize",
		`{} {}`:                              "after the settings",
		`{"timezone": "Mars/Olympus"}`:       "timezone",
		`{"name": " "}`:                      "name",
		`{"listen": "8080"}`:                 "listen",
		`{"open_days": []}`:                  "open_days",
		`{"open_days": ["monday"]}`:          "monday",
		`{"closed_dates": ["24.12.2026"]}`:   "24.12.2026",
		`{"page_size": 0}`:                   "page_size",
		`{"reminder_hour": 24}`:              "reminder_hour",
		`{"hook_timeout": "0s"}`:             "hook_timeout",
		`{"hook_timeout": 5}`:                "duration",
		`{"loan_days": {"gold": 3}}`:         "gold",
		`{"loan_days": {"basic": 0}}`:        "basic",
		`{"max_loans": null}`:                "max_loans",
		`{"tokens": [{"token":"12345678"}]}`: "tokens[0]",
		`{"tokens": [{"name":"a","token":"short","role":"read"}]}`:                                                    "8 characters",
		`{"tokens": [{"name":"cli","token":"12345678","role":"read"}]}`:                                               "reserved",
		`{"tokens": [{"name":"a","token":"12345678","role":"king"}]}`:                                                 "role",
		`{"tokens": [{"name":"a","token":"12345678","role":"read"},{"name":"b","token":"12345678","role":"admin"}]}`:  "tokens[1]",
		`{"hooks": [{"name":"h","url":"ftp://x","events":["*"]}]}`:                                                    "url",
		`{"hooks": [{"name":"h","url":"http://x","events":[]}]}`:                                                      "events",
		`{"hooks": [{"name":"h","url":"http://x","events":["loan.lost"]}]}`:                                           "loan.lost",
		`{"hooks": [{"name":"h","url":"http://x","events":["*"]},{"name":"h","url":"http://y","events":["item.*"]}]}`: "hooks[1]",
	} {
		if _, err := Parse([]byte(text)); err == nil || !strings.Contains(err.Error(), want) {
			t.Errorf("%s\n  got %v, want something about %q", text, err, want)
		}
	}
}

func TestNextOpenDay(t *testing.T) {
	cfg, err := Parse([]byte(`{"open_days": ["tue", "thu"], "closed_dates": ["2026-12-24", "2026-12-29"]}`))
	if err != nil {
		t.Fatal(err)
	}
	for in, want := range map[string]string{
		"2026-12-22": "2026-12-22",
		"2026-12-23": "2026-12-31",
		"2026-12-25": "2026-12-31",
	} {
		d, _ := model.ParseDate(in)
		if got := cfg.NextOpenDay(d).String(); got != want {
			t.Errorf("NextOpenDay(%s) = %s, want %s", in, got, want)
		}
	}
}

func TestTokensAndRoles(t *testing.T) {
	cfg, err := Parse([]byte(`{"tokens": [{"name":"a","token":"desk-token","role":"desk"}]}`))
	if err != nil {
		t.Fatal(err)
	}
	if tok, ok := cfg.FindToken("desk-token"); !ok || tok.Name != "a" {
		t.Errorf("FindToken = %+v, %t", tok, ok)
	}
	if _, ok := cfg.FindToken(""); ok {
		t.Error("an empty token was accepted")
	}
	if !RoleAdmin.Includes(RoleDesk) || !RoleDesk.Includes(RoleDesk) || RoleRead.Includes(RoleDesk) {
		t.Error("the order of the roles is wrong")
	}
}

func TestWriteAndLoad(t *testing.T) {
	dir := t.TempDir()
	if _, err := Load(dir); err == nil || !strings.Contains(err.Error(), "init") {
		t.Errorf("without a file: %v", err)
	}
	cfg := Default()
	cfg.Name = "Shed"
	if err := Write(dir, cfg); err != nil {
		t.Fatal(err)
	}
	if err := Write(dir, cfg); !errors.Is(err, os.ErrExist) {
		t.Errorf("second Write: %v", err)
	}
	if got, err := Load(dir); err != nil || got.Name != "Shed" || got.HookTimeout != cfg.HookTimeout {
		t.Errorf("Load: %+v, %v", got, err)
	}
}

func TestExampleIsValid(t *testing.T) {
	raw, err := os.ReadFile("../../examples/config.json")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := Parse(raw); err != nil {
		t.Error(err)
	}
}
