---
id: 01MB445C66SFCCYCGXWCER83JE
title: "jaira web: nach dem Bearbeiter (assignee) filtern"
status: in-progress
ready: true
creator: Sascha
assignee: Sascha
goal: "Im Web-Board laesst sich danach filtern, auf wem ein Ticket steht, getrennt vom heutigen Personenfilter."
context: "Wunsch der Person, 2026-12-30: heute trifft der Personenfilter Ersteller, Bearbeiter oder letzten Aenderer (core/web/ui/src/features/filter-tickets/model/filter.ts:155), darum sieht man nicht, was auf jemandem steht. Kleiner Fix: eigener Filterwert 'Bearbeiter' (nur assignee), der heutige Personenfilter bleibt."
definition-of-done: "Ein Filter nach Bearbeiter zeigt nur Tickets, deren assignee die gewaehlte Person ist; Test"
tags: []
blocked-by: []
related: []
commits: []
created-at: 2026-12-30T18:42:23Z
updated-at: 2026-12-30T18:49:52Z
updated-by: Sascha
worker-on: "73ae-5413-18d7-ffe3-8431 2026-12-30T18:42:37Z"
claimed-by: NVV6MG-1736040
claimed-at: 2026-12-30T18:42:51Z
executed-by: sonnet-5-6 medium
outcome-what: "jaira web has an 'Assignee' chip filter (URL ?assignee=/?not-assignee=) reading assignee only; dist rebuilt"
outcome-why: "the Person filter also matches creator and last changer, so what is on somebody could not be seen"
outcome-resolves: "DoD 1: filter + test; 2: person filter and saved links unchanged; 3: dist and note. Checked: no writes/concurrency/permissions involved; empty assignee and excluded values covered by the test"
review-summary: "Full review of 8c0248164. jaira web gets a filter 'Assignee' beside 'Person': it reads only the ticket's assignee, takes several names and 'not', lives in the address as assignee/not-assignee, and offers the assignees of the tickets on the page. 'Person' and its address key are unchanged, so saved links work. dist rebuilt, release note added, one test added."
review-gaps: |-
  note: edge: fix-now: internal/cli/web.go:109-112 (the help of jaira web) lists the filters and does not name the new assignee filter - add "an assignee" and name it among the filters that take several values
  note: edge: core/web/ui/src/features/filter-tickets/model/filter.ts:170 and :188 compare names exactly, so two casings of a name not in the people list count as two people (Person filter does the same) - fix: compare names folded in choices() and matches()
  note: limit: the assignee filter offers no value for tickets assigned to nobody
test-verdict: "pass: core/web, core/release, wintrap, role test RC=0; npm test 216/216, check no type errors; whole suite: not run yet. DoD 1-3 verified; in headless Chromium against a scratch board ?assignee=Bob, ?not-assignee=Bob, ?assignee=Nobody, ?person=Ann and picking the chip behave as named; change writes nothing, so no two-writers pass"
hunt-verdict: "pass: bughunt done at 8c0248164, 1 change (no blocker: names differing only in case are two options, as in the Person filter; note for the person), 0 pre-existing; change touches no permissions, secrets or outgoing data"
review-verdict: "accept: the three criteria are met (216/216 UI tests, npm run check clean); one fix-now edge in the help text"
review-round: 1
review-verdict-gaps: |-
  note: edge: fix-now: internal/cli/web.go:109-112 (the help of jaira web) lists the filters and does not name the new assignee filter - add "an assignee" and name it among the filters that take several values
  note: edge: core/web/ui/src/features/filter-tickets/model/filter.ts:170 and :188 compare names exactly, so two casings of a name not in the people list count as two people (Person filter does the same) - fix: compare names folded in choices() and matches()
  note: limit: the assignee filter offers no value for tickets assigned to nobody
review-check: "1. cd ~/projects/.worktrees/jaira-er83je && go run ./cmd/jaira web - the page opens in the browser  2. under 'Assignee' pick a name - only tickets assigned to that name stay, and the address shows assignee=<name>  3. click the chip - it reads 'not <name>' and exactly the other tickets show  4. remove it and pick the same name under 'Person' - tickets that name created or changed last show too"
round: 2
back-from: review
back-by: lane
back-count: 1
stop-after-fix: "true"
---

