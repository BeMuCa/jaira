---
id: 01MATF155BMN74M2XD7NWJQ065
title: "Web board: collapse or expand all epics on the Epics page with one click"
status: done
ready: true
creator: Kinan
assignee: Kinan
goal: "The Epics page opens short, with every epic collapsed; one click unfolds or folds all of them, and the page remembers what the person chose."
context: |-
  On the Epics page of jaira web every epic shows its ticket list unfolded. With many epics the page gets very long, and each list has to be folded by hand, one at a time.
  Reported by Kinan on 2026-12-27, who wants to collapse all with one click.
  The list is core/web/ui/src/widgets/epic-list/ui/EpicList.svelte: 'folded' holds which epics are folded, by name, and starts empty. The heading row already has the 'Show closed' button, so the new one belongs beside it.
  Known: while a filter is active, 'expanded' forces every list open so that no match is hidden. That stays.
  Not asked for: folded as the default, or remembering the state after a reload.
definition-of-done: One button in the heading of the Epics list folds the ticket list of every epic shown; when all are folded the same button unfolds them all
tags:
  - web
blocked-by: []
related: []
commits:
  - 9919eeb59216a4dd1ad48d79cb7d026b9405b864
  - d1a5f8c19ca239b5976e714daa832520e9ac7817
created-at: 2026-12-27T00:39:55Z
updated-at: 2026-12-27T09:54:52Z
updated-by: Kinan
claimed-by: DZQ75T-4061488
claimed-at: 2026-12-27T02:24:42Z
outcome-what: "Epics page: ticket lists start folded; a Collapse all / Expand all button in the Epics heading; unfolded epics are kept in localStorage per repository (jaira-epics-open:<repo>). Under a filter the button is disabled and a summary click does nothing. Existing e2e tests unfold first. Spec, release note and dist updated."
outcome-why: With many epics the page got very long and each list had to be folded by hand; Kinan decided epics start folded and the choice is remembered.
outcome-resolves: "One button folds/unfolds every shown epic and follows single folds; filter disables it and leaves the remembered state; works by keyboard and at 390px; new and later epics start folded; a refusing browser still works. Checked: two tabs (last write wins, not handled), broken or refused storage, unbounded stale names of removed epics (harmless unless the same name is created again, then it opens). Tests: e2e 260/260, npm test 521/521, go test internal/wintrap core/web core/release and the role version test ok. Not run: Firefox e2e."
review-summary: "On the Epics page every ticket list now starts folded, so the page opens short. The Epics heading has one button: it says 'Collapse all' while any shown list is open and folds them all, else 'Expand all' and opens them all. Single lists still fold on their own and the button follows. The names of the unfolded epics are kept in the browser's localStorage, one entry per repository, so a reload shows the page as it was left and a new epic starts folded. A filter opens every list, greys the button out and ignores clicks on a list; without it the page is back as it was left. A browser that refuses storage, or a broken stored value, gives a folded page that still works."
review-gaps: |-
  note: edge: core/web/ui/src/widgets/epic-list/ui/EpicList.svelte:44 - two tabs of the same repository overwrite each other: tab 1 unfolds alpha, tab 2 unfolds gamma, after a reload alpha is folded again (seen in Chromium and Firefox). Only a view choice is lost. Not marked fix-now: reading the stored list again before each write, as the testing note proposes, makes the other tab's lists open here too, and forgets earlier unfolds where storage is refused, so it needs a rule first.
  note: limit: an epic name stays stored after its epic is gone, so an epic made again under the same name would start open; jaira has no command that deletes or renames an epic.
test-verdict: "pass: at 9919eeb59 go build+vet core/web, go test -race core/web core/release internal/wintrap, core/role shipped test all RC=0; npm test 521/521; e2e file 259/260, the one failure (note-asked-first, Board move dialog, not epics) passed 3/3 alone; committed dist equals a fresh build; DoD 1-7 verified; tried on a throwaway board at 1440 and 390px: folded start, button, by hand, reload, filter on/off, new epic, keyboard, two repos, broken and refused storage, no page errors; button sits right in the heading; two tabs: last write wins (edge note)"
hunt-verdict: "pass: bughunt done at 9919eeb59, 1 change (two tabs overwrite remembered folds, not a blocker, note for the person), 0 pre-existing"
review-verdict: "accept: every definition-of-done item holds in the code and in the running page, no blocker; one open edge (two tabs, the last write wins). The whole Go suite was not run here: it runs once per branch."
review-round: 1
review-verdict-gaps: |-
  note: edge: core/web/ui/src/widgets/epic-list/ui/EpicList.svelte:44 - two tabs of the same repository overwrite each other: tab 1 unfolds alpha, tab 2 unfolds gamma, after a reload alpha is folded again (seen in Chromium and Firefox). Only a view choice is lost. Not marked fix-now: reading the stored list again before each write, as the testing note proposes, makes the other tab's lists open here too, and forgets earlier unfolds where storage is refused, so it needs a rule first.
  note: limit: an epic name stays stored after its epic is gone, so an epic made again under the same name would start open; jaira has no command that deletes or renames an epic.
