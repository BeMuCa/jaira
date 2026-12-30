package tui

import (
	"fmt"
	"slices"
	"strconv"
	"strings"

	"github.com/BeMuCa/jaira/core/settings"
)

// Actions settingsScreen.key can report: which entry was opened, or that the
// screen itself is finished.
const (
	settingsActionNone         = ""
	settingsActionBack         = "back"
	settingsActionLanes        = "lanes"
	settingsActionDefaultBoard = "default-board"
	// settingsActionLogbookDays opens the number in place rather than a
	// screen; settingsActionSaved reports that the screen wrote settings.json
	// and the board has to reload to show what it now says.
	settingsActionLogbookDays = "logbook-days"
	settingsActionSaved       = "saved"
	// settingsActionDispatch flips the dispatch setting in place: there are
	// two values, so enter is the whole editor.
	settingsActionDispatch = "dispatch"
	// settingsActionChatModel steps the chat model through its choices in
	// place, the same way.
	settingsActionChatModel = "chat-model"
	// settingsActionLanguage steps the notes language through its choices
	// in place, the same way.
	settingsActionLanguage = "language"
	// settingsActionTests switches which tests the board's lanes run, in
	// place, the same way.
	settingsActionTests = "tests"
	// settingsActionNewTickets opens the lanes new tickets may be created in,
	// inside this screen.
	settingsActionNewTickets = "new-tickets"
	// settingsActionModel steps one agent's model and effort through
	// settings.ModelChoices in place; the entry's key says which agent.
	settingsActionModel = "model"
	// settingsActionEditor and settingsActionIDE open a value for typing in
	// place: enter saves it, esc leaves it as it was, and an empty value saves
	// the default.
	settingsActionEditor = "editor"
	settingsActionIDE    = "ide"
	// settingsActionFold switches fold-empty-lanes in place, like dispatch.
	settingsActionFold = "fold-empty-lanes"
	// settingsActionSeenDays and settingsActionNoteDays are numbers of days
	// opened in place, like settingsActionLogbookDays.
	settingsActionSeenDays = "notifications-seen-days"
	settingsActionNoteDays = "notifications-days"
	// settingsActionRecurring opens the page of what jaira repeats, inside this
	// screen; settingsActionInterval is the value typed there.
	settingsActionRecurring = "recurring"
	settingsActionInterval  = "interval"
)

// isDays says that the action opens a number of days for typing.
func isDays(action string) bool {
	return action == settingsActionLogbookDays || action == settingsActionSeenDays || action == settingsActionNoteDays
}

// settingsEntry is one row in the menu: a name, what pressing enter on it
// opens, and a one-line description of what it is for. key is the agent a
// settingsActionModel row is for, as settings.ModelFor takes it.
type settingsEntry struct {
	name   string
	desc   string
	action string
	key    string
}

