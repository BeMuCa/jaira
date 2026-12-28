package cli

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"

	"github.com/BeMuCa/jaira/core/board"
	coreidentity "github.com/BeMuCa/jaira/core/identity"
	"github.com/BeMuCa/jaira/core/lane"
	"github.com/BeMuCa/jaira/core/settings"
	"github.com/BeMuCa/jaira/core/ticket"
	"github.com/BeMuCa/jaira/core/web"
)

// The settings page and the lane editor. Every write is a call into
// core/settings or core/lane, the one the terminal's settings and lane screens
// and the 'jaira lanes' commands make; what is here is resolving an id the page
// sent against what core/lane lists (the page never sends a path), the checks a
// request body needs, and the status each refusal is answered with. Each call
// holds w.mu, as every write of the page does.

// maxLaneFile bounds a lane file: a prompt is prose, and a megabyte is far more.
const maxLaneFile = 1 << 20

// dispatchChoices are the values settings.Dispatch takes.
var dispatchChoices = []string{settings.DispatchLanes, settings.DispatchWorker}

func (w *webSource) Settings() (*web.SettingsData, error) {
	defer w.begin()()
	return w.settingsNow()
}

// settingsNow reads every setting as it is on disk now. Called with w.mu held.
func (w *webSource) settingsNow() (*web.SettingsData, error) {
	cur := settings.Load()
	model, src := cur.ChatModelFor(w.root)
	d := &web.SettingsData{
		LogbookDays: cur.LogbookWindow(), Dispatch: cur.DispatchMode(),
		DispatchChoices:  dispatchChoices,
		ChatModel:        settings.BoardChatModel(w.root),
		ChatModelChoices: settings.ChatModelChoices, ChatModelEffective: model, ChatModelSource: src,
		Language: string(cur.Language), LanguageChoices: settings.LanguageChoices,
	}
	// The default board is resolved against the offer (built-ins and the
	// catalogue), as Materialise does when a new board is set up - not against
	// this board's lanes, which would leave a built-in's default unticked.
	set, err := lane.Load("")
	if err != nil {
		return nil, err
	}
	_, data, err := defaultBoardNow(set)
	if err != nil {
		return nil, err
	}
	d.DefaultBoard = data
	return d, nil
}

// defaultBoardNow reads the default board file and what the page shows of it
// against the lanes of set. The version covers only what is on and the
// warnings, so a new lane that is off refuses no save.
func defaultBoardNow(set *lane.Set) (*lane.DefaultBoard, web.DefaultBoardData, error) {
	db, err := lane.LoadDefaultBoard()
	if err != nil {
		return nil, web.DefaultBoardData{}, err
	}
	on, opts := db.Selected(set)
	d := web.DefaultBoardData{Lanes: []web.DefaultLane{}, Options: []web.DefaultOption{}, Warnings: lane.Validate(db, set)}
	lanes, options := []string{}, []string{}
	for _, l := range set.Lanes {
		d.Lanes = append(d.Lanes, web.DefaultLane{ID: l.ID, Name: l.Name, On: on[l.ID]})
		if on[l.ID] {
			lanes = append(lanes, l.ID)
		}
	}
	for _, o := range set.Options() {
		d.Options = append(d.Options, web.DefaultOption{Name: o, On: opts[o]})
		if opts[o] {
			options = append(options, o)
		}
	}
	j, err := json.Marshal([]any{lanes, options, d.Warnings})
	if err != nil {
		return nil, web.DefaultBoardData{}, err
	}
	d.Version = sha(j)
	return db, d, nil
}

