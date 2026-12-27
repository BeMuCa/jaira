---
id: 01MATF155BMN74M2XD7NWJQ065
title: "Web board: collapse or expand all epics on the Epics page with one click"
status: critique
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
commits: []
created-at: 2026-12-27T00:39:55Z
updated-at: 2026-12-27T01:25:06.001Z
updated-by: Kinan
claimed-by: DZQ75T-3999245
claimed-at: 2026-12-27T00:43:27Z
outcome-what: "Epics page: ticket lists start folded; a Collapse all / Expand all button in the Epics heading; unfolded epics are kept in localStorage per repository (jaira-epics-open:<repo>). Under a filter the button is disabled and a summary click does nothing. Existing e2e tests unfold first. Spec, release note and dist updated."
outcome-why: With many epics the page got very long and each list had to be folded by hand; Kinan decided epics start folded and the choice is remembered.
outcome-resolves: "One button folds/unfolds every shown epic and follows single folds; filter disables it and leaves the remembered state; works by keyboard and at 390px; new and later epics start folded; a refusing browser still works. Checked: two tabs (last write wins, not handled), broken or refused storage, unbounded stale names of removed epics (harmless unless the same name is created again, then it opens). Tests: e2e 260/260, npm test 521/521, go test internal/wintrap core/web core/release and the role version test ok. Not run: Firefox e2e."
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