var settingsEntries = []settingsEntry{
	{
		name:   "Lanes",
		desc:   "take a lane from the catalogue into this project, publish or adopt one",
		action: settingsActionLanes,
	},
	{
		name:   "Default board",
		desc:   "which lanes and options a new project starts with",
		action: settingsActionDefaultBoard,
	},
	{
		name:   "Logbook on the board",
		desc:   "days of the logbook the terminal lane shows below its tickets, and 'jaira logbook' lists; 0 hides them",
		action: settingsActionLogbookDays,
	},
	{
		name:   "Agents per ticket",
		desc:   "worker (the default): one agent carries the ticket, only a fresh-context lane such as review gets a new one (jaira-worker); lanes: one new agent per lane (jaira-dispatcher). enter switches",
		action: settingsActionDispatch,
	},
	{
		name:   "Chat model",
		desc:   "the model the cockpit's explain and discuss chats start on, for everybody on this board (.jaira/chat-model); without it this machine's chat-model in settings.json, else the account default. enter steps the board's through sonnet, haiku, opus and none; any other model by hand",
		action: settingsActionChatModel,
	},
	{
		name:   "Orchestrator model",
		desc:   "model and effort the teamlead session should run on. enter steps the project's (.jaira/models, commit it), m this machine's (settings.json), both through opus, sonnet and haiku, each plain and high, and none; the project's goes first, and with neither the account default applies. Any other by hand",
		action: settingsActionModel,
		key:    "orchestrator",
	},
	{
		name:   "Worker model",
		desc:   "for the session that carries a ticket through its lanes, and the dispatcher; enter and m as above",
		action: settingsActionModel,
		key:    "worker",
	},
	{
		name:   "Strong lanes model",
		desc:   "for lanes of tier strong (brainstorm, pre-process, critique, optimize, review); a worker on another model hands them to a new agent, and without an entry only the review; enter and m as above",
		action: settingsActionModel,
		key:    "strong",
	},
	{
		name:   "Cheap lanes model",
		desc:   "for lanes of tier cheap (in-progress, testing); without an entry the worker's applies; enter and m as above",
		action: settingsActionModel,
		key:    "cheap",
	},
	{
		name:   "Notes language",
		desc:   "the language the cockpit shows a review's notes in, rewritten short by a cheap model, for you only (language in settings.json on this machine); none shows them as the ticket has them. enter steps through Deutsch, English, Русский and none; any other by hand",
		action: settingsActionLanguage,
	},
	{
		name:   "Tests in the lanes",
		desc:   "all: the whole suite in the first round of testing; affected: only the tests of what a ticket changes, the quick checks .jaira/tests-always names, and the whole suite once before the last ticket is accepted; ci: like affected, but the whole suite runs only in the CI of the pull request. For everybody on this board (.jaira/tests). enter switches",
		action: settingsActionTests,
	},
	{
		name:   "New tickets",
		desc:   "which lanes of this board new tickets may be created in, and what they need there (new-tickets beside the lane files)",
		action: settingsActionNewTickets,
	},
	{
		name:   "Editor",
		desc:   "the editor jaira opens every file in: E on a ticket, lane and board files, with its arguments ('nvim', 'code --wait'); jaira waits until it exits. enter types it, enter saves, an empty value means VISUAL, EDITOR, then git's core.editor",
		action: settingsActionEditor,
	},
	{
		name:   "IDE (o in the diff)",
		desc:   "the program o opens a file from the diff in, at its line. enter lists the IDEs jaira finds on this machine, and picking one saves it; 'custom command…' types a template with {file} and {line}, e.g. 'code -g {file}:{line}', and an empty one means the default. jaira does not wait for it",
		action: settingsActionIDE,
	},
	{
		name:   "Fold empty lanes",
		desc:   "off (the default): every lane without tickets is a thin strip of its own; on: neighbouring ones share one strip, with their number (x3) on top and their names or initials below. For you only (fold-empty-lanes in settings.json on this machine). enter switches",
		action: settingsActionFold,
	},
	{
		name:   "Seen notifications",
		desc:   "days until a notification you looked at goes away by itself; 0 keeps it. What still waits for you (a question, an acceptance, a ticket without its pull request) stays until it is settled, and no ticket or message is deleted. For you only (notifications-seen-days in settings.json on this machine)",
		action: settingsActionSeenDays,
	},
	{
		name:   "All notifications",
		desc:   "days until a notification goes away by itself after it arrived, looked at or not; 0 keeps it. The same ones stay (notifications-days in settings.json on this machine)",
		action: settingsActionNoteDays,
	},
	{
		name:   "What jaira repeats by itself",
		desc:   "every task jaira runs again and again, in commands, the board, the page and the cockpit: what it does, how often, when it ran last and what else starts it. enter opens the list, where the intervals can be changed (for you only, settings.json on this machine)",
		action: settingsActionRecurring,
	},
}