func (w *webSource) PatchSettings(p web.SettingsPatch) (*web.SettingsData, error) {
	defer w.begin()()
	// Everything is checked before anything is written, so a refused request
	// changes nothing.
	if p.LogbookDays == nil && p.Dispatch == nil && p.ChatModel == nil && p.Language == nil && p.DefaultBoard == nil {
		return nil, invalid("nothing to change")
	}
	if d := p.LogbookDays; d != nil && (*d < 0 || *d > 9999) {
		return nil, invalid("logbook_days is a number of days from 0 to 9999, not %d", *d)
	}
	if d := p.Dispatch; d != nil && !slices.Contains(dispatchChoices, *d) {
		return nil, invalid("dispatch is %s or %s, not %q", settings.DispatchLanes, settings.DispatchWorker, *d)
	}
	if m := p.ChatModel; m != nil && *m != "" && !settings.ValidModel(*m) {
		return nil, invalid("chat_model is a model name (sonnet, haiku, opus, a model id) or empty, not %q", *m)
	}
	if l := p.Language; l != nil && !slices.Contains(settings.LanguageChoices, *l) {
		return nil, invalid("language is one of %q, not %q", settings.LanguageChoices, *l)
	}
	var board *lane.DefaultBoard
	if b := p.DefaultBoard; b != nil {
		// Check and write are one step, also for two repositories of one
		// server and for two servers: w.mu is per repository.
		if err := os.MkdirAll(filepath.Dir(lane.DefaultBoardPath()), 0o755); err != nil {
			return nil, err
		}
		unlock, err := ticket.LockFile(lane.DefaultBoardPath() + ".lock")
		if err != nil {
			return nil, err
		}
		defer unlock()
		set, err := lane.Load("")
		if err != nil {
			return nil, err
		}
		if board, err = defaultBoardFrom(set, *b); err != nil {
			return nil, err
		}
	}

	if p.LogbookDays != nil || p.Dispatch != nil || p.Language != nil {
		if _, err := settings.Update(func(cur *settings.Settings) {
			if p.LogbookDays != nil {
				cur.LogbookDays = p.LogbookDays
			}
			if p.Dispatch != nil {
				cur.Dispatch = *p.Dispatch
			}
			if p.Language != nil {
				cur.Language = settings.Language(*p.Language)
			}
		}); err != nil {
			return nil, err
		}
	}
	if p.ChatModel != nil {
		if err := settings.SetBoardChatModel(w.root, *p.ChatModel); err != nil {
			return nil, err
		}
	}
	if board != nil {
		if err := lane.SaveDefaultBoard(board); err != nil {
			return nil, err
		}
	}
	return w.settingsNow()
}

// defaultBoardFrom is the default board the request selects: the lanes and
// options of set that are named, in set's order, the prose of the file kept.
// A name set does not have is refused, and so is a version that is not the
// current one.
func defaultBoardFrom(set *lane.Set, p web.DefaultBoardPatch) (*lane.DefaultBoard, error) {
	db, data, err := defaultBoardNow(set)
	if err != nil {
		return nil, err
	}
	want := func(names []string, known func(string) bool, what string) (map[string]bool, error) {
		m := map[string]bool{}
		for _, n := range names {
			if !known(n) {
				return nil, invalid("default_board names %s %q, which is not on offer", what, n)
			}
			m[n] = true
		}
		return m, nil
	}
	lanes, err := want(p.Lanes, func(id string) bool { _, ok := set.Get(id); return ok }, "lane")
	if err != nil {
		return nil, err
	}
	opts, err := want(p.Options, func(o string) bool { return slices.Contains(set.Options(), o) }, "option")
	if err != nil {
		return nil, err
	}
	if p.Version != data.Version {
		return nil, fmt.Errorf("the default board changed since this page read it; check the boxes and save again: %w", web.ErrConflict)
	}
	db.Lanes, db.Options = nil, nil
	for _, l := range set.Lanes {
		if lanes[l.ID] {
			db.Lanes = append(db.Lanes, l.ID)
		}
	}
	for _, o := range set.Options() {
		if opts[o] {
			db.Options = append(db.Options, o)
		}
	}
	return db, nil
}

// laneSource names where a lane came from in the terminal's words.
func (w *webSource) laneSource(l *lane.Lane) string {
	switch {
	case l.Builtin:
		return "built-in"
	case strings.HasPrefix(l.Source, lane.ProjectLanesDir(w.root)):
		return "project"
	}
	return "catalogue"
}

