---
id: 01MAY64PBSS7M7BM6VXAE38458
title: "jaira away: dem Teamlead sagen, dass man nicht am Rechner ist"
status: critique
ready: true
creator: alex
assignee: alex
goal: "Wer weg ist, bekommt keine Antworten, die niemand liest: der Teamlead arbeitet weiter, sammelt alles und legt bei der Rueckkehr eine kurze Zusammenfassung vor."
context: |-
  Wunsch von Alex am 2026-12-28: 'Нужна возможность тимлида дать понять что я не у компа и много отвечать бессмысленно.' Den Vorschlag unten hat Alex am selben Tag bestaetigt.
  Heute antwortet der Teamlead auf jede Meldung von Workern und Hintergrundlaeufen mit einem Text, auch wenn stundenlang niemand liest. Das kostet Tokens, und die wichtigen Fragen gehen unter.
  Drei Zustaende, einer fuer die Person auf dem ganzen Rechner, ueber alle Projekte:
  - am Rechner: wie heute
  - am Telefon: ein bis zwei Zeilen, keine Tabellen, Fragen nur mit Auswahl
  - weg: keine Berichte; weiterarbeiten und sammeln
  Kein automatisches Umschalten nach Stille: wer 20 Minuten nichts schreibt, liest vielleicht.
  Vorhanden: 'jaira journal' und die Summary im Web (V8EH26, RJFNYS), die Fragenliste ~/.jaira/questions, das Cockpit gibt jeder Session Kontext mit.
definition-of-done: "Ein Zustand je Person und Rechner, gueltig in allen Projekten: 'jaira away [phone] [--until <Zeit>]' und 'jaira back' setzen ihn, 'jaira away --json' liest ihn; nach --until endet er von selbst; Test"
tags:
  - cockpit
  - web
  - roles
blocked-by: []
related:
  - 01MAS2NFNPP34HNDCVZARJFNYS
  - 01MAS2NBY8CNTHKT8JSFV8EH26
  - 01MAY03HHNGAB0YECHYXDTC767
commits: []
created-at: 2026-12-28T11:21:31Z
updated-at: 2026-12-28T16:26:34Z
updated-by: alex
claimed-by: NVV6MG-1351608
claimed-at: 2026-12-28T15:57:18Z
executed-by: opus-5-6 medium
outcome-what: "jaira away [phone] and jaira back, a state per project in ~/.jaira/away.json; the cockpit tells every session, switches it and ends 'away' when the person writes; jaira web switches it for all projects; the teamlead role says how to answer in each state"
outcome-why: "Somebody who is away got answers nobody read, and the teamlead had no way to know"
outcome-resolves: "The teamlead goes on working, collects questions and gives a short summary on return; away is no consent"
review-summary: none
review-gaps: "none new in the fix of the hunt's findings; the cockpit now uses threads.ts whenOf instead of a clock of its own. From the first pass: parseUntil and parseTimeSince folded into typedTime, AwayProjects.At and ErrNoHome removed"
test-verdict: "pass: affected tests green (core/away with -race, core/shipped, core/web, internal/wintrap, TestEveryInstalledFileIsAShippedVersion, the away, journal and web tests of internal/cli, the page's 192 tests, the cockpit blocks this touches); whole suite: not run yet, left to CI. DoD 1-10 checked in the tree. Run live: away --all, writing in one project ends it there only and tells it once, the other stays away; --until runs out by itself; a damaged file and a read-only home exit 1 and are left as they were; 20 writers on 10 projects at once lose nothing. The page's switch was pressed in a headless browser."
hunt-verdict: "fail: bughunt done at c24dc8f4a, 1 change, a blocker: a second absence is told as one with the first"
round: 3
back-from: testing
back-by: lane
back-count: 2
---

# jaira away: dem Teamlead sagen, dass man nicht am Rechner ist

## Definition of Done

- [x] Der Zustand gilt je Person, Rechner und Projekt: 'jaira away [phone] [--until <Zeit>]' setzt ihn fuer dieses Projekt, mit '--all' fuer alle; 'jaira back' (auch '--all') beendet ihn, 'jaira away --json' liest ihn; nach --until endet er von selbst; Test (decision Alex 2026-12-28)
  proof: core/away/away_test.go TestTheStateIsPerProject, TestUntilEndsItByItselfAndTheAbsenceIsStillTold; internal/cli/away_test.go TestAwayIsSetReadAndEndedPerProject, TestParseUntil
