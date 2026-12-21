---
id: 01MA7AC9XJVA2EWBB890YWGZM3
title: "Web create flow, filter, pickers and key map"
status: in-progress
ready: true
creator: Kinan
assignee: Kinan
goal: "Tickets can be created, filtered, searched and driven from the keyboard like in the TUI."
context: |-
  TUI keys: n new, / filter, u people picker, M milestone picker, t tag legend, ? help, r reload, enter open, j/k and arrows move, g/G first/last. Kanzo: '+' in a column or n creates a ticket and opens it in the panel; an untouched new ticket is removed again; Cmd/Ctrl-K opens a global search; f focuses the filter; h toggles a 'needs me' filter.
  Filter syntax lives in internal/tui/model.go:matches/matchesTerm/matchField: keys id, ticket, title, goal, context, assignee, user, tag(s), milestone, lane, status, body; space = AND, comma = OR, quotes keep words together; user, tag, milestone match exactly, the rest by substring; plain words search id, title, goal, context, DoD, assignee, status, tier, body, tags and checklist items; the filter also applies to logbook cards. Move this matcher into core so the server evaluates it and the TUI uses the same code.

  Part of the web-board epic: one Kanzo-style web board with drag and drop and every TUI feature, replacing the epic-only `jaira web`. Full design, decisions D1-D13 and API list: docs/superpowers/specs/2026-12-19-web-board-design.md (written by ticket HQD6AT; until it is merged read that ticket's context). Kanzo is AGPL-3.0, jaira is MIT: re-create the look from ~/projects/kanzo/docs/img screenshots, copy no Kanzo code or CSS. Add core/release/notes/<this ticket handle>.md for every change a user can notice.
definition-of-done: "The TUI filter matcher is in core, the TUI uses it unchanged in behaviour, and the web filter box sends the same query to the server which filters the board and highlights matches"
tags:
  - web
blocked-by:
  - 01MA7AARXF7HVE5QYNZXV5CF3Y
  - 01MA7AB0N5P69YHSDPQV2T196J
related: []
commits: []
created-at: 2026-12-19T14:13:03Z
updated-at: 2026-12-21T21:51:11Z
updated-by: Kinan
question: ""
claimed-by: DZQ75T-3672597
claimed-at: 2026-12-21T21:28:30Z
outcome-what: "core/filter now holds the TUI filter; the web board gained filter box with highlights, u/M/t pickers, needs-me, state in the URL, title-first create with draft form and Undo (one notice per removed ticket), Ctrl/Cmd-K search over all repos that stops when abandoned, the keys.ts key table and ? overlay. The epic: filter key is not in it: it waits for F1KZNF."
outcome-why: "The web board could not create, filter, search or be driven from the keyboard like the TUI."
outcome-resolves: "DoD 1-5 and 7-14 ticked with proofs. DoD 6 open: F1KZNF is not in origin/feat/web-board. DoD 15 and 16 are seen-by-a-person. Checked: concurrency (versioned delete under the ticket lock, queued saves, stale answers dropped), error paths (partial save, broken or slow repo), unusual input (empty, emoji, markup, regex, Turkish I, 450 cards), permissions (writes stay behind the existing guard; search is a read)."
review-summary: |-
  Round 3: send back. One must-fix finding, new in 44fdb5a4. The three findings of round 2 are fixed.
  MUST 1. core/web/ui/src/features/create-ticket/model/draft.ts, left(replacing) and make(): typed text is lost without a word (DoD 10). Sequence: empty ticket A is open, the person enters title B, the delete of A is refused (A was changed since, is referenced, or the request failed). leave() sets removing back to false and left(true) keeps A as the draft, so A's form takes text again while the request that creates B is still out. When B is there, make() overwrites s.draft: what was typed into A is gone, with no request, no error and no notice. Reproduced with a fake request; ec239b44 does not do it, because it dropped A before that request. Fix: delete the replacing parameter and the refused line and always set s.draft = null once left() has dealt with the draft, as leaving by navigation does. Nothing is lost that way: this branch is only reached when nothing was typed, and A stays on the board. Change the test "the form is read-only while its ticket is deleted, and editable again when the delete is refused": after a refused delete and a failed create the draft is null. Add a test that no form is editable while the request for B is out.
  Checked, nothing to do: on leaving by navigation no text can be lost - the form is read-only while the delete is out, and only a draft with nothing typed is dropped. ticket.LoadFile returns the same errors as the four copies it replaced, and the search still skips a file that does not read. Has() compares as the Members() lookups did. splitTerm has no caller left.
  Not findings: DoD 6, 15, 16.
round: 4
back-from: critique
back-by: lane
back-count: 1
review-gaps: |-
  Seven cuts made, behaviour unchanged, uncommitted in the worktree; core/web/ui/dist is not rebuilt. The next in-progress round has to commit them, run npm run build and commit dist. No further round is needed for them.
  DONE 1. internal/cli/web_search.go:66: the read, ParseDoc, Decode sequence was a fourth copy of what core/ticket/store.go had in loadHeader, Load and LoadAnywhere. All four now call the new ticket.LoadFile(path).
  DONE 2. internal/cli/web_write.go:275 and :284: slices.Contains(x.Members(), id) copied each list to ask what Milestone.Has and Epic.Has already answer. They call Has now.
  DONE 3. internal/tui/model.go:785: splitTerm only forwarded to filter.Split. Deleted; ticks.go, layer.go and userpicker_test.go call filter.Split.
  DONE 4. core/web/ui/src/features/create-ticket/model/draft.ts:223: saveDraft answered true or false and nobody read it. It answers nothing now.
  DONE 5. core/web/ui/src/features/create-ticket/index.ts:1: saveDraft was exported with no importer outside the feature. Export removed.
  DONE 6. core/web/ui/src/features/filter-board/index.ts:1: the same for the types PickerKey and Row.
  DONE 7. core/web/ui/src/entities/board/index.ts:5: not a cut. BoardPage.svelte:4 imports the type Shown from here, but it was not exported. The build strips types and stays silent, so the type was lost. Export added.
  LEFT, not worth a round of its own:
  a. draft.ts:54: message() is the third copy of the one-liner in shared/lib/live.ts:63 and entities/ticket/model/loader.ts:15. Cut: export one from shared/lib.
  b. draft.ts:96-112: leave() tells 'kept' from 'saved', but only 'removed' is acted on (draft.ts:164); untouched() checks dirty() again right after leave() did. Cut: return whether it was removed. Its tests name all three answers, so only do it if left() is rewritten for critique finding 2 anyway.
  c. App.svelte:172: backToDraft repeats the to(...) of created() at line 138. Cut: created calls backToDraft, then refresh. Take it along with critique finding 3, which edits that toast.
  d. App.svelte:119: PICKERS repeats the keys u, M and t from keys.ts. If a key is changed there, the picker no longer closes on the key that opened it. Cut: look the key up in KEYS by name.
  LEFT, looks like a duplicate but is not: internal/cli/tickets.go:516 matches() (jaira list -q, a plain substring over fewer fields, older than this ticket; using core/filter would change its answers); filterterm.ts beside core/filter Split and Set (one shared case table, DoD 8); newest() in global-search beside the inline counters of other pages (DoD 12 asks for its test).
  Cost: nothing on a hot path worth changing.
  Checked: go vet and go test ./... without -race in golang:1.27, npm test 209 of 209, vite build into a temporary folder.
---

# Web create flow, filter, pickers and key map

## Definition of Done

- [x] The TUI filter matcher is in core, the TUI uses it unchanged in behaviour, and the web filter box sends the same query to the server which filters the board and highlights matches
  proof: core/filter/filter.go:30 (Match); internal/tui/filter_test.go passes unedited; TestWebBoardFilterHidesAndKeepsEveryTicket
- [x] n and the '+' of a lane create a ticket (title first, fields next) and open it in the panel; an untouched new ticket is deleted again
  proof: draft.test.ts 'leaving: nothing typed removes...'; browser run: n, title, Enter, Esc removed the ticket
- [x] People, milestone and tag pickers filter the board; a needs-me toggle shows only tickets in lanes that need a person or with an open question; filter state lives in the URL
  proof: rows.test.ts, columns.test.ts 'the filter and needs-me hide cards only', route.test.ts; browser run: u/t/M apply, q= in URL survives reload
- [x] Cmd/Ctrl-K opens global search across all repos; Esc, j/k, arrows, g/G, enter, r work as in the TUI; m is only named in shared/lib/keys.ts and the ? overlay, 8BKBNK builds its lane picker (decision teamlead 2026-12-21); ? shows the key map
  proof: keys.test.ts 'every listed key is the one its handler looks up', 'Ctrl-K and Cmd-K search'; cursor.test.ts; TestWebSearchFindsFiledTickets
- [x] go test ./... -race green; dist committed; release note line added
  proof: go vet + go test -race ./... in golang:1.27 exit 0; npm test pass; core/web/ui/dist committed; core/release/notes/YWGZM3.md
- [ ] epic:<name> typed in the web board filter box narrows the board to that epic's tickets, same as the TUI filter (moved here from F1KZNF DoD 3, decision teamlead 2026-12-21)
- [x] The create flow is title first: an inline title box in the lane, Enter creates the ticket in that lane and opens the panel with a form for goal, context, DoD, assignee and tags; closing deletes it only if nothing but the title was ever set, with an undo-able 'empty ticket removed' notice (decision Kinan 2026-12-21)
  proof: features/create-ticket/ui/TitleBox.svelte, DraftForm.svelte; draft.test.ts; browser run: Enter creates, form, Esc shows 'Empty ticket removed', Undo recreates
- [x] class: the page never decides what matches. TUI, board?q= and /api/search all call core/filter; the page only composes key:value terms, and one shared case table (quotes, comma in a name, 'tag: ui', upper case, unbalanced quote, empty value) passes in Go and in node
  proof: core/filter/testdata/terms.json run by TestSplitAndSetShareTheTableWithThePage and shared/lib/filterterm.test.ts
- [x] acceptance rule: keeping an empty ticket is better than deleting one that holds anything. The delete names the version from creation; a ticket changed by anybody since (CLI, another tab, a title edit) or referenced by another is kept; test with a CLI write between create and close
  proof: TestWebDeleteWithAVersionKeepsWhatHoldsAnything (internal/cli/web_search_test.go)
- [x] failure halfway: a save that fails after the first of its three requests keeps the typed text, says which part failed, and the retry adds no DoD item twice; leaving the form by any way (Esc, x, other ticket, view, board, repo) never drops typed text silently; Enter pressed twice in the title box creates one ticket
  proof: draft.test.ts 'a save failing at ... keeps the text'; browser run: Esc/x/other ticket/view/repo kept the text, Enter twice made one ticket
- [x] a filter or needs-me hides cards only: no browser notification fires because of it, an open ticket stays open, the pickers still list hidden people, tags and milestones, and a ticket just created stays visible under a filter it does not match
  proof: arrivals.test.ts 'a filter hiding or showing cards raises nothing'; columns.test.ts (draft stays); browser run: ticket made under q=zzzz stayed visible
- [x] edge inputs, each with a test: empty query; no match at all; title or query with <b>, regex characters, emoji, Turkish dotted I (shown as text, highlight never alters it); a pasted multi-line title; 200+ cards; an older answer arriving after a newer one is dropped, for the filter and for search
  proof: TestMatchEdgeInputs, TestMarks, marks.test.ts, live.test.ts 'older filter', search.test.ts 'older answer', draft.test.ts 'pasted multi-line', columns.test.ts '200 and more'
- [x] global search: a repo that cannot be opened, or takes over 5 s, is named and the others still answer; logbook and archive tickets are found and open read-only
  proof: TestSearchNamesTheRepoThatDidNotAnswer, TestWebSearchFindsFiledTickets (logbook and archive); the panel has no edit controls
- [x] existing keys keep their meaning: z c L S y l unchanged; b is next board on the board and first blocker in an open ticket, as in the TUI; one Esc press does one thing (dialog, title box, panel, filter)
  proof: keys.test.ts 'z, c and b are the board keys', 'L and S...'; BoardPage.svelte key(); browser run: Esc closed panel first, then filter
- [ ] seen by a person: in your browser, light and dark: type a filter and see the matching words marked and the other cards gone; open u, M and t, tick two, apply
- [ ] seen by a person: press n, type a title, Enter, then Esc: the notice appears and Undo brings the ticket back; Ctrl-K (Cmd-K on a Mac) opens the search and not the browser's own

## Options

- [ ] brainstorm
- [x] planning

## Plan

<Steps, in order — filled in by the pre-process step, or by you.>

- [x] base: merge origin/feat/web-board into feat/ywgzm3 once MF8HD1 (read panel, accepted, still only on feat/mf8hd1) is in it; the panel, j/k, wide and route steps build on it. If F1KZNF is in too, take it along. If MF8HD1 is missing, merge feat/mf8hd1 as 7VBM68 did
- [x] new package core/filter: move matches, filterTerms, filterValues, splitOutsideQuotes, splitTerm, matchesTerm, matchField out of internal/tui/model.go as Match(t, q, Env), Split(filter, key), Set(filter, key, values). Env{People, Milestones, Epics func() map[string][]string} replaces the globals. internal/tui keeps matches(t, q, ms) and splitTerm as one-line wrappers, so filter_test.go and tags_test.go stay unedited and prove unchanged behaviour
- [ ] DEPENDS ON F1KZNF: once it is in origin/feat/web-board, merge that, move its case "epic" from matchField into core/filter reading Env.Epics, and let the TUI pass its existing boardEpics lookup. Do not write the epic key or epic.Names here before that. Its TestFilterNarrowsToAnEpic must pass unedited
- [x] core/filter Marks(q): the words a card may highlight, as {field, text}, field empty for plain words, else title, goal, id, assignee; server-side so the page never parses the filter. Table tests in Go
- [x] server: GET board takes q; BoardSource.Board(name, q) and its test callers. The answer stays complete: a ticket or logbook card that does not match carries card.hidden=true, and marks lists the words. Do not leave tickets out: notify arrivals, the open panel, the pickers and 8BKBNK's selection read the full board. Env.Epics uses epic.Names(w.y, ix), read only when the query names epic:
- [x] server: web.Lane gets default (lane.Set.Default), so n knows its lane; DELETE tickets/{id} takes an optional version, checked against the ticket under the store's lock in core/edit.Delete; changed since: 409 and the file stays. Tests for both
- [x] server: new files core/web/search.go and internal/cli/web_search.go: GET /api/search?q= runs core/filter over link.Index.All() (every board, refs, logbook, archive) of every listed repo in parallel, on a new optional Handle.Search. Answer {results[{repo, repo_name, board, id, handle, title, lane, place}], more, errors[{repo, error}]}, newest first, at most 50 per repo, 5 s per repo. Measure it on this repo's 283 filed tickets; only if a query takes over 300 ms cache the parsed filed tickets
- [x] keys.ts: one table KEYS (name, key, text for the overlay, scope board|panel|global) that boardKey, globalKey and MF8HD1's panelKey look up, with today's return values unchanged. New: n, /, u, M, t (tags), h (needs me), j k arrows g G, r, ?, and Ctrl/Cmd-K as its own function because keyTaken refuses modifiers; m is named and returns 'move' with no handler. Node tests: no key twice in one scope, the overlay lists every row, keys stay out of fields and dialogs. Land this step first and alone so 7VBM68 and 8BKBNK can add rows
- [x] route.ts: q and me=1 in the hash; shell.filter and shell.needsMe go away. q changes replace the history entry; a repo switch clears both (as the TUI does), a board switch keeps them. live.ts: select(repo, board, q); an answer for an older q is dropped and the old board stays on screen until the new one is there. Header input: own text, 200 ms debounce
- [x] shared/lib/filterterm.ts: splitTerm and setTerm for the pickers, replacing the private copy in pages/roadmap/model/show.ts. One table of cases, core/filter/testdata/terms.json, is read by the Go test and by the node test, so the two cannot drift
- [x] features/filter-board/ui/TickPicker.svelte (native dialog, one component for u, M and t): rows with counts, space ticks, enter applies, x clears, Esc leaves the filter as it was; opens with what the filter already holds ticked. People from assignee and creator of all tickets, logbook included, most tickets first; milestones by their label (name-ID for twins); tags with their colour. Buttons in the header open the same dialogs
- [x] columns(): skip card.hidden and, with needs-me on, everything that is neither in a lane of kind human nor carries a question; the draft ticket is never skipped. Counts are of what is shown. BoardCard: a small Marked.svelte that splits text on an escaped, case-insensitive regex into <mark> spans, never as HTML
- [x] cursor: entities/board/model/cursor.ts, pure step(columns, id, key) plus the id in view.svelte.ts; the board focuses that card's title button and scrolls it into view, so enter is the button's own press. 8BKBNK's lane picker reads the same id. Board keys j k arrows g G act only while no panel is open; with a panel MF8HD1's keys stay, but neighbour() gets the shown cards, not the hidden ones
- [x] Esc, one step per press: dialog, title box, panel, filter. PanelSlot calls preventDefault when it closes, so the board's handler does not also clear the filter on the same press. r calls refresh
- [x] features/create-ticket/model/draft.ts, pure with node tests: the draft {repo, board, lane, id, version at creation, typed values, what is already saved}. leave(draft): typed text not saved: save it; nothing saved and nothing typed: DELETE with that version; a 409 keeps the ticket. Save sends PATCH, then dod, then tags, and a retry sends only what is not saved yet, so no DoD item lands twice
- [x] features/create-ticket/ui/TitleBox.svelte in Board.svelte: '+' on every lane but the terminal and unknown ones, thin strips too (the lane widens while the box is open); n and the header's New ticket open it in the default lane. Enter creates and opens the panel, Esc or an empty title closes it; Enter twice creates one ticket; a refusal keeps the text
- [x] features/create-ticket/ui/DraftForm.svelte in the panel while the open ticket is the draft: goal, context, DoD (one per line), assignee and tags with suggestions, Save; then the normal panel shows. One effect in App.svelte runs leave() on every way out: Esc, x, another ticket, view, board or repo. Notice 'Empty ticket removed' with Undo, which creates it again (same title, lane, board; new id) and opens it. A failed save says so and leads back to the typed text; beforeunload warns while text is unsaved
- [x] features/global-search/ui/SearchDialog.svelte: Ctrl/Cmd-K, also from inside the filter box but not over another dialog; 200 ms debounce, an older answer dropped, results by repo with lane and place, arrows and enter open repo, board and ticket with the filter cleared; a repo that failed is named
- [x] widgets/key-map/ui/KeyMap.svelte: ? opens the table from keys.ts plus the filter syntax in three lines; m is listed as move. Header.svelte and App.svelte: wire the new parts, no logic there
- [x] spec docs/superpowers/specs/2026-12-19-web-board-design.md: board?q=, card.hidden, marks, /api/search, DELETE version, route q and me; key map rows t, h, Ctrl/Cmd-K, and b as it is in the TUI: next board on the board, first blocker in an open ticket
- [x] browser check against a temp repo with a throwaway HOME and JAIRA_HOME: create, close, undo; create, type, close; filter, pickers, reload with the URL; search over two repos; keys and Esc order. As cases in core/web/ui/e2e if 8BKBNK's e2e has landed, else by hand with playwright-cli, result in a note
- [x] core/release/notes/YWGZM3.md; npm run build and npm test; go vet and go test ./... -race -timeout 20m in docker golang:1.27; git checkout -- .jaira/lanes; commit code, dist, note and ticket file as feat(YWGZM3)

## Progress
- **2026-12-21 19:50 · Kinan** — From F1KZNF: the web header filter must support the epic:<name> key, as the TUI filter does. It needs a ticket-id -> epic-names lookup: use the new core/epic helper epic.Names(refs, ix) (core/epic/epic.go), which both the TUI (internal/tui/model.go epicLookup) and the web board (internal/cli/web_board.go) now call; the web Board and Detail payloads already carry epics[] per ticket.
- **2026-12-21 20:51 · Kinan** — parent session: orca terminal term_e8a5dee8-1982-4ab6-8927-6afdda1e8b50
- **2026-12-21 20:51 · Kinan** — Two decisions are open on YWGZM3. Both are blocking the plan.

Question 1: when does a ticket made with n or '+' come to exist?
Known: jaira refuses a ticket without a title, and creating one writes a file and pushes its ref. 7VBM68 builds the inline editing of all fields in the panel.
1. Title first (Recommended): an inline title box opens in the lane; Enter creates the ticket in that lane and opens the panel with a small form for goal, context, DoD, assignee and tags. Closing the panel deletes the ticket only if nothing but the title was ever set, after an undo-able notice "empty ticket removed". Costs a small form of our own, which 7VBM68's inline fields can replace later.
2. Create at once as "Untitled" like Kanzo: panel opens immediately; deleted on close while the title is still "Untitled" and nothing else is set. A typed title is never lost, but every stray n pushes a ref and deletes it again.
3. Draft in the browser: title and fields are one form in the panel, and the ticket is written only on Save. Nothing to delete and no ref noise, but it departs from the wording of DoD 2 ("deleted again").

Question 2: DoD 4 here lists the key m, and 8BKBNK DoD 5 also says "m opens a lane picker and moves the card". Who builds it?
1. 8BKBNK builds the lane picker and the move; YWGZM3 only names m in shared/lib/keys.ts and in the ? overlay (Recommended). No picker is built twice; m does nothing until 8BKBNK is merged.
2. YWGZM3 builds it, and 8BKBNK drops that item.

Not asked, taken from the spec: f stays "force a refused move" and "/" focuses the filter; the pickers write into the filter text as in the TUI; a filter hides the cards that do not match and marks the matched words in the ones that do.
- **2026-12-21 20:52 · Kinan** — Decision (Kinan, 2026-12-21), create flow: title first. An inline title box opens in the lane; Enter creates the ticket in that lane and opens the panel with a small form for goal, context, DoD, assignee and tags. Closing the panel deletes the ticket only if nothing but the title was ever set, with an undo-able 'empty ticket removed' notice.
- **2026-12-21 20:52 · Kinan** — Decision (teamlead, 2026-12-21), key m: 8BKBNK builds the lane picker and the move. This ticket only names m in shared/lib/keys.ts and in the ? overlay, so no picker is built twice.
- **2026-12-21 20:56 · Kinan** — Plan, choices and what they rest on.

- MF8HD1 is accepted but not in origin/feat/web-board yet. It adds the panel, j/k, wide and panelKey. The UI steps need it first.
- Only one step waits for F1KZNF: the epic key. Its matcher change is one case in matchField plus the boardEpics lookup. Both fit into core/filter as Env.Epics. The rest can start without it, but DoD 6 cannot be ticked before.
- The filtered board is sent whole, with card.hidden on what does not match. Leaving tickets out would fire false notifications (features/notify compares two boards), close the open ticket and empty the pickers.
- 'Only the title was ever set' is checked by version: the version at creation must still be the version. A renamed but otherwise empty ticket is therefore kept. That is the safe side.
- The empty ticket is deleted at once and Undo creates it again with a new id. A delayed delete would leave it behind whenever the tab closes.
- '+' is not shown on the terminal lane: a ticket born in done skips every gate. The API and 'jaira create --lane' still allow it.
- **2026-12-21 20:56 · Kinan** — Keys weighed against the spec's key map. No existing key changes.

- b: the spec says 'open the blocker', the page has 'next board'. The TUI has both: next board on the board, blocker in an open ticket. MF8HD1 already does the same. Keep it and correct the spec row.
- f: spec, force a refused move (8BKBNK). Kanzo's 'f focuses the filter' is not taken; / does that.
- h: free in the spec and on the TUI board. Used for needs me, as the context asks.
- t: missing in the spec, the TUI's tag legend. In the web it opens the tag picker, which shows the colours too.
- l stays links, so lanes change with the arrows only.
- n e a x X R f in an open ticket belong to 7VBM68, m to 8BKBNK. They add rows to the table in keys.ts. p (repo switcher) is in the spec but in no ticket's definition of done; not built here.
- Not done: letters on a non-Latin keyboard layout. The TUI maps them (internal/tui/keylayout.go), no web key does.
- **2026-12-21 21:03 · Kinan** — Server done (core/filter, board?q=, card.hidden, marks, lane.default, DELETE version, /api/search). Deviations: (1) search reads filed tickets whole, not via link.Index.All(), which loads headers only and would miss body words; rejected-on-ref tickets are not searched. (2) Delete with a version also keeps a ticket a milestone or epic lists, since membership does not change the ticket file. (3) value quoting moved from tui applyTicks into filter.Set so page and TUI share the rule. (4) claim by DZQ75T-1884207 not stolen.
- **2026-12-21 21:12 · Kinan** — UI done and checked by hand with playwright-cli (no e2e suite on this branch) on a temp repo with a remote, throwaway HOME/JAIRA_HOME, port 47913: n/+, Enter twice = one ticket, Esc removes + Undo, x removes, typed text survives Esc/x/other ticket/view/repo switch, failed tags save names the part and keeps text, filter marks + URL reload, u/t/M apply and reopen ticked, h, j/k/arrows/g/G/Enter, ? overlay, Esc panel then filter, Ctrl-K over two repos, create under a non-matching filter. Deviation: a new ticket carries core's template DoD line; the form's first typed line replaces it (dod/1 PATCH). Draft-failure message reads 'Not saved: <part> (<error>)'. The thin-lane + opens the box by widening the lane. OPEN: plan 3 (epic key) and DoD 6 wait for F1KZNF in origin/feat/web-board (not there, still 471319bb); DoD 15/16 are for a person.
- **2026-12-21 21:28 · Kinan** — critique: round 1, send back. MUST 1. core/web/ui/src/features/create-ticket/model/draft.svelte.ts:93 (make: create.removed = null): an empty new ticket A is still open, the person presses a lane's + or "New ticket", types a title and Enter. submit() calls settle(), which deletes A and sets create.removed = A; make() then sets it to null. A is gone with no notice and no Undo (DoD 7). Fix: drop that line from make(); undo() already clears removed itself. Then a notice can exist beside an open draft B, so undo() must await settle() first and, when that answers false, keep create.removed, say why and create nothing - otherwise make() replaces B and loses its typed text (DoD 10). Take care that settling an empty B sets create.removed = B: undo() must hold A before it settles and must not clear B's notice afterwards. Add a test for both sequences; draft.svelte.ts has none, so move the sequence into draft.ts or drive it with a fake request.
MUST 2. core/web/ui/src/app/App.svelte:349-362 (toast): when Undo fails, undo() sets create.removed back and create.error, but the toast tests create.removed first and never shows the error. The Undo button looks dead. Fix: show create.error inside the removed branch too, beside Undo. Seven optional findings are in review-summary.
- **2026-12-21 21:28 · Kinan** — Dispatcher, critique round 1: fix both must-fix findings and all seven optional ones in review-summary in this round; the optional ones are small and one of them (a reworded DoD line after a partly failed save) touches DoD 10.
- **2026-12-21 21:31 · Kinan** — Critique round 1: all nine fixed, none refused. Both must-fixes reproduced in the browser first. Removed drafts are now a stack (create.removed), newest shown: a single slot could not hold B's notice and a failed Undo of A at once. Submit, Undo, Save and leave share one queue in draft.ts drafts(); settle(d) only touches that draft, else the leave effect would remove the one just created. Finding 5: a DoD line the person deletes (not rewords) after a partly failed save stays on the ticket - no API removes a checklist item.
- **2026-12-21 21:37 · Kinan** — Dispatcher, critique round 2 passed with three optional findings (review-summary). They are to be fixed before testing, in one round with what optimize finds: (1) draft.ts saveDraft takes the draft at the press; (2) draft.ts left(): text typed into A while A is being deleted leaves the page stuck and that text cannot be saved, which breaks DoD 10, so this one is a must; (3) App.svelte toast: a failed save shows 'Back to it' even with an old removed notice up. The critic reproduced (1) and (2) with a fake API.
- **2026-12-21 21:43 · Kinan** — Dispatcher, optimize round 1: the seven cuts are in the worktree, uncommitted; the next in-progress round commits them, rebuilds dist, fixes the three critique round 2 findings and takes leftovers a-d from review-gaps along.
- **2026-12-21 21:45 · Kinan** — Critique round 2 and optimize: three findings fixed (Save takes its draft at the press; form read-only while the delete is out, and kept as a form when the delete is refused during a create; 'Back to it' beside an old notice), seven optimize cuts committed, leftovers a-d all done. A refused delete on leaving the form by navigation still drops the draft as before: the panel then shows the ticket as it is now.
- **2026-12-21 21:50 · Kinan** — critique: round 3, send back. MUST 1. core/web/ui/src/features/create-ticket/model/draft.ts, left(replacing) and make(): typed text is lost without a word (DoD 10). Sequence: empty ticket A is open, the person enters title B, the delete of A is refused (A was changed since, is referenced, or the request failed). leave() sets removing back to false and left(true) keeps A as the draft, so A's form takes text again while the request that creates B is still out. When B is there, make() overwrites s.draft: what was typed into A is gone, with no request, no error and no notice. Reproduced with a fake request; ec239b44 does not do it, because it dropped A before that request. Fix: delete the replacing parameter and the refused line and always set s.draft = null once left() has dealt with the draft, as leaving by navigation does. Nothing is lost that way: this branch is only reached when nothing was typed, and A stays on the board. Change the test "the form is read-only while its ticket is deleted, and editable again when the delete is refused": after a refused delete and a failed create the draft is null. Add a test that no form is editable while the request for B is out.
- **2026-12-21 21:50 · Kinan** — Dispatcher, critique round 3 sent back with one must-fix. The cause was my brief for the last round, which asked for the form to be editable again after a refused delete. That instruction is withdrawn: follow the critic's fix (remove the replacing parameter and the refused line, left() always clears the draft).
- **2026-12-21 21:51 · Kinan** — Critique round 3: left() always drops the draft again (replacing/refused removed). Keeping A editable after a refused delete lost what was typed into it once B arrived.