// editor reads the lane editor as it is on disk now, with the message and
// the lane a write leaves on the answer. Called with w.mu held.
func (w *webSource) editor(set *lane.Set, msg string, msgErr bool, id string) (*web.LaneEditorData, error) {
	if set == nil {
		var err error
		if set, err = lane.Load(w.root); err != nil {
			return nil, err
		}
	}
	d := &web.LaneEditorData{
		Lanes: []web.LaneRow{}, Available: []web.LaneRow{}, Shared: []web.SharedRow{}, Warnings: set.Warnings,
		Template: lane.Template, Placeholder: lane.PlaceholderID(), Message: msg, MessageError: msgErr, ID: id,
	}
	if d.Warnings == nil {
		d.Warnings = []string{}
	}
	drift := map[string]bool{}
	if ds, err := lane.Drift(w.root, set); err == nil {
		for _, e := range ds {
			drift[e.ID] = true
		}
	}
	row := func(l *lane.Lane) web.LaneRow {
		return web.LaneRow{ID: l.ID, Name: l.Name, Description: l.Description, Source: w.laneSource(l), Tier: l.ModelTier, Drifted: drift[l.ID], Kind: webLane(l).Kind, Agentic: l.Agentic}
	}
	for _, l := range set.Lanes {
		d.Lanes = append(d.Lanes, row(l))
	}
	if av, err := lane.Installable(set); err == nil {
		for _, l := range av {
			d.Available = append(d.Available, row(l))
		}
	}
	shared, warn, err := lane.Shared(w.root)
	if err != nil {
		return nil, err
	}
	d.Warnings = append(d.Warnings, warn...)
	for _, sl := range shared {
		_, statErr := os.Stat(filepath.Join(lane.UserLanesDir(), sl.Lane.ID+".md"))
		d.Shared = append(d.Shared, web.SharedRow{
			Folder: sl.Folder, ID: sl.Lane.ID, Name: sl.Lane.Name, Creator: sl.Lane.Creator, Prompt: sl.Lane.Prompt, Exists: statErr == nil,
		})
	}
	return d, nil
}

func (w *webSource) LaneEditor() (*web.LaneEditorData, error) {
	defer w.begin()()
	return w.editor(nil, "", false, "")
}

// changed answers a lane write: the agent note names the board's lanes, so it is
// rewritten at the moment they change (the terminal does the same on reload),
// and the editor is read again. A note that could not be written is the message.
func (w *webSource) changed(msg string, msgErr bool, id string) (*web.LaneEditorData, error) {
	set, err := lane.Load(w.root)
	if err != nil {
		return nil, err
	}
	if _, err := board.AnnounceInAgentFiles(w.s.WorkTree(), set.Facts()); err != nil {
		msg, msgErr = "the lanes changed but the agent note could not be updated: "+err.Error(), true
	}
	return w.editor(set, msg, msgErr, id)
}

// boardLane finds a lane of the board by id: 404 when it is not one.
func (w *webSource) boardLane(id string) (*lane.Set, *lane.Lane, error) {
	set, err := lane.Load(w.root)
	if err != nil {
		return nil, nil, err
	}
	l, ok := set.Get(id)
	if !ok {
		return nil, nil, fmt.Errorf("no lane %q is part of this board: %w", id, web.ErrNotFound)
	}
	return set, l, nil
}

func (w *webSource) AddLane(id string) (*web.LaneEditorData, error) {
	defer w.begin()()
	set, err := lane.Load(w.root)
	if err != nil {
		return nil, err
	}
	if _, on := set.Get(id); on {
		return nil, fmt.Errorf("lane %q is already part of this board: %w", id, web.ErrConflict)
	}
	if _, ok, err := installable(set, id); err != nil {
		return nil, err
	} else if !ok {
		return nil, fmt.Errorf("no lane %q is built in or in the catalogue: %w", id, web.ErrNotFound)
	}
	_, _, warnings, err := lane.Add(w.root, set, id)
	if err != nil {
		return nil, err
	}
	msg := "added " + id
	if len(warnings) > 0 {
		msg += " - " + warnings[0]
	}
	return w.changed(msg, len(warnings) > 0, id)
}

// installable finds a lane the board could add.
func installable(set *lane.Set, id string) (*lane.Lane, bool, error) {
	av, err := lane.Installable(set)
	if err != nil {
		return nil, false, err
	}
	for _, l := range av {
		if l.ID == id {
			return l, true, nil
		}
	}
	return nil, false, nil
}

func (w *webSource) RemoveLane(id string) (*web.LaneEditorData, error) {
	defer w.begin()()
	set, _, err := w.boardLane(id)
	if err != nil {
		return nil, err
	}
	if _, err := lane.Remove(w.root, set, w.s, id); err != nil {
		if strings.Contains(err.Error(), "cannot be removed") || errors.Is(err, lane.ErrManyLaneFiles) {
			return nil, fmt.Errorf("%w: %w", err, web.ErrConflict)
		}
		return nil, err
	}
	return w.changed("removed "+id, false, "")
}

