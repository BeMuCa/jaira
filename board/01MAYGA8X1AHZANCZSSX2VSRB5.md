---
id: 01MAYGA8X1AHZANCZSSX2VSRB5
title: Ein Blocker auf einer anderen Tafel wird nach den falschen Lanes beurteilt
status: done
ready: true
creator: alex
goal: "Ob ein Blocker fertig ist, entscheiden die Lanes der Tafel, auf der er selbst laeuft."
context: |-
  Ein fertiger Blocker auf einer anderen Tafel blockiert weiter, und ein offener kann als fertig gelten.
  Beispiel: Tafel docs hat die Lanes proof und published (terminal). Ein docs-Ticket wartet auf ein Ticket der Tafel default, das in done steht. jaira antwortet: blocked by ... in "done", not a terminal lane.
  Umgekehrt: steht der Blocker in einer Lane, deren Name nur auf der Tafel des wartenden Tickets terminal ist, gilt er als fertig.
  Ursache: core/link/link.go terminal() und core/gate/gate.go (Schleife ueber blocked-by, Rueckfall auf env.Lanes) fragen nur einen Lane-Satz, den der Tafel des wartenden Tickets.
  Betroffen sind CLI (internal/cli/root.go loadBoardEnv, internal/cli/links.go) und TUI (internal/tui/model.go gateEnvFor).
  In der TUI mit einem Test nachgestellt am 2026-12-28 (Bughunt zu N3KZX0); in der CLI nur gelesen, nicht ausgefuehrt.
definition-of-done: "Fertig ist ein Blocker, wenn seine Lane auf seiner eigenen Tafel terminal ist; ein Test prueft beide Richtungen (fertig dort und hier unbekannt; offen dort und hier terminal) fuer link.Index und fuer das Gate"
tags:
  - gates
blocked-by: []
related: []
follows: 01MAYB1SDNTZBVFW6K92N3KZX0
commits:
  - 009126785360b3e83790e1f8eadce398080e37b3
  - 3f6cda5ee70989de285646c6e182c5fc871f7a7b
created-at: 2026-12-28T14:19:20Z
updated-at: 2026-12-30T03:04:01Z
updated-by: Sascha
assignee: Sascha
assigned-by: Sascha
claimed-by: NVV6MG-3272018
claimed-at: 2026-12-30T01:14:24Z
outcome-what: "link.Index judges every ticket by its own board's lanes; the gate takes that answer as final; the TUI's per-board index rebuild is gone"
outcome-why: "blockers on another board were judged by the waiting ticket's lanes"
outcome-resolves: "a blocker is finished exactly when its lane is terminal on its own board, in CLI, TUI, web and epic counts"
executed-by: sonnet-5-6 medium
review-summary: "Every ticket is now judged done or open by the lanes of the board it runs on. link.Index loads that board's lanes itself; the gate takes its 'not done' as final instead of asking the waiting ticket's lanes again; the TUI no longer rebuilds the index per board. So CLI, TUI, web and epic counts agree for blockers across boards. A board that cannot be loaded here counts as not done. New test covers both directions for index and gate. Full review, not a delta."
review-gaps: |-
  note: edge: a blocker whose board cannot be loaded here is refused with "is in \"done\", not a terminal lane" instead of naming the missing board (core/gate/gate.go:1104); fix: name the blocker's board in that message
  note: elsewhere: jaira tasks and jaira tags judge done by the asking board's lanes (internal/cli/sync.go:486, internal/cli/tags.go:133), there before this change, ticket HXESAA