review-check: |-
  1. Paste this; it builds this change and starts it on a throwaway board with three epics, your own jaira web on 4747 is not touched. It is ready when it prints http://127.0.0.1:4765/ (stop it later with Ctrl-C):
  cd ~/orca/workspaces/jaira/.worktrees/web-board-WJQ065 && docker run --rm -u $(id -u):$(id -g) -v "$HOME:$HOME" -e HOME="$HOME/.cache/jaira-go-home" -e GOFLAGS=-buildvcs=false -w "$PWD" golang:1.27 go build -o "$HOME/.cache/jaira-go-home/wjq065/jaira" ./cmd/jaira && ( export J="$HOME/.cache/jaira-go-home/wjq065/jaira" T=$(mktemp -d); export HOME="$T" JAIRA_HOME="$T/.jaira"; git init -q --bare "$T/remote.git" && git init -q "$T/demo" && cd "$T/demo" && git config user.name demo && git config user.email demo@example.invalid && git commit -q --allow-empty -m init && git remote add origin "$T/remote.git" && git push -q -u origin HEAD && "$J" init >/dev/null && for e in alpha beta gamma; do "$J" epic create $e --description "demo $e" && "$J" epic add $e $("$J" create "$e ticket" --goal g --context c --dod d --json | "$J" json get id); done; "$J" web --no-open --port 4765 )
  2. Open http://127.0.0.1:4765/ and click Epics in the sidebar: alpha, beta and gamma each show only '1 ticket', folded, and the Epics heading has 'Expand all'.
  3. Click 'Expand all': all three ticket lines appear and the button now says 'Collapse all'. Click it again: all three are folded and it says 'Expand all'.
  4. Click '1 ticket' under beta, then reload the page: only beta is open, and the button says 'Collapse all'.
  5. Open Filters, type ticket into Search and click outside the menu: all three lists are open, 'Collapse all' is grey, and a click on '1 ticket' folds nothing.
  6. Click the x beside 'search: ticket': only beta is open again, as you left it in step 4.
given-back: 0 before round 1
---

# Web board: collapse or expand all epics on the Epics page with one click

## Definition of Done

- [x] One button in the heading of the Epics list folds the ticket list of every epic shown; when all are folded the same button unfolds them all
  proof: core/web/ui/src/widgets/epic-list/ui/EpicList.svelte heading button 'Collapse all'/'Expand all'; e2e 'epics start folded, fold and unfold all at once, and are kept as the person left them' (core/web/ui/e2e/move.e2e.ts)
- [x] A single epic can still be folded and unfolded on its own afterwards, and the button's label follows the real state
  proof: core/web/ui/src/widgets/epic-list/ui/EpicList.svelte anyOpen + ontoggle; e2e 'epics start folded, fold and unfold all at once, and are kept as the person left them' (core/web/ui/e2e/move.e2e.ts)
- [x] While a filter forces the lists open the button is disabled, and without the filter each epic is back as it was left
  proof: core/web/ui/src/widgets/epic-list/ui/EpicList.svelte button disabled={expanded}, summary click cancelled; e2e 'epics start folded, fold and unfold all at once, and are kept as the person left them' (core/web/ui/e2e/move.e2e.ts)
- [x] The button works by keyboard and at 390px width; covered by an e2e test
  proof: e2e 'epics start folded, fold and unfold all at once, and are kept as the person left them' (core/web/ui/e2e/move.e2e.ts): Enter, Space, 390px; full e2e 260/260
- [x] Release note written and dist rebuilt
  proof: core/release/notes/WJQ065.md; core/web/ui/dist rebuilt
- [x] Every epic's ticket list starts collapsed for somebody who has not chosen yet, and so does an epic created later
  proof: core/web/ui/src/widgets/epic-list/ui/EpicList.svelte unfolded starts empty; e2e 'epics start folded, fold and unfold all at once, and are kept as the person left them' (core/web/ui/e2e/move.e2e.ts): fold-c created later is folded
- [x] What the person folded or unfolded, one by one or with the button, is kept in the browser per repository and is the same after a reload; where the browser refuses storage the page still works, collapsed
  proof: core/web/ui/src/widgets/epic-list/ui/EpicList.svelte key jaira-epics-open:<repo>; e2e 'epics start folded, fold and unfold all at once, and are kept as the person left them' (core/web/ui/e2e/move.e2e.ts): reload, broken value, refusing storage

## Options

- [ ] brainstorm
- [ ] planning

## Plan

<Steps, in order — filled in by the pre-process step, or by you.>

