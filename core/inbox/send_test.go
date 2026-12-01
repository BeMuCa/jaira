package inbox

import (
	"encoding/json"
	"errors"
	"fmt"
	"testing"

	"github.com/BeMuCa/jaira/core/gitref"
)

// fakeInbox is a remote whose inbox somebody else writes to between this
// send's read and its push, as often as races says.
type fakeInbox struct {
	content []byte
	sha     int
	races   int
	other   Mail
	offline bool
	writes  int
	// localFail is a push that lands while the local update-ref after it fails,
	// as gitref.publish reports it: the commit comes back with the error.
	localFail bool
}

func (f *fakeInbox) Usable() error { return nil }
func (f *fakeInbox) Fetch() error {
	if f.offline {
		return gitref.ErrOffline
	}
	return nil
}
func (f *fakeInbox) ReadInbox(string, string) ([]byte, string, error) {
	if f.sha == 0 {
		return nil, "", gitref.ErrNoRef
	}
	return f.content, fmt.Sprint(f.sha), nil
}
func (f *fakeInbox) WriteInbox(_, _ string, content []byte, lease string) (string, error) {
	f.writes++
	if f.races > 0 {
		f.races--
		line, _ := json.Marshal(f.other)
		f.content = append(f.content, append(line, '\n')...)
		f.sha++
	}
	if lease != fmt.Sprint(f.sha) && !(lease == "" && f.sha == 0) {
		return "", gitref.ErrRaceLost
	}
	f.content, f.sha = content, f.sha+1
	if f.localFail {
		return fmt.Sprint(f.sha), errors.New("update-ref failed")
	}
	return fmt.Sprint(f.sha), nil
}

func TestSendAppendsTheMessage(t *testing.T) {
	r := &fakeInbox{}
	if err := Send(r, "grace", "ada", Mail{From: "ada", Text: "hi"}); err != nil {
		t.Fatal(err)
	}
	got := Parse(r.content)
	if len(got) != 1 || got[0].Text != "hi" || got[0].From != "ada" {
		t.Fatalf("parsed %+v, want the one message ada sent", got)
	}
}

// A message another person sent in the same moment is kept: the send that lost
// is made again on top of it, in order, never over it.
func TestSendMadeAgainOnTopOfAnotherSender(t *testing.T) {
	r := &fakeInbox{races: 1, other: Mail{From: "carol", Text: "first"}}
	if err := Send(r, "grace", "ada", Mail{From: "ada", Text: "second"}); err != nil {
		t.Fatal(err)
	}
	got := Parse(r.content)
	if len(got) != 2 || got[0].Text != "first" || got[1].Text != "second" {
		t.Fatalf("parsed %+v, want carol's message then ada's", got)
	}
}

// No reachable remote means nothing is written: the caller is told, and no
// message waits anywhere to be sent later.
func TestSendOfflineWritesNothing(t *testing.T) {
	r := &fakeInbox{offline: true}
	if err := Send(r, "grace", "ada", Mail{From: "ada", Text: "hi"}); !errors.Is(err, gitref.ErrOffline) {
		t.Fatalf("send offline: %v, want ErrOffline", err)
	}
	if r.writes != 0 {
		t.Errorf("%d writes while offline, want none", r.writes)
	}
}

func TestSendGivesUpWhenEveryRoundLoses(t *testing.T) {
	r := &fakeInbox{races: 100, other: Mail{From: "carol", Text: "x"}}
	if err := Send(r, "grace", "ada", Mail{From: "ada", Text: "hi"}); !errors.Is(err, ErrBusy) {
		t.Fatalf("send against a constant race: %v, want ErrBusy", err)
	}
}

// The push landed and only the local copy of the ref failed to move: the message
// is on the remote, so the send is a success. A failure here would have the
// caller send it again, and the message would arrive twice.
func TestSendCountsAPushThatLandedAsSent(t *testing.T) {
	r := &fakeInbox{localFail: true}
	if err := Send(r, "grace", "ada", Mail{From: "ada", Text: "hi"}); err != nil {
		t.Fatalf("send reported %v, but the message reached the remote", err)
	}
	if got := Parse(r.content); len(got) != 1 {
		t.Errorf("remote holds %d messages, want 1", len(got))
	}
}

func TestSendRefusesAnEmptyRecipientOrSender(t *testing.T) {
	r := &fakeInbox{}
	if err := Send(r, "", "ada", Mail{From: "ada", Text: "hi"}); err == nil {
		t.Fatal("send with no recipient succeeded")
	}
	if err := Send(r, "grace", "", Mail{From: "ada", Text: "hi"}); err == nil {
		t.Fatal("send with no sender succeeded")
	}
	if r.writes != 0 {
		t.Errorf("%d writes for no recipient or sender, want none", r.writes)
	}
}

// Each line is one message, keyed by a hash of its own text. A line that does
// not parse is kept as an unreadable message under the same key, so it is shown
// once and can be acked, and the lines around it still come through.
func TestParseReadsEachLineAndKeepsAGarbledOneAsUnreadable(t *testing.T) {
	got := Parse([]byte("{\"from\":\"a\",\"text\":\"x\"}\nnot json\n{\"from\":\"b\",\"text\":\"y\"}\n"))
	if len(got) != 3 {
		t.Fatalf("parse: %+v, want three items", got)
	}
	if got[0].Unreadable || got[2].Unreadable {
		t.Errorf("good lines marked unreadable: %+v", got)
	}
	if !got[1].Unreadable || got[1].Key == "" {
		t.Errorf("middle line %+v, want unreadable with a key", got[1])
	}
	if got[0].Key == got[1].Key || got[1].Key == got[2].Key || got[0].Key == "" {
		t.Errorf("keys %q %q %q: want distinct, non-empty", got[0].Key, got[1].Key, got[2].Key)
	}
}
