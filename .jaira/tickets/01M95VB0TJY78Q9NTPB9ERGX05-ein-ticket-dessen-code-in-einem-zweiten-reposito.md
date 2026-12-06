---
id: 01M95VB0TJY78Q9NTPB9ERGX05
title: "Ein Ticket, dessen Code in einem zweiten Repository liegt, kommt ohne Handarbeit nach done"
status: in-progress
ready: true
creator: Sascha
assignee: Sascha
goal: "Commits, die in einem anderen Git-Repository als dem des Boards liegen, zaehlen fuer die Lane done; die Abnahme im Cockpit geht ohne 'jaira set <id> commits=' von Hand durch."
context: |-
  Heute: 'jaira move <id> --to done' (auch der Accept-Knopf im Cockpit) lehnt ab mit 'requires the commits that carry this change, and git has none', wenn der Code des Tickets in einem anderen Repository liegt als das Board.
  Grund: core/gate/gate.go (RequiresCommits, um Zeile 378) fragt nur DeriveCommits, und das sucht nur im Repository des Boards. Die Commits im zweiten Repository nennen die ID, aber dieses git sieht sie nicht.
  Die Meldung raet 'Commit the change with the ticket file alongside it' - im zweiten Repository gibt es keine Ticketdatei, der Rat fuehrt ins Leere.
  Ausloeser 06.12.: ein Ticket mit 15 Commits in einem eigenen Repository ohne Remote. Der Worker hat 'jaira set <id> commits=<15 shas>' von Hand gesetzt, erst dann ging die Abnahme.
  Arbeit ueber mehrere Repositories ist haeufig (Alex 06.12.), das ist kein Einzelfall.
  Vorschlag aus der anderen Session: Ticketfeld 'repo=<pfad>'. Offen: ein Pfad ist maschinenlokal und gehoert eigentlich nicht ins geteilte Ticket. Alternativen: Eintrag '<repo-name>@<sha>' in commits, oder die Ablehnung erkennt den Fall und nennt '--commits'.
definition-of-done: "Ein Ticket, dessen Commits nur in einem zweiten Repository liegen, erreicht done ohne 'jaira set commits=' von Hand; ein Test baut den Fall"
tags:
  - gates
  - cockpit
blocked-by: []
related: []
commits: []
created-at: 2026-12-06T14:15:16Z
updated-at: 2026-12-06T14:31:20Z
updated-by: Sascha
claimed-by: NX2CFP-55639
claimed-at: 2026-12-06T14:20:40Z
outcome-what: "Neuer Flag 'jaira move <id> --commits-from <dir>': sucht im zweiten Repository Commits, die das Ticket nennen, und schreibt sie als '<repo>@<sha>' in commits; die done-Ablehnung nennt den Weg; Repo.Diff zeigt solche Eintraege als 'in repository <name>'. Plan-Pruefung greift zusaetzlich beim Agenten-Move in requires-human-exit-Lanes (signoff)."
outcome-why: "Code in einem zweiten Repository blockierte die Abnahme, bis jemand shas von Hand setzte; offene Plan-Schritte fielen erst der Person beim Accept auf."
outcome-resolves: DoD1 Test TestMoveToDoneWithCommitsFromASecondRepository; DoD2 gate.go Meldung; DoD3 go test gruen + Notiz; DoD4 TestUnfinishedPlanRefusedBeforeThePersonsLane
review-summary: "core/gitrepo/foreign.go commonDir() is a second copy of core/ticket/store.go commonGitDir (same git question, same purpose); export that one as ticket.CommonGitDir and call it from name() and sameRepository()"
round: 2
back-from: critique
back-by: lane
back-count: 1
---

# Ein Ticket, dessen Code in einem zweiten Repository liegt, kommt ohne Handarbeit nach done

## Definition of Done

- [x] Ein Ticket, dessen Commits nur in einem zweiten Repository liegen, erreicht done ohne 'jaira set commits=' von Hand; ein Test baut den Fall
  proof: internal/cli/commitsfrom_test.go TestMoveToDoneWithCommitsFromASecondRepository; core/gitrepo/foreign.go CommitsElsewhere
