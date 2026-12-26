---
id: 01MAJCAWX27Y0W23HEMTRWTD9G
title: "Das Log im Cockpit laesst sich nach Art filtern: neu angelegt oder zurueckgelegt"
status: done
ready: true
creator: Sascha
assignee: Sascha
goal: "Im Log waehlt man mit einem Druck nur die neu angelegten oder nur die zurueckgelegten Tickets, oder laesst eine Art weg."
context: |-
  Im Overview des Cockpits, Reiter Log, stehen neu angelegte Tickets (🆕) und zurueckgelegte (🔙) durcheinander in einer Liste. Eine Person am 2026-12-23: das verwirrt, sie moechte die Arten einzeln waehlen oder ausschalten.
  Es gibt schon zwei Filterzeilen, Personen und Lanes: filterRow in core/mod/builtin/jaira-cockpit/hooks/overview-pane.tsx, Filter, cycled und passes in overview.ts. Ein Druck waehlt, der naechste laesst weg, der dritte setzt zurueck.
  Die Arten stehen in Event['kind']: created und parked.
definition-of-done: "Eine dritte Filterzeile im Log zeigt beide Arten mit Zeichen und Wort und verhaelt sich wie die Zeilen fuer Personen und Lanes (waehlen, weglassen, zuruecksetzen)"
tags:
  - cockpit
blocked-by: []
related: []
commits:
  - 31a6c6c860714bee7a6d68685038ce60676d54f5
  - 4e707bfd7cebc21bfff60c8fe9287416f9812a41
  - ddbc14a085eb1077aa714c8484d0fa6028f4eb05
  - a85913c763d161c40f0ed065b5966d845cc62dd9
  - fa6aa4fc212e678163c9ddf4a15c71f6a57733f9
  - 82653155270b9b751a25485c6939d807e77052aa
  - 0e594c371aeac541e027b0fcb179d968cc382285
created-at: 2026-12-23T21:18:53Z
updated-at: 2026-12-23T22:31:00Z
updated-by: Sascha
claimed-by: NX2CFP-3083418
claimed-at: 2026-12-23T21:19:18Z
outcome-what: "Third filter row in the Overview's Log: created / put back, with sign and word, own session state (overviewKindsFilter)"
outcome-why: Created and put-back tickets stood mixed in one list
outcome-resolves: "One press shows only one kind, the next leaves it out, the third resets; holds together with people and lanes. Checked: concurrency (atom update functions as in the other rows), error paths (none new), unusual input (no event of a kind: empty day drops, 'none' shown), permissions (none)"
review-summary: "The Log tab of the cockpit's Overview has a third row of buttons under people and lanes: All, '🆕 created', '🔙 put back'. One press on a kind shows only that kind, a second leaves it out (✕), a third switches it off again; All clears this row only. A line shows only when it passes all three rows, and a day without lines disappears. The row is drawn by the existing filterRow and uses the existing cycled/passes; filterRow only gained an optional function for the button's words. The choice is kept while the session runs, also after closing the pane. README, release note, type declaration and shipped manifest go along."
review-gaps: "note: limit: both kind buttons are always there, also when the last seven days hold no line of that kind; the people and lane rows only show values that occur. Said so in the code and in the ticket's notes."
test-verdict: "pass: cockpit tests 1224 pass 0 fail (six parallel parts), go build, vet, go test core/mod core/shipped core/release RC=0; full Go suite left to CI as the teamlead said. DoD 1-4 verified in the tree. Behaviour exercised on the mounted pane: each kind chosen, left out, reset; with lane and person; empty result shows none; choice outlives closing. The change writes no file, only session atoms through the same update as the other rows, so no failure path or parallel writer of its own."
hunt-verdict: "pass: bughunt done at 4e707bfd7, 0 change, 0 pre-existing"
review-verdict: "accept: all four criteria are met, no defects found; cockpit tests 1224 pass, 0 fail, Go tests of core/mod, core/shipped, core/release and the shipped manifest check are green. Not looked at in a real terminal."
review-round: 1
review-verdict-gaps: "note: limit: both kind buttons are always there, also when the last seven days hold no line of that kind; the people and lane rows only show values that occur. Said so in the code and in the ticket's notes."
review-check: |-
  1. In a terminal: cd ~/projects/.worktrees/jaira-rwtd9g
  2. Start: claude --plugin-dir core/mod/builtin/jaira-cockpit
  3. Press Overview in the band above the input, then the tab Log. You see three rows of buttons; the third reads All, 🆕 created, 🔙 put back, with All lit.
  4. Press 🔙 put back. Only lines starting with 🔙 stay, and days without such a line are gone (no such line in the last seven days: it says none).
  5. Press the same button again. It reads ✕ 🔙 put back, and only 🆕 lines are left.
  6. Press it a third time. All is lit again and every line is back.
  7. Press 🆕 created and then a name in the first row. Only the tickets that person created are left.
  8. Press All in the third row. The name stays chosen, and both kinds of that person are shown.
