---
id: 01MAHEHMA3AYESF3Y59T6XM7R2
title: "jaira schreibt den Home-Pfad der Person nicht in Tickets, sondern ~"
status: critique
ready: true
creator: Sascha
assignee: Sascha
goal: "Kein Ticket traegt den Benutzernamen eines Rechners nach aussen, weder auf seinem Ref noch in der Logbuch-Datei."
context: |-
  Was falsch ist: Agenten schreiben absolute Pfade wie /home/<name>/projects/... in Notizen, Belege und review-check. Damit steht der Benutzername im Ticket, sofort auf dem Ref und spaeter im Repo.
  Beleg: auf upstream/master nennen 121 Dateien unter .jaira einen solchen Pfad (git grep, 23.12.2026). In einem anderen Projekt hielt deshalb die Namenspruefung vor dem Push einen Pull Request auf.
  Erst bei 'jaira logbook' zu ersetzen ist zu spaet: der Ref ist mit dem Schreiben oeffentlich. Also beim Schreiben, an der einen Stelle, durch die alle Befehle gehen.
  Wunsch von Alex, 23.12.2026, ueberbracht von der Sitzung des anderen Projekts.
  Nicht Teil davon: die alten Dateien umschreiben; das braucht eine eigene Entscheidung.
definition-of-done: "Schreibt jaira ein Ticket (create, note, set, dod, move, reject), steht der Home-Pfad der Person darin als ~; Test je Befehl"
tags:
  - cli
blocked-by: []
related: []
commits: []
created-at: 2026-12-23T12:38:16Z
updated-at: 2026-12-23T12:48:58Z
updated-by: Sascha
claimed-by: NX2CFP-1528310
claimed-at: 2026-12-23T12:41:24Z
outcome-what: "Create, Mutate und die Absage auf dem Ref ersetzen das Home der Person in neu geschriebenen Zeilen durch ~, in review-check durch $HOME, wo die Shell ~ nicht aufloest; Lanes und Rollen verlangen Pfade relativ zum Repo oder mit ~/"
outcome-why: "Der Ref ist mit dem Schreiben oeffentlich, und absolute Pfade tragen den Benutzernamen"
outcome-resolves: "DoD 1-6, je mit Test. Geprueft: gleichzeitige Schreiber (laeuft unter dem Ticket-Lock), Fehlerwege (ein Fehler verhindert das Schreiben), ungewoehnliche Eingaben (Tabelle im Test), Rechte (betrifft nicht)"
---

# jaira schreibt den Home-Pfad der Person nicht in Tickets, sondern ~

## Definition of Done

- [x] Schreibt jaira ein Ticket (create, note, set, dod, move, reject), steht der Home-Pfad der Person darin als ~; Test je Befehl
  proof: core/ticket/store.go Create und Mutate rufen HideHome; internal/cli/hidehome_test.go TestEveryWritingCommandHidesTheHomeDirectory (ein Fall je Befehl)
- [x] Ersetzt wird nur ein ganzer Pfadanfang: /home/anna bleibt stehen, wenn das Home /home/ann ist; andere Homes bleiben; auch die Windows-Schreibweise; Test
  proof: core/ticket/hidehome_test.go TestHideHomeReplacesOnlyAWholePathStart
- [x] Ein altes Ticket wird durch einen neuen Schreibvorgang nicht im Ganzen umgeschrieben, nur was der Befehl schreibt; Test
  proof: core/ticket/hidehome_test.go TestAWriteLeavesWhatWasInTheTicketAlone
- [x] Ein Befehl in review-check bleibt ausfuehrbar, wenn man ihn kopiert; die Lanes und Rollen, die Pfade verlangen, zeigen ~/ oder Pfade relativ zum Repo
  proof: core/ticket/hidehome_test.go TestACommandInReviewCheckStaysRunnable (bash vor und nach der Ersetzung); core/lane/builtin/40-review.md, 15-pre-process.md, core/role/jaira/SKILL.md, jaira-role-brainstorm/SKILL.md
- [x] Release-Note in core/release/notes/<ID>.md
  proof: core/release/notes/6XM7R2.md
- [x] Auch die Absage eines Tickets, das nur auf seinem Ref liegt (refsync.Reject, geht nicht durch den Store), schreibt ~; Test
  proof: core/refsync/refsync.go Reject; internal/cli/hidehome_test.go TestARejectionOnTheRefHidesTheHomeDirectory

## Options

- [ ] brainstorm
- [ ] planning

## Plan

<Steps, in order — filled in by the pre-process step, or by you.>

## Progress
- **2026-12-23 12:41 · Sascha** — teamlead 2026-12-23: der Branch sitzt auf feat/20vjq3 (20VJQ3, signoff); kommt es zurueck, wird es nachgezogen. Die Person arbeitet an diesem Rechner: Tests mit nice -n 19 und GOMAXPROCS=4 go test -p 2, einzeln unter flock -o -w 1200 -E 75 /tmp/claude-1000/locks/heavy-tests.lock; der volle Lauf einmal am Ende.
- **2026-12-23 12:41 · Sascha** — parent session: uds:/run/user/1000/cc-socks/4072.sock
- **2026-12-23 12:44 · Sascha** — Entscheidungen vor dem Code (keine Frage an die Person offen): 1) Ersetzt wird in Store.Create und Store.Mutate, dazu in refsync.Reject: das schreibt am Store vorbei direkt auf den Ref. 2) 'Nur was der Befehl schreibt' heisst: Zeilen, die vorher nicht im Feld oder im Text standen; ein abgehakter Punkt mit altem Pfad bleibt wie er ist. 3) Ueberall ~, nur in review-check steht $HOME, wo die Shell ~ nicht aufloest (nach einem Anfuehrungszeichen, nach = oder :), sonst waere der kopierte Befehl kaputt. 4) Epics und Milestones sind nicht Teil davon.
- **2026-12-23 12:48 · Sascha** — Herausgefunden: 'jaira sync-tasks' vergleicht den Betreff der Aufgabe mit dem Titel; ohne Anpassung haette jeder Lauf ein Ticket mit Home-Pfad im Betreff neu geschrieben. Auch der Dateiname entsteht aus dem Titel und trug den Namen. Bekannte Grenzen: ein Home, das jaira nicht als das eigene kennt (Windows-Home aus WSL heraus), ein an einen Schalter geklebter Pfad (-I/home/...), der Name in einem Ordnernamen wie -home-<name>-projects; Epics und Milestones.