func (w *webSource) MoveLane(id string, delta int) (*web.LaneEditorData, error) {
	defer w.begin()()
	set, _, err := w.boardLane(id)
	if err != nil {
		return nil, err
	}
	// lane.MoveLane leaves a lane at the end where it is; the page is told.
	if i := set.Index(id); (delta < 0 && i == 0) || (delta > 0 && i == len(set.Lanes)-1) {
		return nil, fmt.Errorf("lane %q is already the %s one: %w", id, map[bool]string{true: "first", false: "last"}[delta < 0], web.ErrConflict)
	}
	if err := lane.MoveLane(w.root, set, id, delta); err != nil {
		return nil, err
	}
	return w.changed("moved "+id, false, id)
}

func (w *webSource) PublishLane(id string) (*web.LaneEditorData, error) {
	defer w.begin()()
	_, l, err := w.boardLane(id)
	if err != nil {
		return nil, err
	}
	who := coreidentity.Slug(w.s.Actor)
	dst, err := lane.Publish(l, filepath.Join(w.s.SharedDir(), who), who, false)
	if err != nil {
		if strings.Contains(err.Error(), "already exists") {
			return nil, fmt.Errorf("%w: %w", err, web.ErrConflict)
		}
		return nil, err
	}
	rel, _ := filepath.Rel(w.root, dst)
	return w.changed("published to "+filepath.ToSlash(rel), false, id)
}

func (w *webSource) RefreshLane(id string) (*web.LaneEditorData, error) {
	defer w.begin()()
	set, _, err := w.boardLane(id)
	if err != nil {
		return nil, err
	}
	ds, err := lane.Drift(w.root, set)
	if err != nil {
		return nil, err
	}
	for _, d := range ds {
		if d.ID == id {
			if err := lane.RefreshDrift(d); err != nil {
				return nil, err
			}
			return w.changed("pulled the catalogue copy of "+id, false, id)
		}
	}
	return nil, fmt.Errorf("lane %q has not drifted from the catalogue: %w", id, web.ErrConflict)
}

func (w *webSource) AdoptLane(in web.LaneAdopt) (*web.LaneEditorData, error) {
	defer w.begin()()
	shared, _, err := lane.Shared(w.root)
	if err != nil {
		return nil, err
	}
	for _, sl := range shared {
		if sl.Folder != in.Folder || sl.Lane.ID != in.ID {
			continue
		}
		dst := filepath.Join(lane.UserLanesDir(), sl.Lane.ID+".md")
		if _, err := os.Stat(dst); err == nil && !in.Overwrite {
			return nil, fmt.Errorf("%s is in your catalogue already: %w", sl.Lane.ID, web.ErrConflict)
		}
		if _, _, err := lane.Adopt(sl.Path, lane.UserLanesDir(), in.Overwrite); err != nil {
			return nil, err
		}
		return w.changed("adopted "+sl.Lane.ID+" into your catalogue", false, sl.Lane.ID)
	}
	return nil, fmt.Errorf("no shared lane %q in folder %q: %w", in.ID, in.Folder, web.ErrNotFound)
}

func sha(b []byte) string {
	s := sha256.Sum256(b)
	return hex.EncodeToString(s[:])
}

// editTarget is the file an edit of lane id is made in, and what it holds now:
// the board's own file, or for a lane with no file of its own - a built-in on
// offer - its catalogue override, which is exported on the first save. A lane
// the board has not added is edited in the catalogue too, as the terminal's E
// does. Called with w.mu held.
func (w *webSource) editTarget(id string) (set *lane.Set, l *lane.Lane, path string, content []byte, err error) {
	if set, err = lane.Load(w.root); err != nil {
		return
	}
	var ok bool
	if l, ok = set.Get(id); !ok {
		if l, ok, err = installable(set, id); err != nil {
			return
		} else if !ok {
			err = fmt.Errorf("no lane %q is part of this board or in the catalogue: %w", id, web.ErrNotFound)
			return
		}
	}
	path = l.Source
	if l.Builtin {
		path = filepath.Join(lane.UserLanesDir(), l.ID+".md")
		if content, err = os.ReadFile(path); err == nil {
			return
		} else if !os.IsNotExist(err) {
			return
		}
		content, err = lane.Bytes(l)
		return
	}
	content, err = os.ReadFile(path)
	return
}