- [x] Das Cockpit zeigt den Zustand seines Projekts und schaltet ihn um, auch fuer alle; das Web zeigt alle Projekte mit ihrem Zustand an einer Stelle und schaltet sie dort um, ueber --allow-host nur mit entsperrtem Geraet; Test (decision Alex 2026-12-28)
  proof: core/mod/builtin/jaira-cockpit/tests/board.test.ts 'where the person is (E38458)': the band shows it, the Overview sets it for this project and for all, /cockpit away; internal/cli/web_away_test.go TestThePageShowsAndSetsWhereThePersonIsForAllProjects, TestThroughTheProxyOnlyAnUnlockedDeviceSeesAndSetsIt; pressed once in a headless browser
- [x] Jede Session bekommt den Zustand vom Cockpit als eine Zeile Kontext; ohne Cockpit liest ihn die Teamlead-Rolle ueber den Befehl
  proof: core/mod/builtin/jaira-cockpit/tests/board.test.ts 'where the person is (E38458)': away goes to the model with every message, a session that carries a ticket hears it too; without a cockpit: jaira-teamlead SKILL.md 'When the person is away' runs jaira away --json
- [x] Die Teamlead-Rolle sagt je Zustand, wie geantwortet wird; schreibt die Person 'ich bin weg' oder 'am Telefon', setzt der Teamlead den Zustand selbst
  proof: core/role/builtin/jaira-teamlead/SKILL.md 'When the person is away': the three states, and 'Say it for them'
- [x] Schreibt die Person selbst wieder in einem Projekt, endet 'weg' nur dort, auch wenn es mit --all gesetzt war; die anderen Projekte bleiben still; Meldungen von Workern, Cockpit, Zeitplan und Hintergrundlaeufen beenden es nicht; Test (decision Alex 2026-12-28)
  proof: core/away/away_test.go TestWritingEndsAwayInOneProjectOnly, TestAnEarlierEndSurvivesBackForAll; board.test.ts 'where the person is (E38458)': 'away goes to the model with every message that is not the person's, and none of those ends it', 'the person writing ends away here'
- [x] 'weg' allein heisst nicht einverstanden und gibt kein neues Recht; was ein Ja der Person braucht, wartet in der Fragenliste, die uebrige Arbeit geht weiter. Rechte gibt nur die getrennte Vollmacht (eigenes Ticket, decision Alex 2026-12-28)
  proof: jaira-teamlead SKILL.md 'Away is no consent'; the line hooks/texts.ts isAway; nothing in the change reads the state to allow anything
- [x] Eine Mitteilung ans Telefon gibt es nur, wenn ohne die Person alles steht oder etwas kaputt ist
  proof: jaira-teamlead SKILL.md 'A notification to the phone'; jaira itself sends none
- [x] Bei der Rueckkehr kommt eine kurze Zusammenfassung: erledigt, ohne die Person entschieden, wartet auf sie
  proof: internal/cli/away_test.go TestBackTellsWhatHappenedOnce, TestBackTellsOnlyWhatFellIntoTheAbsence; hooks/texts.ts isBack; jaira-teamlead SKILL.md 'When they are back'
- [x] Nach langer Stille bietet das Cockpit den Knopf 'weg' nur an und schaltet nie selbst um
  proof: core/mod/builtin/jaira-cockpit/tests/board.test.ts 'where the person is (E38458)': 'after a long silence away is offered and never set by itself'
- [x] core/shipped/shipped.sha256 stimmt; docs/COMMANDS.md und core/release/notes/<ID>.md
  proof: scripts/shipped-history.sh --check and TestEveryInstalledFileIsAShippedVersion pass; TestEveryCommandIsDocumented passes; core/release/notes/E38458.md

## Options

- [ ] brainstorm
- [ ] planning

## Plan

<Steps, in order — filled in by the pre-process step, or by you.>

