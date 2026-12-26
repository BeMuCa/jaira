package tui

import (
	"testing"

	tea "charm.land/bubbletea/v2"
)

// A board that only answers a US layout is a board a Russian-speaking user
// cannot steer at all, so every command key has to survive the trip through
// ЙЦУКЕН.
func TestCmdKeyMapsCyrillicToItsPhysicalKey(t *testing.T) {
	for _, tc := range []struct {
		typed rune
		want  string
	}{
		{'о', "j"}, {'л', "k"}, {'р', "h"}, {'д', "l"},
		{'й', "q"}, {'у', "e"}, {'г', "u"}, {'ф', "a"},
		{'ч', "x"}, {'м', "v"}, {'т', "n"}, {'.', "/"},
	} {
		got := cmdKey(tea.KeyPressMsg{Code: tc.typed, Text: string(tc.typed)})
		if got != tc.want {
			t.Errorf("cmdKey(%q) = %q, want %q", tc.typed, got, tc.want)
		}
	}
}

// The board binds "G", "E" and "X" separately from their lower case, so the
// case that was typed has to survive the mapping.
func TestCmdKeyKeepsCase(t *testing.T) {
	got := cmdKey(tea.KeyPressMsg{Code: 'П', Text: "П"})
	if got != "G" {
		t.Errorf("cmdKey(П) = %q, want %q", got, "G")
	}
}

// Shift prints a different character than the key reports, so following the
// physical key there sends the board somewhere else entirely: "?" asks for the
// help and would have opened the filter, "!" would have switched the board to
// number one.
func TestCmdKeyLeavesShiftedPunctuationAlone(t *testing.T) {
	for _, k := range []tea.KeyPressMsg{
		{Code: '?', Text: "?"}, // a plain pty reports no shift at all
		{Code: '?', Text: "?", BaseCode: '7', Mod: tea.ModShift}, // "?" is shift+7 on ЙЦУКЕН
		{Code: '!', Text: "!", BaseCode: '1', Mod: tea.ModShift},
		// AZERTY prints a full stop with shift, and the table would have turned
		// the key underneath it into "/" — the filter, on the way to typing a
		// full stop.
		{Code: '.', Text: ".", Mod: tea.ModShift},
	} {
		if got, want := cmdKey(k), k.String(); got != want {
			t.Errorf("cmdKey(%q) = %q, want it unchanged", want, got)
		}
	}
}

// A US layout must come out exactly as it went in — named keys included, which
// are spelled out rather than carried as a character.
func TestCmdKeyLeavesLatinAndNamedKeysAlone(t *testing.T) {
	for _, k := range []tea.KeyPressMsg{
		{Code: 'j', Text: "j"},
		{Code: 'G', Text: "G"},
		{Code: '/', Text: "/"},
		{Code: tea.KeyEnter},
		{Code: tea.KeyEscape},
		{Code: tea.KeyUp},
		{Code: 'd', Mod: tea.ModCtrl},
	} {
		if got, want := cmdKey(k), k.String(); got != want {
			t.Errorf("cmdKey(%q) = %q, want it unchanged", want, got)
		}
	}
}

// A terminal that speaks the Kitty keyboard protocol reports the physical key
// itself, and that answer outranks the table: it is right for layouts this
// package has never heard of.
func TestCmdKeyPrefersTheTerminalsOwnBaseCode(t *testing.T) {
	// Greek: no table here, and none needed when the terminal reports it.
	got := cmdKey(tea.KeyPressMsg{Code: 'ξ', Text: "ξ", BaseCode: 'j'})
	if got != "j" {
		t.Errorf("cmdKey(ξ with BaseCode j) = %q, want %q", got, "j")
	}
}

// The fault this fixes end to end: with a Cyrillic layout selected, the board
// used to answer nothing at all, because every key arrived as a letter no case
// matched.
func TestBoardAnswersACyrillicLayout(t *testing.T) {
	m := newTestModel(t, 150, 32)
	// Put the cursor somewhere it can move down from.
	m.laneIdx, m.cardIdx = 0, 0
	for len(m.cols[m.laneIdx].tickets) < 2 {
		m.laneIdx++
		if m.laneIdx >= len(m.cols) {
			t.Skip("no lane in the fixture holds two tickets")
		}
	}

	press(m, "о") // the physical "j"
	if m.cardIdx != 1 {
		t.Errorf("о did not move the cursor down: cardIdx = %d, want 1", m.cardIdx)
	}
	press(m, "л") // the physical "k"
	if m.cardIdx != 0 {
		t.Errorf("л did not move the cursor back up: cardIdx = %d, want 0", m.cardIdx)
	}
	press(m, ".") // the physical "/"
	if m.mode != modeFilter {
		t.Errorf("the full stop key did not open the filter: mode = %v", m.mode)
	}
}

// The other half of the same fault: the mapping must not follow the user into a
// text field, or the board becomes unable to write down anything in Russian.
func TestTypingStaysCyrillicInTheFilter(t *testing.T) {
	m := newTestModel(t, 150, 32)
	press(m, ".") // opens the filter
	if m.mode != modeFilter {
		t.Fatalf("filter did not open: mode = %v", m.mode)
	}
	for _, r := range "отчёт" {
		press(m, string(r))
	}
	if m.input != "отчёт" {
		t.Errorf("filter holds %q, want %q", m.input, "отчёт")
	}
}