func (w *webSource) LaneFile(id string) (*web.LaneFile, error) {
	defer w.begin()()
	_, l, path, b, err := w.editTarget(id)
	if err != nil {
		return nil, err
	}
	return &web.LaneFile{ID: id, Content: string(b), Version: sha(b), Path: path, Builtin: l.Builtin}, nil
}

func (w *webSource) SaveLaneFile(id string, in web.LaneFileSave) (*web.LaneEditorData, error) {
	defer w.begin()()
	set, l, path, cur, err := w.editTarget(id)
	if err != nil {
		return nil, err
	}
	if in.Version != sha(cur) {
		return nil, fmt.Errorf("the lane file changed since you opened it; reload it and edit again: %w", web.ErrStale)
	}
	// A file the board cannot load is never written: parse it first, as
	// Load does, and keep the id, which is what the order file, the tickets
	// and 'jaira lanes remove' find the lane by.
	got, err := checkLane(in.Content, path)
	if err != nil {
		return nil, err
	}
	if got.ID != id {
		if _, taken := set.Get(got.ID); taken {
			return nil, fmt.Errorf("the id %q is another lane's on this board: %w", got.ID, web.ErrConflict)
		}
		return nil, fmt.Errorf("a lane keeps its id (%q): tickets and the lane order name it; make a new lane instead: %w", id, web.ErrConflict)
	}
	if l.Builtin {
		if err := os.MkdirAll(lane.UserLanesDir(), 0o755); err != nil {
			return nil, err
		}
	}
	var twin string
	var twinBytes []byte
	if strings.HasPrefix(path, lane.ProjectLanesDir(w.root)) {
		twin, twinBytes = lane.CatalogueTwin(path, id)
	}
	if err := ticket.WriteAtomic(path, []byte(in.Content)); err != nil {
		return nil, err
	}
	msg, msgErr := "saved "+id, false
	if twin != "" {
		if m, e := lane.WriteThrough(path, twin, twinBytes); m != "" {
			msg, msgErr = m, e
		}
	}
	d, err := w.changed(msg, msgErr, id)
	if d != nil {
		d.Version = sha([]byte(in.Content))
	}
	return d, err
}

// checkLane parses the text of a lane file the way Load will, and answers a
// text that does not parse, or is over a megabyte, as the request's fault.
func checkLane(content, path string) (*lane.Lane, error) {
	if len(content) > maxLaneFile {
		return nil, invalid("the lane file is over %d bytes", maxLaneFile)
	}
	l, err := lane.Parse([]byte(content), path)
	if err != nil {
		return nil, fmt.Errorf("%w: %w", err, web.ErrInvalid)
	}
	return l, nil
}

func (w *webSource) NewLane(content string) (*web.LaneEditorData, error) {
	defer w.begin()()
	set, err := lane.Load(w.root)
	if err != nil {
		return nil, err
	}
	// The file is named after the id the text carries, which parse constrains
	// to lowercase letters, digits and dashes: nothing the client sent is a path.
	l, err := checkLane(content, "new lane")
	if err != nil {
		return nil, err
	}
	if l.ID == lane.PlaceholderID() {
		return nil, invalid("%q is the template's placeholder id; give the lane an id of its own", l.ID)
	}
	if _, on := set.Get(l.ID); on {
		return nil, fmt.Errorf("lane %q is already part of this board: %w", l.ID, web.ErrConflict)
	}
	dir := lane.ProjectLanesDir(w.root)
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return nil, err
	}
	path := filepath.Join(dir, l.ID+".md")
	f, err := os.OpenFile(path, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0o644)
	if errors.Is(err, os.ErrExist) {
		return nil, fmt.Errorf("%s exists already: %w", filepath.Base(path), web.ErrConflict)
	}
	if err != nil {
		return nil, err
	}
	_, werr := f.Write([]byte(content))
	if cerr := f.Close(); werr == nil {
		werr = cerr
	}
	if werr != nil {
		os.Remove(path) // never leave half a lane for Load to skip with a warning
		return nil, werr
	}
	msg, msgErr := lane.CatalogueNewLane(path)
	if msg == "" {
		msg = "added " + l.ID
	}
	d, err := w.changed(msg, msgErr, l.ID)
	if d != nil {
		d.Version = sha([]byte(content))
	}
	return d, err
}