## Progress
- **2026-12-28 12:00 · alex** — Alex 2026-12-28: je Projekt statt einer fuer alle, denn ein Projekt laeuft allein, waehrend man in einem anderen noch arbeitet. Gilt statt 'ueber alle Projekte' im Kontext; '--all' bleibt fuer die Nacht.
- **2026-12-28 14:24 · alex** — parent session: uds:/run/user/1001/cc-socks/1916361.sock
- **2026-12-28 14:27 · alex** — design, no open decision left for the person: state in ~/.jaira/away.json (package core/away), key = main checkout, the project's own entry beats --all, --all clears the own ones. 'jaira away --json' alone reads, any other argument sets. 'jaira back --if-away' is what a session runs when the person writes: ends 'away', keeps 'phone' (writing is what one does on the phone). An absence stays pending until 'jaira back' told it, so --until or the web ending it does not lose the summary. A message typed in a tab that carries a ticket does not end it: Herdr types there exactly as a person does. Web: section on Overview, all projects, signed like Messages. Phone notifications are a rule of the role: jaira itself sends none.
- **2026-12-28 14:37 · alex** — CLI, state file, web endpoints and the page's panel are in, their tests green. Next: cockpit (band row, Overview row, /cockpit away|phone|back, context line, back on the person's prompt, offer after 45 min), role, docs, manifest. The Explain and Discuss chats' first line is typed by spawn.sh with a person's origin: hooks/presence.ts knows it by its words, so it does not end 'away'.
- **2026-12-28 14:46 · alex** — waiting: the whole cockpit suite and the affected Go tests (jaira queue, heavy) since 14:46
- **2026-12-28 15:14 · alex** — waiting: the whole cockpit suite (jaira queue) since 15:07
- **2026-12-28 15:17 · alex** — waiting: board.test.ts of the cockpit in 4 parts (the runner killed the one file after 600 s on the loaded machine) since 15:17
- **2026-12-28 15:57 · alex** — The row 'Where you are' stands on the Overview's Queue tab only: on Reports, Log and Workers it pushed itself before their own buttons (found by the Reports tests; the code was changed, not the tests). By the teamlead: the whole cockpit suite is left to the pull request's CI; run here are the touched blocks and the tests that timed out under load, by name, in a copy with 30 s per test instead of 5 (load 25 on 4 cores).
- **2026-12-28 15:57 · alex** — waiting: touched cockpit tests by name since 15:57
- **2026-12-28 16:03 · alex** — in-progress: all ten criteria done. Not run: about half of the cockpit's own tests outside the touched blocks and the whole suite, both left to the pull request's CI.
- **2026-12-28 16:03 · alex** — worked: in-progress on opus-5-6 medium (by jaira move)
- **2026-12-28 16:03 · alex** — critique: read whole. Let stand: a second time parser beside parseTimeSince (internal/cli/journal.go) - that one reads the past, '18:30' means the next one here; a package of its own, since CLI and web both write the file; the German chat openings in hooks/presence.ts, for spawn.sh types them with a person's origin.
- **2026-12-28 16:04 · alex** — worked: critique on opus-5-6 medium (by jaira move)
- **2026-12-28 16:09 · alex** — worked: optimize on opus-5-6 medium (by jaira move)
- **2026-12-28 16:10 · alex** — waiting: bug hunt (subagent) since 16:10
- **2026-12-28 16:12 · alex** — bughunt: change: blocker: internal/cli/away.go:217 - class: `jaira back` tells everything since the absence began and never cuts at its end (j.Since(r.From), r.To is not used), so every absence that ended before it is told - by --until, `back --all` run in another project, a switch on the web, away followed by phone - lists later entries under "You were away from X to Y", among them decisions made with the person under "Decided without you"; example: away until 07:30, a decision written with the person at 14:00, `back` at 17:00 says "away ... to 07:30 / Decided without you: 14:00 ..."; ran: jaira away --until 2s; sleep 3; jaira journal add decided "with the person, after the return"; jaira back (listed under Decided without you)
- **2026-12-28 16:12 · alex** — bughunt: change: internal/cli/away.go:128 - class: the absence is taken off the file (away.Back) before the summary is read and handed over, so any end in between loses it for good and nothing says so: the 15 s limit of personWrote (register.tsx) or the 30 s of jaira(), a killed session, a closed terminal; example: `jaira back` killed while it reads, the next one says "Nothing to tell: you were not away"; ran: timeout -s KILL 0.15 jaira back --if-away --json; jaira back. Edge: a normal run took 0.2 s on a clone of this board
- **2026-12-28 16:12 · alex** — bughunt: change: core/mod/builtin/jaira-cockpit/hooks/register.tsx:4159 - class: a time of day shown without its date although it can be on another day; also internal/cli/away.go:254 (eventLine, every line of an absence over days) and internal/cli/away.go:259-262 (the date is left out by the length of the absence, not by how long ago it was, and it is told up to 7 days later); examples: `jaira away --until 3d` reaches band and model as "away until 16:11", which reads as today (read); an absence of 23./24.12. told on 28.12. says "You were away from 21:00 to 07:30" (ran: jaira back on an away.json with those dates)
- **2026-12-28 16:12 · alex** — bughunt: change: internal/cli/away.go:156-161 - class: a repository without a board is keyed by each worktree own path, for project.Board reduces to the main checkout only where that holds a board, while the help says "All worktrees of a repository are one project" and that no board is needed; example: away in the main checkout, a session in a linked worktree reads "here" and goes on reporting; ran: git init b; git worktree add b2; (cd b; jaira away); (cd b2; jaira away --json) -> state here. With a board, also one that is not shared, it is right
- **2026-12-28 16:12 · alex** — hunt report: 4 findings, all change, 1 of them a blocker (events after the end of the absence told as part of it), as notes on E38458 | read whole: core/away, internal/cli/away.go, web_away.go, core/web/away.go, phone.go, features/set-away, presence.ts; only the changed parts and what they call: register.tsx, overview-pane.tsx, texts.ts, web.go, journal.go, root.go, cli/web.go, WaitingPage.svelte, the teamlead role, docs; not read: built dist files, shipped.sha256, most of board.test.ts | not checked: the cockpit in a running Claude Code session and the web panel in a browser or on a phone, both only read; no test suite run, that is the testing lane
- **2026-12-28 16:12 · alex** — bughunt: done at 91076334f - 4 findings (4 change, 0 pre-existing) in 8 modules, first hunt; concurrency, error paths, input, permissions checked; files: README.md core/away/away.go core/away/away_test.go core/away/main_test.go core/mod/builtin/jaira-cockpit/hooks/overview-pane.tsx core/mod/builtin/jaira-cockpit/hooks/presence.ts core/mod/builtin/jaira-cockpit/hooks/register.tsx core/mod/builtin/jaira-cockpit/hooks/texts.ts core/mod/builtin/jaira-cockpit/tests/board.test.ts core/mod/builtin/jaira-cockpit/types/index.d.ts core/release/notes/E38458.md core/role/builtin/jaira-teamlead/SKILL.md core/shipped/shipped.sha256 core/web/away.go core/web/phone.go core/web/ui/dist/assets/index-DcLWQMmw.js core/web/ui/dist/assets/index-N0UPuexR.css core/web/ui/dist/assets/index-eD06cyKf.css core/web/ui/dist/index.html core/web/ui/src/entities/phone/api/change.ts core/web/ui/src/features/set-away/api/away.ts core/web/ui/src/features/set-away/index.ts core/web/ui/src/features/set-away/model/away.test.ts core/web/ui/src/features/set-away/model/away.ts core/web/ui/src/features/set-away/model/types.ts core/web/ui/src/features/set-away/ui/AwayPanel.svelte core/web/ui/src/pages/waiting/ui/WaitingPage.svelte core/web/web.go docs/COMMANDS.md docs/PHONE.md internal/cli/away.go internal/cli/away_test.go internal/cli/journal.go internal/cli/root.go internal/cli/web.go internal/cli/web_away.go internal/cli/web_away_test.go
- **2026-12-28 16:13 · alex** — worked: testing on opus-5-6 medium (by jaira move)
- **2026-12-28 16:17 · alex** — in-progress: the hunt's four fixed. What came after the end of an absence is not told; the absence stays on file until it was printed (away.Back ends it, away.Told takes it off), so a cut-off return tells it next time - two returns at the same moment may tell it twice, which loses nothing; a time names its day when that is not today; a worktree of a repository without a board counts as its main checkout.
- **2026-12-28 16:17 · alex** — worked: in-progress on opus-5-6 medium (by jaira move)
- **2026-12-28 16:18 · alex** — worked: critique on opus-5-6 medium (by jaira move)
- **2026-12-28 16:18 · alex** — worked: optimize on opus-5-6 medium (by jaira move)
- **2026-12-28 16:18 · alex** — waiting: bug hunt round 2 (subagent) since 16:18
- **2026-12-28 16:20 · alex** — bughunt: change: blocker: core/away/away.go:107 - class: an absence that is over but not told yet is stretched over the time the person was back, so what was done or decided with them there is told under "Decided without you"/"Done"; the return now cuts at the end of the absence, but that end is thrown away. Places: turned() clears To and keeps the old From on the next away (line 107; the comment at 98-99 "nobody wrote in the project in between, or it was told" does not hold where they worked in a terminal, the TUI or the web, or wrote in a session without the cockpit; the same after away - phone - away); Set for all (line 203) compares only From, so an own entry that ended earlier is dropped for the later end of --all. Examples, all ran with the binary of this commit: jaira away --until 2s; sleep 3; jaira journal add decided "with the person"; jaira away; jaira back -> listed under Decided without you. jaira away --all; project A set to here earlier (own entry with its To written into away.json as Set leaves it, what the web does); decision in A; jaira back --all in B; jaira back in A -> the decision is listed as without the person
- **2026-12-28 16:20 · alex** — hunt report: 1 finding, change and blocker, as a note on E38458 | read only as a diff since 91076334f with the functions around it: core/away/away.go, internal/cli/away.go, register.tsx and their tests; no file new to the change, none read whole; the four findings of the first hunt no longer reproduce by reading | not checked: the cockpit in a running session and the web panel, only read; no test suite run; this hunter was shown the ticket's text and notes before the skill's rule against it was read, so the eyes were not fully fresh
- **2026-12-28 16:20 · alex** — bughunt: done at c24dc8f4a - 1 finding (1 change, 0 pre-existing) in 3 modules, follow-up hunt; concurrency, error paths, input, permissions checked; files: README.md core/away/away.go core/away/away_test.go core/away/main_test.go core/mod/builtin/jaira-cockpit/hooks/overview-pane.tsx core/mod/builtin/jaira-cockpit/hooks/presence.ts core/mod/builtin/jaira-cockpit/hooks/register.tsx core/mod/builtin/jaira-cockpit/hooks/texts.ts core/mod/builtin/jaira-cockpit/tests/board.test.ts core/mod/builtin/jaira-cockpit/types/index.d.ts core/release/notes/E38458.md core/role/builtin/jaira-teamlead/SKILL.md core/shipped/shipped.sha256 core/web/away.go core/web/phone.go core/web/ui/dist/assets/index-DcLWQMmw.js core/web/ui/dist/assets/index-N0UPuexR.css core/web/ui/dist/assets/index-eD06cyKf.css core/web/ui/dist/index.html core/web/ui/src/entities/phone/api/change.ts core/web/ui/src/features/set-away/api/away.ts core/web/ui/src/features/set-away/index.ts core/web/ui/src/features/set-away/model/away.test.ts core/web/ui/src/features/set-away/model/away.ts core/web/ui/src/features/set-away/model/types.ts core/web/ui/src/features/set-away/ui/AwayPanel.svelte core/web/ui/src/pages/waiting/ui/WaitingPage.svelte core/web/web.go docs/COMMANDS.md docs/PHONE.md internal/cli/away.go internal/cli/away_test.go internal/cli/journal.go internal/cli/root.go internal/cli/web.go internal/cli/web_away.go internal/cli/web_away_test.go
- **2026-12-28 16:21 · alex** — worked: testing on opus-5-6 medium (by jaira move)
- **2026-12-28 16:26 · alex** — in-progress: away.json keeps a list of the absences not told yet instead of one span (core/away: Untold, Absence). A second one no longer swallows the time between, whatever ended the first (TestTwoAbsencesStayTwo); 'back --all' no longer moves the earlier end of one project (TestAnEarlierEndSurvivesBackForAll). 'jaira away --json' says 'untold', 'jaira back --json' says 'away', both lists.
- **2026-12-28 16:26 · alex** — worked: in-progress on opus-5-6 medium (by jaira move)