// settingsScreen is the menu behind S: one door into both the lane screen and
// the default board, rather than each having its own binding. Following
// browse.go's shape: its own state, a key method, a render method, no
// bubbletea imports of its own.
type settingsScreen struct {
	idx int

	// days is each number of days as settings.json has it now, by its action, and
	// daysBad what is wrong with the one written there. open is the action of
	// the row whose value is open for typing, "" when none; buf is what has been
	// typed into it so far and err what was wrong with the last attempt to save
	// it.
	days    map[string]int
	daysBad map[string]string
	open    string
	buf     string
	err     string

	// dispatch is the dispatch setting as settings.json has it now, and
	// dispatchErr what went wrong saving the last switch.
	dispatch    string
	dispatchErr string

	// root is the board the screen was opened on. chatBoard is the model its
	// .jaira/chat-model names, "" for none; chatModel is the model its chats
	// actually start on, chatModelSource where that came from, and
	// chatModelErr what went wrong saving the last step.
	root            string
	chatBoard       string
	chatModel       string
	chatModelSource string
	chatModelErr    string

	// language is the notes language as settings.json has it now, "" for
	// none, and languageErr what went wrong saving the last step.
	language    string
	languageErr string

	// tests is which tests the board's lanes run, testsSource where that
	// came from, and testsErr what went wrong saving the last switch.
	tests       string
	testsSource string
	testsErr    string
	// testsLimit is the time behind ci in the file, kept so that stepping
	// round to ci again writes it back.
	testsLimit string

	// board is the board shown, whose lanes New tickets is about; newTickets
	// is that screen while it is open, newTicketsErr why it did not open.
	board         string
	newTickets    *newTicketsScreen
	newTicketsErr string
	// recurring is the page of what jaira repeats while it is open, recurringErr why
	// it did not open.
	recurring    *recurringScreen
	recurringErr string
	// models is settings.json as it stands, machineModels what it names and
	// boardModels what the project's .jaira/models names, for the four model
	// rows; modelsBad is what is wrong with either. modelErr is what went
	// wrong saving the last step, and modelErrKey the agent whose row it
	// belongs under.
	models        settings.Settings
	machineModels settings.Models
	boardModels   settings.Models
	modelsBad     []string
	modelErr      string
	modelErrKey   string

	// editor and ide are the two settings as settings.json has them now, "" for
	// the default; editorNow is the editor that applies when editor is "", and
	// where it comes from; ideNow is the template o uses.
	editor, ide string
	editorNow   string
	ideNow      string

	// picking is true while the IDE list is open under its row. pick is the
	// programs it lists, pickIdx the highlighted row; the row after them is
	// 'custom command…'. pickErr is what went wrong saving the last pick.
	picking bool
	pick    []knownIDE
	pickIdx int
	pickErr string

	// fold is fold-empty-lanes as settings.json has it now, and foldErr what
	// went wrong saving the last switch.
	fold    bool
	foldErr string
}

func newSettingsScreen(root, board string) *settingsScreen {
	cur := settings.Load()
	s := &settingsScreen{dispatch: cur.DispatchMode(), root: root, board: board, language: string(cur.Language), fold: cur.FoldEmptyLanes}
	s.readDays(cur)
	s.readChatModel(cur)
	s.readModels(cur)
	s.readText(cur)
	s.tests, s.testsSource, _ = settings.TestsFor(root)
	return s
}

// switchTests moves the board's tests file on to the next of all, affected and
// ci and saves at once. It reads the file again first, as stepChatModel does,
// and steps from what the file says, not from what applies: ci in a repository
// without one applies as affected, and would step to ci again. A value that is
// none of them counts as all.
func (s *settingsScreen) switchTests() string {
	if s.root == "" {
		return settingsActionNone
	}
	cur, limit := settings.BoardTests(s.root)
	if cur == settings.TestsCI {
		s.testsLimit = limit
	}
	next, limit := stepAfter(settings.TestsChoices, cur), ""
	if next == settings.TestsCI && s.testsLimit != settings.TestsLimitDefault {
		limit = s.testsLimit
	}
	if err := settings.SetBoardTests(s.root, next, limit); err != nil {
		s.testsErr = err.Error()
		return settingsActionNone
	}
	s.tests, s.testsSource, _ = settings.TestsFor(s.root)
	s.testsErr = ""
	return settingsActionNone
}

// readText takes the editor and IDE as settings.json has them, and the editor
// that applies when none is set.
func (s *settingsScreen) readText(cur settings.Settings) {
	s.editor, s.ide = cur.Editor, cur.IDE
	s.ideNow = cur.IDETemplate()
	argv, source := editorChoice(cur)
	s.editorNow = strings.Join(argv, " ") + " (" + source + ")"
}

// openText opens the editor or IDE row for typing, with the value settings.json
// has for it now.
func (s *settingsScreen) openText(action string) {
	s.open, s.buf, s.err = action, s.editor, ""
	if action == settingsActionIDE {
		s.buf = s.ide
	}
}

