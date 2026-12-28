---
id: 01MAEAH2P2C4G14YB57P9Z37Y5
title: Web board drops the filter of an address that names no repository
status: done
ready: true
creator: Kinan
assignee: Kinan
goal: A link with a filter but no repository opens the first repository with that filter
context: |-
  Open #/?q=tag:ui or #/?me=1 in the web board: the page picks the first repository and the filter is gone, with no word about it.
  Where: core/web/ui/src/shared/lib/route.ts step(). It clears q and me whenever the repo changes, and going from no repo to the first one counts as a change.
  Who calls it: App.svelte corrects the address with go(fix, true) once /api/repos is answered.
  Checked with node: step(parse('#/?q=tag:ui&me=1'), {repo:'a', board:''}) gives q '' and me false.
  Found while planning 8HWPKK, which fixes the same loss for ?board= only.
  Likely fix: clear only when the old repo is not empty. Switching between two real repos must keep clearing (route.test.ts asserts that).
definition-of-done: "step() keeps q and me when the address had no repository, and still clears them between two repositories; route.test.ts covers both"
tags:
  - web
blocked-by: []
related: []
follows: 01MACRZY6JKNN0333MT38HWPKK
commits:
  - a51306f80f0e1c5550237060cfc3ad04a69c2f6d
  - 65265fbc9cd5a733804490df3fd0a66e91729dd8
  - fd20f159e9ed53bc9db4a16435c07f3dd514da66
  - 8d110e524cd6f71372b79c874c2db40b76d49bbe
  - 01e4b02111e801a370a66ed2edcadbec61937817
created-at: 2026-12-22T07:30:20Z
updated-at: 2026-12-22T14:26:20Z
updated-by: Kinan
claimed-by: DZQ75T-1165988
claimed-at: 2026-12-22T10:08:06Z
outcome-what: route.ts step() clears the filter only between two named repositories.
outcome-why: An address without a repository lost q and me when the page picked the first one.
outcome-resolves: "Filter and me are kept for an address with no repository and still dropped between two; npm test 477/477, e2e 118/118 Chromium and Firefox."
review-summary: "An address with a filter but no repository, such as #/?q=tag:ui, now keeps its filter and the Needs me switch when the page picks the first repository. Before, picking counted as a change of repository and cleared both. A change between two named repositories still clears them, also when the named one no longer exists."
review-gaps: "none"
test-verdict: "pass: 65265fbc, clean clone: go vet ok, go test -race 42 packages ok, npm test 477/477, npm run build leaves dist unchanged, e2e 118/118 Chromium and Firefox. DoD 1 verified (route.test.ts, e2e filter link). Browser probe: #/?q=tag:ui opens the first repository with the filter kept. Page only, writes nothing."
hunt-verdict: "pass: bughunt done at ebb050a7, 0 change open, 0 pre-existing"
review-verdict: "accept: the one condition sits in the one function every address change goes through; route.test.ts covers both directions and passes at ebb050a7"
review-round: 1
review-verdict-gaps: none
review-check: |-
  Setup, once for all eight tickets, in a terminal inside a checkout of this branch:
  1. mkdir -p ~/jaira-try && docker run --rm -u $(id -u):$(id -g) -v "$PWD":"$PWD" -v ~/jaira-try:/out -v ~/.cache/jaira-go:/c -e HOME=/tmp -e GOCACHE=/c/build -e GOMODCACHE=/c/mod -e GOFLAGS=-buildvcs=false -w "$PWD" golang:1.27 go build -o /out/jaira ./cmd/jaira
  2. cd ~/jaira-try && export JAIRA_HOME=~/jaira-try/home && for r in one two; do git init -q --bare $r.git; git clone -q $r.git $r; (cd $r && ../jaira init </dev/null); done
  3. ./jaira web --port 4800   -> the browser opens a board with the repositories one and two. Nothing here touches your real boards.
  Then:
  4. In repository one create two tickets and give one of them the tag ui.
  5. Open http://127.0.0.1:4800/#/?q=tag:ui in a new tab -> repository one opens, the filter box holds tag:ui and only the tagged ticket shows.
  6. Choose repository two in the sidebar -> the filter box is empty.
---

# Web board drops the filter of an address that names no repository

