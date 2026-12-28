package config

import (
	"errors"
	"fmt"
	"net"
	"net/url"
	"slices"
	"strings"
	"time"

	"toolshed/internal/journal"
	"toolshed/internal/model"
)

// Bounds that keep a typing mistake from doing harm.
const (
	minTokenLength = 8
	maxPageSize    = 200
	maxLoanDays    = 366
)

func (c *Config) check() error {
	loc, err := time.LoadLocation(c.Timezone)
	if err != nil || c.Timezone == "" || c.Timezone == "Local" {
		return fmt.Errorf("timezone: unknown zone %q", c.Timezone)
	}
	c.loc = loc
	if strings.TrimSpace(c.Name) == "" {
		return errors.New("name: must not be empty")
	}
	if _, _, err := net.SplitHostPort(c.Listen); err != nil {
		return fmt.Errorf("listen: %w", err)
	}
	if len(c.OpenDays) == 0 {
		return errors.New("open_days: at least one day must be open")
	}
	if c.PageSize < 1 || c.PageSize > maxPageSize {
		return fmt.Errorf("page_size: must be between 1 and %d", maxPageSize)
	}
	if c.HookTimeout <= 0 || time.Duration(c.HookTimeout) > time.Minute {
		return errors.New("hook_timeout: must be more than 0s and at most 1m")
	}
	if c.ReminderHour < 0 || c.ReminderHour > 23 {
		return errors.New("reminder_hour: must be between 0 and 23")
	}
	if err := checkTiers("loan_days", c.LoanDays, 1, maxLoanDays); err != nil {
		return err
	}
	if err := checkTiers("max_loans", c.MaxLoans, 0, 1000); err != nil {
		return err
	}
	if err := checkTokens(c.Tokens); err != nil {
		return err
	}
	return checkHooks(c.Hooks)
}

func checkTiers(setting string, values map[model.Tier]int, low, high int) error {
	for tier := range values {
		if !tier.Valid() {
			return fmt.Errorf("%s: unknown tier %q", setting, tier)
		}
	}
	for _, tier := range model.Tiers {
		if n, ok := values[tier]; !ok || n < low || n > high {
			return fmt.Errorf("%s: %s must be between %d and %d", setting, tier, low, high)
		}
	}
	return nil
}

func checkTokens(tokens []Token) error {
	names, secrets := map[string]bool{}, map[string]bool{}
	for i, t := range tokens {
		switch {
		case t.Name == "":
			return fmt.Errorf("tokens[%d]: name is missing", i)
		case t.Name == journal.CommandLine || t.Name == journal.System:
			// The log could not tell them apart.
			return fmt.Errorf("tokens[%d]: name %q is reserved for the program", i, t.Name)
		case names[t.Name]:
			return fmt.Errorf("tokens[%d]: name %q is used twice", i, t.Name)
		case len(t.Token) < minTokenLength:
			return fmt.Errorf("tokens[%d]: token must have at least %d characters", i, minTokenLength)
		case secrets[t.Token]:
			return fmt.Errorf("tokens[%d]: token is used twice", i)
		case roleRank[t.Role] == 0:
			return fmt.Errorf("tokens[%d]: role must be read, desk or admin", i)
		}
		names[t.Name], secrets[t.Token] = true, true
	}
	return nil
}

func checkHooks(hooks []Hook) error {
	names := map[string]bool{}
	for i, h := range hooks {
		u, err := url.Parse(h.URL)
		switch {
		case h.Name == "":
			return fmt.Errorf("hooks[%d]: name is missing", i)
		case names[h.Name]:
			return fmt.Errorf("hooks[%d]: name %q is used twice", i, h.Name)
		case err != nil || (u.Scheme != "http" && u.Scheme != "https") || u.Host == "":
			return fmt.Errorf("hooks[%d]: url must be an http or https address", i)
		case len(h.Events) == 0:
			return fmt.Errorf("hooks[%d]: events is empty", i)
		}
		for _, pattern := range h.Events {
			if !knownPattern(pattern) {
				return fmt.Errorf("hooks[%d]: unknown event %q", i, pattern)
			}
		}
		names[h.Name] = true
	}
	return nil
}

func knownPattern(pattern string) bool {
	return pattern == "*" || slices.ContainsFunc(journal.Types, func(eventType string) bool {
		group, _, _ := strings.Cut(eventType, ".")
		return pattern == eventType || pattern == group+".*"
	})
}