// openIDEPicker opens the list of IDE programs on PATH under the IDE row, with
// the row on the template in use now, or on 'custom command…' when no program
// in the list has it.
func (s *settingsScreen) openIDEPicker() {
	s.picking, s.pick, s.pickErr = true, installedIDEs(), ""
	s.pickIdx = s.pickCurrent()
}

// pickCurrent is the row of the open IDE list whose template is the one in use,
// or the 'custom command…' row after the programs when none of them has it.
func (s *settingsScreen) pickCurrent() int {
	for i, k := range s.pick {
		if k.template == s.ideNow {
			return i
		}
	}
	return len(s.pick)
}

// pickKey drives the open IDE list: arrows move, enter saves the highlighted
// program or opens the typing field for 'custom command…', esc closes the list
// and changes nothing.
func (s *settingsScreen) pickKey(k string) string {
	switch k {
	case "esc":
		s.picking = false
	case "j", "down":
		if s.pickIdx < len(s.pick) {
			s.pickIdx++
		}
	case "k", "up":
		if s.pickIdx > 0 {
			s.pickIdx--
		}
	case "enter":
		if s.pickIdx == len(s.pick) {
			s.picking = false
			s.openText(settingsActionIDE)
			return settingsActionNone
		}
		return s.savePick()
	}
	return settingsActionNone
}

// savePick writes the highlighted program's template as the IDE through
// settings.Update, like saveText. The list stays open when the write fails.
func (s *settingsScreen) savePick() string {
	value := s.pick[s.pickIdx].template
	now, err := settings.Update(func(cur *settings.Settings) { cur.IDE = value })
	if err != nil {
		s.pickErr = err.Error()
		return settingsActionNone
	}
	s.readText(now)
	s.picking, s.pickErr = false, ""
	return settingsActionNone
}

// renderPick is the IDE list under its row: each program with its template, the
// template in use marked, then 'custom command…'.
func (s *settingsScreen) renderPick(w int) string {
	current := s.pickCurrent()
	var sb strings.Builder
	for i := 0; i <= len(s.pick); i++ {
		name, tmpl := "custom command…", ""
		if i < len(s.pick) {
			name, tmpl = s.pick[i].name, s.pick[i].template
		}
		lead, mark := "    ", "  "
		if i == s.pickIdx {
			lead, name = lead+stySelected.Render("▌ "), stySelected.Render(name)
		} else {
			lead += "  "
		}
		if i == current {
			mark = "✓ "
		}
		line := lead + mark + name
		if tmpl != "" {
			line += "  " + styMeta.Render(tmpl)
		}
		sb.WriteString(truncate(line, w) + "\n")
	}
	if s.pickErr != "" {
		sb.WriteString(styErr.Render("      "+s.pickErr) + "\n")
	}
	return sb.String()
}

// openKey drives the value while a row is open for typing: digits or text
// arrive through addText, backspace takes one back, esc leaves the value as it
// was and enter saves it.
func (s *settingsScreen) openKey(k string) string {
	switch k {
	case "esc":
		s.open, s.buf, s.err = "", "", ""
	case "backspace":
		if r := []rune(s.buf); len(r) > 0 {
			s.buf = string(r[:len(r)-1])
		}
	case "enter":
		if isDays(s.open) {
			return s.saveDays()
		}
		if s.open == settingsActionInterval {
			return s.saveInterval()
		}
		return s.saveText()
	}
	return settingsActionNone
}

// addText types text into the open value, a key's character or a paste. The
// number of days takes digits only, four at most, and says so; the rest takes one
// line. It does nothing when no value is open.
func (s *settingsScreen) addText(text string) {
	switch {
	case s.open == "":
	case isDays(s.open):
		s.err = ""
		for _, c := range text {
			if c >= '0' && c <= '9' && len(s.buf) < 4 {
				s.buf += string(c)
			} else {
				s.err = daysWanted
			}
		}
	default:
		s.buf += foldToOneLine(text)
	}
}

// saveText writes the open editor or IDE value through settings.Update, like
// every write of this screen. The value stays open when the write fails, so
// nothing typed is lost.
func (s *settingsScreen) saveText() string {
	action, value := s.open, strings.TrimSpace(s.buf)
	now, err := settings.Update(func(cur *settings.Settings) {
		if action == settingsActionIDE {
			cur.IDE = value
		} else {
			cur.Editor = value
		}
	})
	if err != nil {
		s.err = err.Error()
		return settingsActionNone
	}
	// None, not returned: nothing on the board shows these, and the diff pane and
	// the ticket editor read them when they open.
	s.readText(now)
	s.open, s.buf, s.err = "", "", ""
	return settingsActionNone
}