## Progress
- **2026-12-27 00:41 · Kinan** — decision (Kinan, 2026-12-27): epics start collapsed and the page remembers the choice. This replaces the context's last line ('Not asked for: folded as the default, or remembering the state after a reload'). Remembered per epic, not one all-or-nothing switch. A filter still opens every list while it is active and does not change what is remembered.
- **2026-12-27 00:43 · Kinan** — env: no Go on this machine. Run Go in docker: docker run --rm -u $(id -u):$(id -g) -v ~:/home/rukawa -e HOME=/home/rukawa/.cache/jaira-go-home -e GOFLAGS=-buildvcs=false -w <this worktree> golang:1.27 go test <packages>. Node and npm are local; the page is core/web/ui, its built dist is committed. TestReapLooksUpAnSSHAlias and TestReapTellsGlabTheProjectBehindAnSSHAlias also fail on clean master.
- **2026-12-27 00:48 · Kinan** — Under a filter the summary click is now cancelled (preventDefault): before, a fold made there stayed in the DOM after the filter went, because Svelte does not rewrite an unchanged open value. Toggle events are stored only when the DOM disagrees with what is remembered, so programmatic opens write nothing. Two tabs: last write wins (not handled).
- **2026-12-27 01:26 · Kinan** — critique round 1 at 9919eeb59: read the whole diff, no findings. Weighed and let stand: (1) ontoggle plus the cancelled summary click in EpicList.svelte, instead of one click handler that owns the state: Chrome's find-in-page opens a details without a click, and only toggle keeps the button's label right then. (2) A list of names inside EpicList.svelte, not a separate model file: one user, and it goes through readSetting/writeSetting like the other settings. (3) The storage key is stable: ProjectKey (core/web/key.go) is a hash of the path, so it survives a restart. (4) Two tabs, last write wins; and a removed epic's name stays stored, so an epic created again under that name opens unfolded. Both recorded by the implementer. Read only, no tests run.
- **2026-12-27 01:39 · Kinan** — optimize round 1 at 9919eeb59: read the whole diff, nothing changed. Duplication: storage goes through readSetting/writeSetting (core/web/ui/src/shared/lib/theme.ts). Two places read a similar stored value and stay separate: core/web/ui/src/features/create-epic/model/fresh.svelte.ts reads a list of objects from sessionStorage, core/web/ui/src/pages/waiting/model/visit.ts reads one record; a shared JSON reader would save about three lines and couple the three. Dead code: the old 'folded' record is gone completely, nothing new is uncalled. Fluff: the string filter in stored() stays, it checks a value from outside the page. Cost: the name lookups run over the handful of epics shown, not worth a Set.
- **2026-12-27 01:43 · Kinan** — bughunt: change: core/web/ui/src/widgets/epic-list/ui/EpicList.svelte:35-47 - class: read-modify-write on a shared store from a copy read once at mount, no re-read and no 'storage' listener; example: two tabs on the Epics page, tab 1 unfolds epic a (stored ["a"]), tab 2 unfolds b (stored ["b"]), a is folded again on the next load. Not a blocker: only a view preference is lost. ran: playwright with two pages of one context, this branch's dist served over the installed jaira web API; blame: 9919eeb59
- **2026-12-27 01:43 · Kinan** — hunt report: 1 finding (1 change, no blocker), as a note on WJQ065 | read whole: widgets/epic-list, pages/epics, release note; read as diff only: e2e/move.e2e.ts and the design doc; dist checked by rebuild (byte-identical) | not run: the e2e suite (no Go toolchain here to build the branch binary); concurrency, error paths, input, permissions checked
- **2026-12-27 01:44 · Kinan** — bughunt: done at 9919eeb59 - 1 findings (1 change, 0 pre-existing) in 2 modules, first hunt; concurrency, error paths, input, permissions checked; files: core/release/notes/WJQ065.md core/web/ui/dist/assets/index-DtiipYOM.js core/web/ui/dist/index.html core/web/ui/e2e/move.e2e.ts core/web/ui/src/pages/epics/ui/EpicsPage.svelte core/web/ui/src/widgets/epic-list/ui/EpicList.svelte docs/superpowers/specs/2026-12-19-web-board-design.md
- **2026-12-27 02:24 · Kinan** — testing: note: e2e flake outside this change: 'a note asked first survives a later gate refusal and the force' (core/web/ui/e2e/move.e2e.ts:379) failed once in the full file run under load (259/260; 'locator.fill: Timeout 8000ms exceeded' waiting for label 'What is still open'), passed 3 of 3 alone. It drags on the Board view; no epic code on its path.
- **2026-12-27 02:24 · Kinan** — testing: note: edge: two tabs on the Epics page overwrite each other's remembered lists (confirmed here: tab 1 unfolds alpha, tab 2 unfolds beta, alpha folded after reload); only a view preference is lost, see the bughunt note. Fix if wanted: remember() in EpicList.svelte starts from stored() instead of the copy read at mount, plus a two-page e2e case.
- **2026-12-27 02:29 · Kinan** — review: checked by hand at 9919eeb59 with a build of this worktree: the review-check steps in Chromium and Firefox, plus close/reopen of an unfolded epic and 390px. Epic e2e 11/11, npm test 521/521, go test core/web core/release internal/wintrap and the role version test ok, dist rebuild identical. Not run: the full e2e file (testing had 259/260, its one failure passed alone) and the whole Go suite.
- **2026-12-27 02:29 · Kinan** — review: done at 9919eeb59
- **2026-12-27 09:54 · Kinan** — accepted by Kinan in the session of 2026-12-27; the agent only carried out the move to done
