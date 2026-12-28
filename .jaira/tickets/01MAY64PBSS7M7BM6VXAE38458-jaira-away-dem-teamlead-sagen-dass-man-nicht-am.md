---
id: 01MAY64PBSS7M7BM6VXAE38458
title: "jaira away: dem Teamlead sagen, dass man nicht am Rechner ist"
status: testing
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
updated-at: 2026-12-28T16:09:08Z
updated-by: alex
claimed-by: NVV6MG-1351608
claimed-at: 2026-12-28T15:57:18Z
executed-by: opus-5-6 medium
outcome-what: "jaira away [phone] and jaira back, a state per project in ~/.jaira/away.json; the cockpit tells every session, switches it and ends 'away' when the person writes; jaira web switches it for all projects; the teamlead role says how to answer in each state"
outcome-why: "Somebody who is away got answers nobody read, and the teamlead had no way to know"
outcome-resolves: "The teamlead goes on working, collects questions and gives a short summary on return; away is no consent"
review-summary: none
review-gaps: "folded parseUntil and parseTimeSince (internal/cli/journal.go) into typedTime; removed AwayProjects.At, which nobody read, and the exported ErrNoHome of core/away; left the German chat openings in hooks/presence.ts, which copy the first words of spawn.sh's prompts"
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
  proof: core/away/away_test.go TestWritingEndsAwayInOneProjectOnly; core/mod/builtin/jaira-cockpit/tests/board.test.ts 'where the person is (E38458)': 'away goes to the model with every message that is not the person's, and none of those ends it', 'the person writing ends away here'
- [x] 'weg' allein heisst nicht einverstanden und gibt kein neues Recht; was ein Ja der Person braucht, wartet in der Fragenliste, die uebrige Arbeit geht weiter. Rechte gibt nur die getrennte Vollmacht (eigenes Ticket, decision Alex 2026-12-28)
  proof: jaira-teamlead SKILL.md 'Away is no consent'; the line hooks/texts.ts isAway; nothing in the change reads the state to allow anything
- [x] Eine Mitteilung ans Telefon gibt es nur, wenn ohne die Person alles steht oder etwas kaputt ist
  proof: jaira-teamlead SKILL.md 'A notification to the phone'; jaira itself sends none
- [x] Bei der Rueckkehr kommt eine kurze Zusammenfassung: erledigt, ohne die Person entschieden, wartet auf sie
  proof: internal/cli/away_test.go TestBackTellsWhatHappenedOnce; hooks/texts.ts isBack; jaira-teamlead SKILL.md 'When they are back'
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