// daysWanted is what a number of days must be.
const daysWanted = "a number of days, 0 or more, four digits at most"

// readDays takes the numbers of days that apply. The row names one that
// settings.json has below 0.
func (s *settingsScreen) readDays(cur settings.Settings) {
	seen, arrived := cur.NotificationDays()
	s.days = map[string]int{settingsActionLogbookDays: cur.LogbookWindow(), settingsActionSeenDays: seen, settingsActionNoteDays: arrived}
	s.daysBad = map[string]string{}
	for action, set := range map[string]*int{settingsActionLogbookDays: cur.LogbookDays, settingsActionSeenDays: cur.NotificationsSeenDays, settingsActionNoteDays: cur.NotificationsDays} {
		if set != nil && *set < 0 {
			does := "nothing goes away"
			if action == settingsActionLogbookDays {
				does = "the default counts"
			}
			s.daysBad[action] = fmt.Sprintf("settings.json says %d, which is no number of days: %s", *set, does)
		}
	}
}

// saveDays writes the open number of days through settings.Update, so
// nothing else in settings.json — a remote, a hook — is written back from a
// copy older than the edit, or wiped where the file does not parse.
func (s *settingsScreen) saveDays() string {
	n, err := strconv.Atoi(s.buf)
	if err != nil || n < 0 {
		s.err = daysWanted
		return settingsActionNone
	}
	now, err := settings.Update(func(cur *settings.Settings) {
		switch s.open {
		case settingsActionLogbookDays:
			cur.LogbookDays = &n
		case settingsActionSeenDays:
			cur.NotificationsSeenDays = &n
		case settingsActionNoteDays:
			cur.NotificationsDays = &n
		}
	})
	if err != nil {
		s.err = err.Error()
		return settingsActionNone
	}
	s.readDays(now)
	s.open, s.buf, s.err = "", "", ""
	return settingsActionSaved
}

// readChatModel takes the board's chat model and the one that applies from
// the files as they are now.
func (s *settingsScreen) readChatModel(cur settings.Settings) {
	if s.root != "" {
		s.chatBoard = settings.BoardChatModel(s.root)
	}
	s.chatModel, s.chatModelSource = cur.ChatModelFor(s.root)
}

// chatModelValue is the chat model row's value: the board's model and where
// it comes from, or "none" and what applies instead — the step enter is on
// is always the word the row starts with.
func (s *settingsScreen) chatModelValue() string {
	switch {
	case s.chatBoard != "":
		return s.chatBoard + " — " + s.chatModelSource
	case s.chatModel != "":
		return "none — " + s.chatModel + " " + s.chatModelSource
	default:
		return "none — account default"
	}
}

// stepChatModel moves the board's chat model on to the next of its choices
// and saves at once — the board's, because it is the one that wins; the
// machine's fallback is written by hand. A model written by hand that is none
// of the choices (claude-sonnet-5-5) steps to none, the first, which lets the
// machine's apply again. A value that is no model name at all already counts
// as none, so it steps on to sonnet like none does.
func (s *settingsScreen) stepChatModel() string {
	if s.root == "" {
		return settingsActionNone
	}
	// Read again rather than trusting chatBoard, for the same reason saveDays
	// reads settings.json again: the file may have changed since S opened.
	next := stepAfter(settings.ChatModelChoices, settings.BoardChatModel(s.root))
	if err := settings.SetBoardChatModel(s.root, next); err != nil {
		s.chatModelErr = err.Error()
		return settingsActionNone
	}
	// None, not saved: like dispatch, nothing on the board shows it.
	s.readChatModel(settings.Load())
	s.chatModelErr = ""
	return settingsActionNone
}

// stepAfter is the choice after cur, wrapping round; a cur that is none of
// them steps to the first.
func stepAfter(choices []string, cur string) string {
	for i, c := range choices {
		if c == cur {
			return choices[(i+1)%len(choices)]
		}
	}
	return choices[0]
}