- [x] Findet jaira wirklich keine Commits, nennt die Ablehnung in einer Zeile auch den Weg fuer Code in einem anderen Repository
  proof: core/gate/gate.go:420 refusal names --commits-from; asserted in TestMoveToDoneWithCommitsFromASecondRepository
- [x] go test ./... gruen; Release-Notiz unter core/release/notes/<ID>.md
  proof: go test ./... exit 0; core/release/notes/ERGX05.md
- [x] Die Plan-Pruefung der Terminal-Lane (core/gate/gate.go ~496) greift auch beim Move nach signoff/human, damit der Worker die Ablehnung bekommt und nicht die Person bei der Abnahme; Fehlerklasse: Gate-Pruefungen, die nur an der Terminal-Lane stehen, aber vor der Personen-Lane fallen muessten - Klasse getestet, Geschwister-Gates gegrept
  proof: core/gate/gate.go plan check (target.Terminal || RequiresHumanExit && !RequiresQuestion); core/gate/plan_test.go TestUnfinishedPlanRefusedBeforeThePersonsLane

## Options

- [ ] brainstorm
- [ ] planning

## Plan

<Steps, in order — filled in by the pre-process step, or by you.>

- [x] gitrepo: CommitsForTicket ohne Ticketpfad (nur Message-Suche) fuer ein zweites Repository
- [x] move --commits-from <dir>: Commits des zweiten Repos als <repo-name>@<sha> auf das Ticket, Pfad wird nicht gespeichert
- [x] Gate-Ablehnung nennt --commits-from in derselben Zeile; Repo.Diff zeigt name@sha als 'in repository name'
- [x] Plan-Pruefung auch beim Move nach requires-human-exit-Lanes (signoff), nicht nach human (requires-question)
- [x] Tests, Release-Notiz, go test ./...

## Progress
- **2026-12-06 14:20 · Sascha** — parent session: uds:/run/user/1000/cc-socks/69224.sock
- **2026-12-06 14:21 · Sascha** — decision (teamlead 06.12.): kein maschinenlokaler Pfad im geteilten Ticket; commits darf Eintraege aus einem anderen Repository tragen ('<repo-name>@<sha>'); Ablehnung nennt diesen Weg in einer Zeile. Modus bleibt autonom.
- **2026-12-06 14:22 · Sascha** — decision: Weg fuer DoD1 = 'jaira move <id> --commits-from <dir>' (auch auf jedem Move, z.B. in-progress->critique). jaira sucht dort Commits, die die ID nennen, und schreibt sie als '<basename des repo-toplevel>@<sha>' in commits. Grund: kein Pfad im geteilten Ticket (teamlead), kein Abtippen von shas; die Cockpit-Abnahme findet die Liste dann schon vor. Repo-Name = Verzeichnisname, weil das Ausloeser-Repo kein Remote hat.
- **2026-12-06 14:23 · Sascha** — decision DoD4: Plan-Pruefung zusaetzlich an Lanes mit requires-human-exit (signoff), nicht an human (requires-question: nimmt Fragen mitten in der Arbeit, wie der Hunt-Check daneben). Geschwister-Gates geprueft: DoD-komplett (requires-nonmodel-signal) bleibt nur terminal, weil DoD-Punkte oft die Abnahme durch die Person selbst sind; requires-commits bleibt nur terminal, weil im conversational-Modus die Person erst committet; outcome wird schon beim Verlassen von in-progress erzwungen (OutputOwed).
- **2026-12-06 14:30 · Sascha** — Geschwister: logbook.go:323 raet nach dem Ablegen noch 'jaira set commits=' - dort laeuft kein move mehr, darum unveraendert. Ein Verzeichnis innerhalb .git eines zweiten Repos wird abgelehnt (kein Arbeitsbaum) - gemeint ist ein Verzeichnis im Arbeitsbaum.
- **2026-12-06 14:31 · Sascha** — critique: foreign.go commonDir() dupliziert ticket/store.go commonGitDir - exportieren und wiederverwenden. Sonst gelassen: --commits-from auf move passt neben --commits; same-repository-Ablehnung bleibt (sonst Doppel-Eintraege sha und name@sha); TUI gitStat filtert Nicht-SHAs schon (view.go:1675).