test-verdict: "pass: core/gate, core/link, core/epic, internal/tui, internal/wintrap, core/role shipped-files test and internal/cli -run 'Block|Link|Board|Epic|Actionable' green, go vet core+tui rc=0; new test fails in all 4 cases without the fix; scratch board: open blocker on default blocks a docs ticket, done blocker clears it, unknown ids exit 5/3; change writes nothing, so no two-writer pass; whole suite: not run yet"
hunt-verdict: "pass: bughunt done at 009126785, 1 change (no blocker, edge note on refusal text), 1 pre-existing filed as HXESAA"
review-verdict: "accept: DoD 1 is met and no blocker found; gate, link, epic, wintrap and the role version test pass here, internal/tui passed in the testing lane at this commit; the whole suite waits for the batch PR"
review-round: 1
review-check: |-
  1. cd ~/projects/.worktrees/jaira-2vsrb5 && go build -o /tmp/j2v ./cmd/jaira && export JAIRA_HOME=/tmp/t2v-home && rm -rf /tmp/t2v && git init -q /tmp/t2v && cd /tmp/t2v && /tmp/j2v init && /tmp/j2v boards create docs --description docs && printf -- "---\nid: published\nterminal: true\n---\n" > .jaira/boards/docs/lanes/published.md  (ends without an error)
  2. /tmp/j2v create blocker --board docs --goal g --context c --dod d --assignee me  (prints a handle, call it A)
  3. /tmp/j2v create waiter --goal g --context c --dod d --assignee me  (prints a handle, call it B)
  4. /tmp/j2v set B blocked-by=A && /tmp/j2v list --actionable  (says: No tickets match)
  5. sed -i "s/^status: .*/status: published/" .jaira/tickets/*-blocker.md  (no output)
  6. /tmp/j2v list --actionable  (waiter is listed: published ends the docs board)
review-verdict-gaps: |-
  note: edge: a blocker whose board cannot be loaded here is refused with "is in \"done\", not a terminal lane" instead of naming the missing board (core/gate/gate.go:1104); fix: name the blocker's board in that message
  note: elsewhere: jaira tasks and jaira tags judge done by the asking board's lanes (internal/cli/sync.go:486, internal/cli/tags.go:133), there before this change, ticket HXESAA
given-back: 0 before round 1
---

# Ein Blocker auf einer anderen Tafel wird nach den falschen Lanes beurteilt

## Definition of Done

- [x] Fertig ist ein Blocker, wenn seine Lane auf seiner eigenen Tafel terminal ist; ein Test prueft beide Richtungen (fertig dort und hier unbekannt; offen dort und hier terminal) fuer link.Index und fuer das Gate
  proof: core/gate/otherboard_test.go TestBlockerIsJudgedByItsOwnBoard; core/link/link.go terminal()

## Options

- [ ] brainstorm
- [ ] planning

## Plan

<Steps, in order — filled in by the pre-process step, or by you.>

## Progress
- **2026-12-30 00:38 · Sascha** — Teamlead 2026-12-30 (Alex away, usage limit short): Subagents on sonnet, mechanical ones on haiku. Correct blockers only, edges become notes. Only touched tests, through 'heavy'; the whole suite runs once in the batch PR. Push your branch to origin, open no PR.
- **2026-12-30 00:39 · Sascha** — parent session: uds:/run/user/1001/cc-socks/2189739.sock
- **2026-12-30 00:51 · Sascha** — in-progress: link.Build reads each ticket's board lanes itself (lanes arg only without a store); the gate takes Satisfied's no as final, so no new Env field. New test failed in all 4 cases without the fix.
- **2026-12-30 00:51 · Sascha** — worked: in-progress on sonnet-5-6 medium (by jaira move)
- **2026-12-30 00:51 · Sascha** — critique: nothing. Let stand: link.Build keeps its lanes parameter though only a store-less index reads it (documented at Build; dropping it churns ~20 callers/tests). The index now loads lanes once per build on first blocker asked - same Load the caller already did.
- **2026-12-30 00:51 · Sascha** — worked: critique on sonnet-5-6 medium (by jaira move)
- **2026-12-30 00:51 · Sascha** — worked: optimize on sonnet-5-6 medium (by jaira move)
- **2026-12-30 01:02 · Sascha** — waiting: queued build for the function pass and the bug hunter (sonnet subagent) since 01:02
- **2026-12-30 01:05 · Sascha** — bughunt: change: core/gate/gate.go:1104-1107 - class: the refusal for a blocker whose board this clone cannot load says its lane is not terminal, not that the board is missing (same text in list/next waiting_on); example: blocker with board: ghost and status: done gives: blocked by GY441T (dep) which is in "done", not a terminal lane. Likely trigger (read, not run): a blocker on a ref whose board lane files exist only on another branch. Refusing itself looks intended, only the text misleads; not a blocker; ran: scratch repo, jaira move <waiter> --to pre-process --dry-run
- **2026-12-30 01:05 · Sascha** — bughunt: pre-existing: internal/cli/sync.go:486 - class: done or open judged by the lanes of the board asking instead of the ticket board, also internal/cli/tags.go:223 via countTags (tags.go:133); example: a ticket in the terminal lane "published" of board docs is listed by jaira tasks as pending and counted by jaira tags as open; blame: 8081e7daf3 and a208d43b62 (both before the ticket); ran: scratch repo with a second board, jaira tasks and jaira tags
- **2026-12-30 01:05 · Sascha** — hunt report: 2 findings (1 change edge, 1 pre-existing), both as notes on 2VSRB5 | read whole: core/link/link.go, core/gate/gate.go and create.go, core/gate/otherboard_test.go, internal/tui/model.go, the release note; of the other packages only the callers of the changed code | not checked: a ref-only blocker against a real remote (read only); the board web page was not driven; tests of core/gate, core/link, core/epic, internal/tui pass, internal/cli not run by me. Seen besides the code: the ticket file name in git show --stat and the commit subject in the session start status
- **2026-12-30 01:05 · Sascha** — bughunt: done at 009126785 - first hunt, 2 findings (1 change, 0 of them blockers, 1 pre-existing); concurrency, error paths, input, permissions checked; files: core/gate/gate.go core/gate/otherboard_test.go core/link/link.go core/release/notes/2VSRB5.md internal/tui/model.go
- **2026-12-30 01:06 · Sascha** — testing: note: edge: refusal text for a blocker on a board this clone cannot load says 'not a terminal lane' instead of naming the missing board; board: ghost, status done; fix: in core/gate/gate.go name the board when it cannot be loaded. Pre-existing hunt finding (tasks/tags) filed as HXESAA.
- **2026-12-30 01:13 · Sascha** — worked: testing on sonnet-5-6 medium (by jaira move)
- **2026-12-30 01:13 · Sascha** — waiting: fresh review agent (run-lane review) since 01:13
- **2026-12-30 01:29 · Sascha** — review: the bughunt/testing edge (refusal text for an unloadable board) stays a plain edge, not fix-now: teamlead note of 2026-12-30 says edges become notes, only blockers are corrected.
- **2026-12-30 01:29 · Sascha** — review: done at 009126785
- **2026-12-30 01:29 · Sascha** — worked: review on sonnet-5-6 medium (by jaira move)
- **2026-12-30 01:31 · Sascha** — report: a blocker is finished by the lanes of its own board (link.Index + gate), pushed as 009126785 | signoff, context 151k of 1000k, cache warm 60 min | whole suite: not run yet (batch PR); no acceptance page made; 2 review notes (refusal text for an unloadable board; tasks/tags -> HXESAA); J7XP5R's wrong counts should be fixed by this too
- **2026-12-30 01:31 · Sascha** — Accepted from signoff: Alex 2026-12-29 'можешь все принять'. Done by the teamlead with --force; batch 2.