// stepLanguage moves the notes language on to the next of its choices and
// saves at once, through settings.Update like every write of this screen. A
// language written by hand that is none of the choices steps to none, the
// first, as the chat model does.
func (s *settingsScreen) stepLanguage() string {
	now, err := settings.Update(func(cur *settings.Settings) {
		cur.Language = settings.Language(stepAfter(settings.LanguageChoices, string(cur.Language)))
	})
	if err != nil {
		s.languageErr = err.Error()
		return settingsActionNone
	}
	// None, not saved: nothing on the board shows it, only the cockpit.
	s.language, s.languageErr = string(now.Language), ""
	return settingsActionNone
}

// switchDispatch flips lanes and worker and saves at once, through
// settings.Update like every write of this screen.
func (s *settingsScreen) switchDispatch() string {
	now, err := settings.Update(func(cur *settings.Settings) {
		next := settings.DispatchWorker
		if cur.DispatchMode() == settings.DispatchWorker {
			next = settings.DispatchLanes
		}
		cur.Dispatch = next
	})
	if err != nil {
		s.dispatchErr = err.Error()
		return settingsActionNone
	}
	next := now.Dispatch
	// None, not saved: nothing on the board shows this setting, so there is
	// nothing to reload — the row above already says what the file now holds.
	s.dispatch, s.dispatchErr = next, ""
	return settingsActionNone
}

// switchFold flips fold-empty-lanes and saves at once, through settings.Update
// like every write of this screen.
func (s *settingsScreen) switchFold() string {
	now, err := settings.Update(func(cur *settings.Settings) { cur.FoldEmptyLanes = !cur.FoldEmptyLanes })
	if err != nil {
		s.foldErr = err.Error()
		return settingsActionNone
	}
	s.fold, s.foldErr = now.FoldEmptyLanes, ""
	return settingsActionSaved
}

// nextModelChoice is the entry an agent's model steps on to: the first choice
// from none, else the one after now, and none after the last choice or from a
// value written by hand that is none of them.
func nextModelChoice(now settings.AgentModel) settings.AgentModel {
	i := slices.Index(settings.ModelChoices, now)
	switch {
	case now.Model == "":
		return settings.ModelChoices[0]
	case i < 0 || i+1 == len(settings.ModelChoices):
		return settings.AgentModel{}
	}
	return settings.ModelChoices[i+1]
}

// stepModel moves one agent's model on to the next of its choices and saves at
// once: the project's .jaira/models, or with machine this machine's
// settings.json. Both are read again first, as every write of this screen does.
// The last step removes the entry, so what is behind it applies again.
func (s *settingsScreen) stepModel(key string, machine bool) string {
	var err error
	switch {
	case machine:
		_, err = settings.Update(func(cur *settings.Settings) {
			now, _ := cur.MachineModels()
			cur.SetMachineModel(key, nextModelChoice(now[key]))
		})
	case s.root == "":
		return settingsActionNone
	default:
		board, _ := settings.BoardModels(s.root)
		err = settings.SetBoardModel(s.root, key, nextModelChoice(board[key]))
	}
	s.modelErr, s.modelErrKey = "", ""
	if err != nil {
		s.modelErr, s.modelErrKey = err.Error(), key
	}
	s.readModels(settings.Load())
	return settingsActionNone
}

// readModels takes the models of the project and of this machine from the files
// as they are now.
func (s *settingsScreen) readModels(cur settings.Settings) {
	s.models, s.modelsBad = cur, nil
	note := func(where string, bad []string) {
		for _, b := range bad {
			s.modelsBad = append(s.modelsBad, where+" "+b)
		}
	}
	var bad []string
	if s.root != "" {
		s.boardModels, bad = settings.BoardModels(s.root)
		note(".jaira/models", bad)
	}
	s.machineModels, bad = cur.MachineModels()
	note("settings.json", bad)
	if why := settings.LoadProblem(); why != "" {
		note("settings.json", []string{why})
	}
}