// A terminal that reports a BaseCode reports one for enter and space as well.
// Reading it there would hand the switches a bare rune instead of the name they
// match on, and the fault would only show up on the terminals the BaseCode
// branch exists for.
func TestCmdKeyIgnoresBaseCodeOnNamedKeys(t *testing.T) {
	for _, k := range []tea.KeyPressMsg{
		{Code: tea.KeyEnter, BaseCode: '\r'},
		{Code: tea.KeySpace, Text: " ", BaseCode: ' '},
		{Code: tea.KeyUp, BaseCode: tea.KeyUp},
		{Code: tea.KeyTab, BaseCode: '\t'},
	} {
		if got, want := cmdKey(k), k.String(); got != want {
			t.Errorf("cmdKey(%q) = %q, want it unchanged", want, got)
		}
	}
}

// AltGr prints a character like an ordinary key and arrives carrying ctrl and
// alt. Reading the key under it would turn typing ą into a command.
func TestCmdKeyIgnoresAltGr(t *testing.T) {
	for _, k := range []tea.KeyPressMsg{
		{Code: 'о', Text: "о", Mod: tea.ModCtrl | tea.ModAlt},
		{Code: 'ą', Text: "ą", BaseCode: 'a', Mod: tea.ModCtrl | tea.ModAlt},
	} {
		if got, want := cmdKey(k), k.String(); got != want {
			t.Errorf("cmdKey(%q) = %q, want it unchanged", want, got)
		}
	}
}

// Kitty terminals report num lock with every keypress, and the library itself
// treats it as something that does not touch the text. Refusing it here would
// have switched the mapping off for everybody typing with num lock on — which
// is most people, on most desktop keyboards.
func TestCmdKeyIgnoresTheLockStates(t *testing.T) {
	for _, tc := range []struct {
		k    tea.KeyPressMsg
		want string
	}{
		{tea.KeyPressMsg{Code: 'о', Text: "о", Mod: tea.ModNumLock}, "j"},
		{tea.KeyPressMsg{Code: 'о', Text: "о", Mod: tea.ModNumLock | tea.ModScrollLock}, "j"},
		{tea.KeyPressMsg{Code: 'ф', Text: "Ф", Mod: tea.ModNumLock | tea.ModCapsLock | tea.ModShift}, "A"},
	} {
		if got := cmdKey(tc.k); got != tc.want {
			t.Errorf("cmdKey(%q with %v) = %q, want %q", tc.k.Text, tc.k.Mod, got, tc.want)
		}
	}
}

// A Latin layout types the letter the key is labelled with, and that letter is
// the command. A Kitty terminal still reports the PC-101 key underneath, which
// on QWERTZ is y for the key labelled Z and z for the key labelled Y — reading
// that turned z into y and y into z, so z toggled nothing and y confirmed
// nothing. Non-Latin layouts keep following the reported key.
func TestCmdKeyReadsALatinLetterAsTyped(t *testing.T) {
	for _, tc := range []struct {
		name string
		k    tea.KeyPressMsg
		want string
	}{
		{"QWERTZ z", tea.KeyPressMsg{Code: 'z', Text: "z", BaseCode: 'y'}, "z"},
		{"QWERTZ y", tea.KeyPressMsg{Code: 'y', Text: "y", BaseCode: 'z'}, "y"},
		{"QWERTZ shift+Z", tea.KeyPressMsg{Code: 'z', Text: "Z", BaseCode: 'y', Mod: tea.ModShift}, "Z"},
		{"AZERTY a", tea.KeyPressMsg{Code: 'a', Text: "a", BaseCode: 'q'}, "a"},
		{"AZERTY q", tea.KeyPressMsg{Code: 'q', Text: "q", BaseCode: 'a'}, "q"},
		{"Dvorak j", tea.KeyPressMsg{Code: 'j', Text: "j", BaseCode: 'c'}, "j"},
		{"US j", tea.KeyPressMsg{Code: 'j', Text: "j", BaseCode: 'j'}, "j"},
		{"QWERTZ ö", tea.KeyPressMsg{Code: 'ö', Text: "ö", BaseCode: ';'}, "ö"},
		{"AZERTY é", tea.KeyPressMsg{Code: 'é', Text: "é", BaseCode: '2'}, "é"},
		{"Cyrillic о", tea.KeyPressMsg{Code: 'о', Text: "о", BaseCode: 'j'}, "j"},
	} {
		if got := cmdKey(tc.k); got != tc.want {
			t.Errorf("%s: cmdKey(%q with BaseCode %q) = %q, want %q", tc.name, tc.k.Text, tc.k.BaseCode, got, tc.want)
		}
	}
}

// The reported fault end to end: on a board with empty lanes, the key labelled
// Z on a German keyboard, as a Kitty terminal reports it, widens the lanes that
// start thin (NDE933), and a second press draws them thin again.
func TestQwertzZWidensEmptyLanesAndThinsThemAgain(t *testing.T) {
	m := newTestModel(t, 240, 40)
	empty := -1
	for i, c := range m.cols {
		if len(c.tickets) == 0 && i != m.laneIdx {
			empty = i
			break
		}
	}
	if empty < 0 {
		t.Fatal("the fixture has no empty lane")
	}
	if !m.boardFit(240).thin[empty] {
		t.Fatalf("lane %q does not start thin", m.cols[empty].lane.ID)
	}
	qwertzZ := tea.KeyPressMsg{Code: 'z', Text: "z", BaseCode: 'y'}
	m.key(qwertzZ)
	if m.boardFit(240).thin[empty] {
		t.Fatalf("lane %q is still thin after the QWERTZ z", m.cols[empty].lane.ID)
	}
	m.key(qwertzZ)
	if !m.boardFit(240).thin[empty] {
		t.Errorf("lane %q is not thin again after the second QWERTZ z", m.cols[empty].lane.ID)
	}
}