# jaira web: nach dem Bearbeiter (assignee) filtern

## Definition of Done

- [x] Ein Filter nach Bearbeiter zeigt nur Tickets, deren assignee die gewaehlte Person ist; Test
  proof: core/web/ui/src/features/filter-tickets/model/filter.test.ts: 'the assignee filter reads the assignee alone'; filter.ts matches()
- [x] Der heutige Personenfilter verhaelt sich unveraendert; gespeicherte Filter bleiben gueltig
  proof: same test (?person=Berk unchanged); URL key person untouched, existing filter.test.ts tests pass
- [x] dist gebaut; core/release/notes/<ID>.md
  proof: core/web/ui/dist rebuilt (assets/index-BJ7bc5NK.js); core/release/notes/ER83JE.md

## Options

- [ ] brainstorm
- [ ] planning

## Plan

<Steps, in order — filled in by the pre-process step, or by you.>

## Progress
- **2026-12-30 18:42 · Sascha** — Teamlead 2026-12-30: small fix. subagents on sonnet/haiku; blockers only, edges as notes; touched tests through 'heavy'; push to origin, no PR.
- **2026-12-30 18:42 · Sascha** — parent session: uds:/run/user/1001/cc-socks/2189739.sock
- **2026-12-30 18:44 · Sascha** — worked: in-progress on sonnet-5-6 medium (by jaira move)
- **2026-12-30 18:45 · Sascha** — worked: critique on sonnet-5-6 medium (by jaira move)
- **2026-12-30 18:45 · Sascha** — worked: optimize on sonnet-5-6 medium (by jaira move)
- **2026-12-30 18:46 · Sascha** — bughunt: change: core/web/ui/src/features/filter-tickets/model/filter.ts:170 and :188 - class: names compared exactly, so casings of a name not in the people list count as different people (internal/cli/web_source.go:303 only trims such a name; Person filter at :169 does the same); example: tickets assigned 'Berk' and 'berk' offer both, ?assignee=Berk shows only the first; not a blocker: both options are listed and picking both shows all; ran: node scratch script calling choices() and matches() (options [berk, Berk], shown [A])
- **2026-12-30 18:46 · Sascha** — hunt report: 1 finding (change, edge), noted on ER83JE; npm test 216/216, npm run check clean, vite rebuild identical to committed dist | read whole: filter-tickets module, ReviewPage.svelte, release note; Board.svelte and web_source.go row building read as consumers | not checked: the filter in a real browser; the ticket file name (with its title) showed up in a git diff --stat, its content was not read
- **2026-12-30 18:46 · Sascha** — bughunt: done at 8c0248164 - first hunt, 1 findings (1 change, 0 of them blockers, 0 pre-existing); concurrency, error paths, input, permissions checked; files: core/release/notes/ER83JE.md core/web/ui/dist/assets/index-BJ7bc5NK.js core/web/ui/dist/index.html core/web/ui/src/features/filter-tickets/model/filter.test.ts core/web/ui/src/features/filter-tickets/model/filter.ts core/web/ui/src/features/filter-tickets/ui/ChipSelect.svelte core/web/ui/src/features/filter-tickets/ui/FilterBar.svelte core/web/ui/src/pages/review/ui/ReviewPage.svelte
- **2026-12-30 18:47 · Sascha** — worked: testing on sonnet-5-6 medium (by jaira move)
- **2026-12-30 18:47 · Sascha** — waiting: fresh review agent (herdr tab) since 18:47
- **2026-12-30 18:49 · Sascha** — review: done at 8c0248164
- **2026-12-30 18:49 · Sascha** — review: fix-now: internal/cli/web.go:109-112 - the jaira web help lists the filters without the new assignee filter; add it there
- **2026-12-30 18:49 · Sascha** — worked: review on sonnet-5-6 medium (by jaira move)
- **2026-12-30 18:49 · Sascha** — set stop-after-fix for the fix-now round (help text only)