// key drives the screen. It reports settingsActionBack when esc/q finish the
// screen, the action of the highlighted entry when enter opens it, or
// settingsActionNone when the key only moved the cursor.
func (s *settingsScreen) key(k string) string {
	if s.open != "" {
		return s.openKey(k)
	}
	if s.picking {
		return s.pickKey(k)
	}
	if s.newTickets != nil {
		if s.newTickets.key(k) {
			s.newTickets = nil
			// Saved: 'n' on the board has to follow the new rule.
			return settingsActionSaved
		}
		return settingsActionNone
	}
	if s.recurring != nil {
		return s.recurringKey(k)
	}
	switch k {
	case "esc", "q":
		return settingsActionBack
	case "j", "down":
		if s.idx < len(settingsEntries)-1 {
			s.idx++
		}
	case "k", "up":
		if s.idx > 0 {
			s.idx--
		}
	case "m":
		if e := settingsEntries[s.idx]; e.action == settingsActionModel {
			return s.stepModel(e.key, true)
		}
	case "enter":
		a := settingsEntries[s.idx].action
		if a == settingsActionDispatch {
			return s.switchDispatch()
		}
		if a == settingsActionChatModel {
			return s.stepChatModel()
		}
		if a == settingsActionLanguage {
			return s.stepLanguage()
		}
		if a == settingsActionFold {
			return s.switchFold()
		}
		if a == settingsActionTests {
			return s.switchTests()
		}
		if a == settingsActionNewTickets {
			s.newTicketsErr = ""
			if n, err := openNewTickets(s.root, s.board); err != nil {
				s.newTicketsErr = err.Error()
			} else {
				s.newTickets = n
			}
			return settingsActionNone
		}
		if a == settingsActionRecurring {
			s.recurringErr = ""
			if r, err := openRecurring(s.root); err != nil {
				s.recurringErr = err.Error()
			} else {
				s.recurring = r
			}
			return settingsActionNone
		}
		if a == settingsActionModel {
			return s.stepModel(settingsEntries[s.idx].key, false)
		}
		if a == settingsActionIDE {
			s.openIDEPicker()
			return settingsActionNone
		}
		if a == settingsActionEditor {
			s.openText(a)
			return settingsActionNone
		}
		if !isDays(a) {
			return a
		}
		s.open, s.buf, s.err = a, strconv.Itoa(s.days[a]), ""
	}
	return settingsActionNone
}