## Definition of Done

- [x] step() keeps q and me when the address had no repository, and still clears them between two repositories; route.test.ts covers both
  proof: core/web/ui/src/shared/lib/route.test.ts: 'an address without a repository keeps its filter...', 'another repo drops the filter...'; e2e 'a link with a filter and no repository opens the first one with that filter'

## Options

- [ ] brainstorm
- [x] planning

## Plan

<Steps, in order — filled in by the pre-process step, or by you.>

- [x] core/web/ui/src/shared/lib/route.test.ts: add a test "an address without a repository keeps its filter when the first one is picked": step(parse("#/?q=tag:ui&me=1"), { repo: "a", board: "" }) keeps q "tag:ui" and me true; the same with a ticket in the address keeps the ticket; step(parse("#/z?q=tag:ui&me=1"), { repo: "a", board: "" }) gives q "" and me false (a named repository that is gone is a change between two). Run npm test: the first part fails. Leave the existing test "another repo drops the filter" as it is.
- [x] core/web/ui/src/shared/lib/route.ts, step(): cleared applies only when cur.repo is not empty: cur.repo && next.repo !== undefined && next.repo !== cur.repo ? { q: "", me: false } : {}. Extend the comment: an address that named no repository keeps its filter when one is picked. App.svelte and app/model/route.svelte.ts do not change.
- [x] core/web/ui/e2e/move.e2e.ts, near the test "a click anywhere on a card opens it": add "a link with a filter and no repository opens the first one with that filter": two tickets, one tagged with jaira tag; page.goto(`${url}#/?q=tag:<name>`) and page.reload(); wait until the address names the repository; the address still holds q=, the tagged card shows and the other one does not.
- [x] Write core/release/notes/9Z37Y5.md, one line: - Share a web board link with a filter and no repository in it (#/?q=tag:ui or #/?me=1) as it is: it now opens the first repository with that filter instead of dropping it.
- [x] Run npm test and npm run build in core/web/ui, build the Go binary with the new dist, run npm run e2e in Chromium and Firefox; commit sources, dist, tests, note and ticket file as fix(9Z37Y5).

## Progress
- **2026-12-22 10:23 · Kinan** — Planned as one more condition in step(). Run in a throwaway clone with node: "" to "a" keeps q and me, "z" to "a" still clears them, the 8 existing route tests pass. The address is corrected by the effect in App.svelte with go(fix, true), which replaces the history entry, so Back does not lead to the address without a repository. ?repo=a in the search with a filter in the hash was never affected: parse() reads the repository first. An address that names a removed repository keeps losing its filter, on purpose: that filter was written for another board.
- **2026-12-22 12:39 · Kinan** — critique at ab54c23f, whole diff read, no finding. The one condition sits in step(), which every address change goes through; two named repositories still clear the filter, a removed one included, and route.test.ts asserts both.
- **2026-12-22 13:01 · Kinan** — hunt report: 0 findings | read whole: route.ts | not checked: test files, e2e, spec doc and release notes not read; no browser run, UI timing findings are by reading
- **2026-12-22 13:01 · Kinan** — bughunt: done at 65265fbc - 0 findings, first hunt; concurrency, error paths, input, permissions checked; files: core/web/ui/src/shared/lib/route.ts
- **2026-12-22 13:21 · Kinan** — bughunt: done at 14c52ae4 - 0 findings, follow-up hunt: no change of this ticket's own since 65265fbc, nothing read; files: core/web/ui/src/shared/lib/route.ts
- **2026-12-22 13:52 · Kinan** — bughunt: done at ebb050a7 - 0 findings, follow-up hunt: no change of this ticket's own since 14c52ae4, nothing read; files: core/web/ui/src/shared/lib/route.ts
- **2026-12-22 13:59 · Kinan** — review: done at ebb050a7
- **2026-12-22 14:18 · Kinan** — report: a filter in an address without a repository is kept; head ebb050a7 on umbrella a61456ca | signoff, context 271k of 1000k, cache warm 60 min after the last answer | nothing
- **2026-12-22 14:26 · Kinan** — accepted by Kinan in the teamlead session on 2026-12-22 ("accept all tickets that are in signoff"); moved to done with --force on that word