---

# Das Log im Cockpit laesst sich nach Art filtern: neu angelegt oder zurueckgelegt

## Definition of Done

- [x] Eine dritte Filterzeile im Log zeigt beide Arten mit Zeichen und Wort und verhaelt sich wie die Zeilen fuer Personen und Lanes (waehlen, weglassen, zuruecksetzen)
  proof: overview-pane.tsx filterRow('kinds', ...); board.test.ts 'the Log filters by kind, created or put back'
- [x] Alle drei Zeilen gelten zusammen; ein Tag ohne Zeile faellt weg
  proof: overview-pane.tsx chosen(); board.test.ts 'the Log filters by kind, created or put back' (all three rows, day count)
- [x] Die vorhandene filterRow wird benutzt, keine zweite Filterlogik
  proof: overview-pane.tsx: third filterRow call, passes and cycled reused; filterRow only gained say() for the chip's words
- [x] Release-Note unter core/release/notes/<ID>.md
  proof: core/release/notes/RWTD9G.md

## Options

- [ ] brainstorm
- [ ] planning

## Plan

<Steps, in order — filled in by the pre-process step, or by you.>

## Progress
- **2026-12-23 21:19 · Sascha** — teamlead 2026-12-23: der Branch geht von feat/2qx7ew ab, denn 2QX7EW aendert dieselben Dateien und ist fast fertig; vor signoff den letzten Stand von feat/2qx7ew hineinnehmen. Sehr kleine Aenderung: nur die Zeile, ihr Zustand und Tests. Die Jagd laeuft nach dem letzten Code-Commit und nur ueber diesen Diff. Danach scripts/shipped-history.sh --write und normal pushen. Kein voller Go-Lauf noetig, wenn nur Cockpit-Dateien geaendert sind: Cockpit-Tests und go test ./core/mod/... ./core/shipped/... reichen, die CI macht den Rest.
- **2026-12-23 21:19 · Sascha** — parent session: uds:/run/user/1000/cc-socks/4072.sock
- **2026-12-23 21:23 · Sascha** — in-progress: beide Arten haben immer ihren Knopf, auch ohne Zeile dieser Art (es gibt nur zwei). Cockpit-Tests 1224 pass, 0 fail (vorher 1223).
- **2026-12-23 21:25 · Sascha** — waiting: bug hunt (subagent) since 22:25
- **2026-12-23 21:27 · Sascha** — hunt report: 0 findings | read whole: hooks/overview.ts, hooks/overview-pane.tsx, types/index.d.ts, the release note; read only in part: hooks/register.tsx (overview atoms, pane opening, tabs, render and close hooks), tests/board.test.ts (the overview's Log tests), README.md (the diff) | not checked: the rest of register.tsx and board.test.ts, and the look in a real terminal; the hunter had seen the full ticket, its notes included, before starting. ran: claude plugin test . (1224 pass, 0 fail), go test ./core/mod/... ./core/shipped/... ./core/release/... (ok)
- **2026-12-23 21:27 · Sascha** — bughunt: done at 4e707bfd7 - 0 findings in 7 files (4 read whole, 3 in part: register.tsx, board.test.ts, README.md), first hunt; concurrency, error paths, input, permissions checked on the paths of the change; files: core/mod/builtin/jaira-cockpit/hooks/overview.ts core/mod/builtin/jaira-cockpit/hooks/overview-pane.tsx core/mod/builtin/jaira-cockpit/types/index.d.ts core/release/notes/RWTD9G.md
- **2026-12-23 21:28 · Sascha** — waiting: review (fresh agent, own tab) since 22:28
- **2026-12-23 21:32 · Sascha** — review: done at ddbc14a08
- **2026-12-23 21:33 · Sascha** — Accepted from signoff: angenommen:
- note: limit: both kind buttons are always there, also when the last seven days hold no line of that kind; the people and lane rows only show values that occur. Said so in the code and in the ticket's notes.
- **2026-12-23 21:33 · Sascha** — cockpit: accepted by the person, signoff -> done
- **2026-12-23 21:34 · Sascha** — report: third filter row in the Log (created / put back); origin/feat/2qx7ew taken in at 33e0d97db, manifest rewritten, pushed fa6aa4fc2, cockpit tests 1228 pass | done (accepted by the person in the cockpit 21:33), context 130k of 1000k, cache warm 60 min | open: 2QX7EW is still in testing, a later commit there has to be taken in again; not looked at in a real terminal by an agent