func (s *settingsScreen) render(width, height int) string {
	w := max(20, width)
	if s.newTickets != nil {
		return s.newTickets.render(w, height)
	}
	if s.recurring != nil {
		return s.renderRecurring(w, height)
	}
	hints := []string{"enter open", "esc back"}
	if settingsEntries[s.idx].action == settingsActionModel {
		hints = []string{"enter step the project's", "m step this machine's", "esc back"}
	}
	switch {
	case s.picking:
		hints = []string{"↑↓ choose", "enter pick", "esc cancel"}
	case s.open == "":
	case isDays(s.open):
		hints = []string{"0-9 days", "enter save", "esc cancel"}
	default:
		hints = []string{"type", "enter save", "esc cancel"}
	}
	foot := wrapHints(hints, max(1, w))

	entries := make([]string, 0, len(settingsEntries))
	for i, e := range settingsEntries {
		var sb strings.Builder
		lead := "  "
		name := e.name
		if i == s.idx {
			lead = stySelected.Render("▌ ")
			name = stySelected.Render(name)
		}
		if isDays(e.action) {
			name += "  " + s.daysValue(e.action)
		}
		if e.action == settingsActionDispatch {
			name += "  " + styMeta.Render(s.dispatch)
		}
		if e.action == settingsActionChatModel {
			name += "  " + styMeta.Render(s.chatModelValue())
		}
		if e.action == settingsActionLanguage {
			lang := s.language
			if lang == "" {
				lang = "none — notes as the ticket has them"
			}
			name += "  " + styMeta.Render(lang)
		}
		if e.action == settingsActionFold {
			fold := "off"
			if s.fold {
				fold = "on"
			}
			name += "  " + styMeta.Render(fold)
		}
		if e.action == settingsActionTests {
			name += "  " + styMeta.Render(s.tests+" — "+s.testsSource)
		}
		if e.action == settingsActionModel {
			name += "  " + styMeta.Render(s.modelValue(e.key))
		}
		if e.action == settingsActionEditor || e.action == settingsActionIDE {
			name += "  " + s.textValue(e.action)
		}
		sb.WriteString(truncate(lead+name, w) + "\n")
		if e.action == settingsActionModel {
			sb.WriteString(truncate("      "+s.modelPlaces(e.key), w) + "\n")
		}
		sb.WriteString(styMeta.Render("      "+wrap(e.desc, max(10, w-6), 6)) + "\n")
		if e.action == settingsActionIDE && s.picking {
			sb.WriteString(s.renderPick(w))
		}
		if e.action == s.open && s.err != "" {
			sb.WriteString(styErr.Render("      "+s.err) + "\n")
		} else if bad := s.daysBad[e.action]; bad != "" {
			sb.WriteString(styErr.Render(truncate("      "+bad, w)) + "\n")
		}
		if e.action == settingsActionDispatch && s.dispatchErr != "" {
			sb.WriteString(styErr.Render("      "+s.dispatchErr) + "\n")
		}
		if e.action == settingsActionChatModel && s.chatModelErr != "" {
			sb.WriteString(styErr.Render("      "+s.chatModelErr) + "\n")
		}
		if e.action == settingsActionLanguage && s.languageErr != "" {
			sb.WriteString(styErr.Render("      "+s.languageErr) + "\n")
		}
		if e.action == settingsActionFold && s.foldErr != "" {
			sb.WriteString(styErr.Render("      "+s.foldErr) + "\n")
		}
		if e.action == settingsActionTests && s.testsErr != "" {
			sb.WriteString(styErr.Render("      "+s.testsErr) + "\n")
		}
		if e.action == settingsActionNewTickets && s.newTicketsErr != "" {
			sb.WriteString(styErr.Render("      "+s.newTicketsErr) + "\n")
		}
		if e.action == settingsActionRecurring && s.recurringErr != "" {
			sb.WriteString(styErr.Render("      "+s.recurringErr) + "\n")
		}
		if e.key == settings.ModelOrchestrator {
			for _, bad := range s.modelsBad {
				sb.WriteString(styErr.Render(truncate("      "+bad, w)) + "\n")
			}
		}
		if e.action == settingsActionModel && s.modelErr != "" && e.key == s.modelErrKey {
			sb.WriteString(styErr.Render("      "+s.modelErr) + "\n")
		}
		entries = append(entries, strings.TrimSuffix(sb.String(), "\n"))
	}

	var sb strings.Builder
	sb.WriteString(styLaneTitle.Render("Settings") + "\n")
	sb.WriteString(styBar.Render(strings.Repeat("─", w)) + "\n")
	sb.WriteString(strings.Join(keepInView(entries, s.idx, height-3-len(foot)), "\n") + "\n")
	for _, l := range foot {
		sb.WriteString("\n" + styMeta.Render(l))
	}
	return sb.String()
}

// modelValue is one model row's value: the model and effort that apply, and
// where they come from.
func (s *settingsScreen) modelValue(key string) string {
	m, src := s.models.ModelFor(s.root, key)
	return m.String() + " — " + src
}

// modelPlaces is the line below it: what each of the two places says itself.
func (s *settingsScreen) modelPlaces(key string) string {
	say := func(m settings.Models) string {
		if e, ok := m[key]; ok {
			return e.String()
		}
		return "none"
	}
	return "project: " + say(s.boardModels) + " · this machine: " + say(s.machineModels)
}

// daysValue is the value of a row with a number of days: what is being typed while
// it is open, otherwise what settings.json says, in words.
func (s *settingsScreen) daysValue(action string) string {
	switch n := s.days[action]; {
	case s.open == action:
		return stySelected.Render("[" + s.buf + "_]")
	case n == 0 && action == settingsActionLogbookDays:
		return styMeta.Render("off")
	case n == 0:
		return styMeta.Render("never")
	case n == 1:
		return styMeta.Render("1 day")
	default:
		return styMeta.Render(fmt.Sprintf("%d days", n))
	}
}

// textValue is the editor or IDE row's value: the value being typed while it is
// open, otherwise what settings.json says, and for an empty one the default in
// words.
func (s *settingsScreen) textValue(action string) string {
	if s.open == action {
		return stySelected.Render("[" + s.buf + "_]")
	}
	set, def := s.editor, "default — "+s.editorNow
	if action == settingsActionIDE {
		set, def = s.ide, "default — "+settings.DefaultIDE
	}
	if set == "" {
		return styMeta.Render(def)
	}
	return styMeta.Render(set)
}
