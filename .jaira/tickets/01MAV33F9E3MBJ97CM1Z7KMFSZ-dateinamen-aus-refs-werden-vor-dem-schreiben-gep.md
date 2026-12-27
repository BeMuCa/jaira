---
id: 01MAV33F9E3MBJ97CM1Z7KMFSZ
title: Dateinamen aus Refs werden vor dem Schreiben geprueft
status: critique
ready: true
creator: Sascha
goal: "Ein Holen schreibt und loescht nur Dateien, die jaira selbst dort anlegen wuerde."
context: |-
  Beim Holen uebernimmt jaira den Dateinamen eines Meilensteins aus dem Ref und prueft davon nur die Endung .md.
  Stellen: soleEntry in core/gitref/gitref.go, Schreiben und Loeschen in core/refsync/refsync.go (Meilensteine).
  Gefunden am 27.12.2026 bei der Fehlersuche zu SA3BER, aelter als dieses Ticket.
  Dringend: soll vor dem naechsten Release in master sein. Beispiele und Angriffswege gehoeren nicht in Notizen, Commits oder Release-Notizen, bis der Release draussen ist.
  SA3BER aendert core/refsync gerade auch: den Eingriff klein halten.
definition-of-done: "Ein Dateiname aus einem Ref gilt nur als einfacher Name ohne Pfadanteile, auch nicht mit Backslash oder Laufwerk (Windows); sonst wird der Eintrag uebergangen und einmal genannt; Test fuer Schreiben und Loeschen"
tags:
  - refs
blocked-by: []
related:
  - 01MAS4JM1N0HVYHB4WJKSA3BER
commits: []
created-at: 2026-12-27T06:30:42Z
updated-at: 2026-12-27T07:09:32Z
assignee: Sascha
updated-by: Sascha
claimed-by: NVV6MG-1824703
claimed-at: 2026-12-27T06:31:25Z
executed-by: opus-5-6 medium
outcome-what: "Ein Dateiname aus einem Meilenstein-Ref gilt nur noch als einfacher Name, sonst wird der Meilenstein uebergangen und in jaira fetch, --json (milestones_skipped) und auf dem Board genannt. Meilensteine und jaira pull schreiben nicht mehr durch einen Link aus .jaira hinaus, auch nicht ueber den alten Namens-Ref. Ein Ticket-Ref, dessen Inhalt eine andere Kennung traegt, ist kein Ticket."
outcome-why: Beim Holen wurde vom Dateinamen nur die Endung geprueft.
outcome-resolves: "DoD 1-5 mit Tests belegt; die Fehlertests scheitern ohne die Pruefung. Geprueft: gleichzeitige Schreiber (unter der Meilenstein-Sperre), Fehlerpfade, ungewoehnliche Eingaben, Rechte."
review-summary: "core/refsync/refsync.go IncomingMilestones: fuehrt die Datei eines Meilensteins aus .jaira hinaus und gibt es noch einen Ref unter seinem alten Namen, bricht adoptOldRef das ganze Holen ab, statt nur diesen Meilenstein zu uebergehen wie beim Ziel selbst; denselben Weg nehmen (y.skipped, weiter)"
round: 2
back-from: critique
back-by: lane
back-count: 1
---

# Dateinamen aus Refs werden vor dem Schreiben geprueft

## Definition of Done

- [x] Ein Dateiname aus einem Ref gilt nur als einfacher Name ohne Pfadanteile, auch nicht mit Backslash oder Laufwerk (Windows); sonst wird der Eintrag uebergangen und einmal genannt; Test fuer Schreiben und Loeschen
  proof: core/gitref/gitref.go:398 plainFile; TestAFileNameThatIsNotPlainIsPassedOver (write, remove), TestACatchUpPassesOverAFileNameThatIsNotPlain, TestASkippedMilestoneIsToldOnce, TestFetchNamesASkippedMilestoneOnce
- [x] Alle anderen Stellen, die einen Namen aus einem Ref zu einem Pfad machen (Tickets, Epics, Boards, Logbuch, Personen), sind geprueft und am Ticket mit Datei:Zeile genannt; was dieselbe Luecke hat, ist mit behoben
  proof: Notiz 'Stellen, die einen Namen aus einem Ref zu einem Pfad machen'; core/refsync/refsync.go ticketOf, TestARefThatCarriesAnotherIDIsNoTicket
- [x] Ein symbolischer Link am Ziel fuehrt das Schreiben nicht aus .jaira hinaus; Test
  proof: core/ticket/inboard.go:19 InBoard; TestAFetchDoesNotFollowALinkOutOfTheBoard, TestAMilestoneDirectoryThatLeadsOutOfTheBoardIsRefused, TestAPullDoesNotFollowALinkOutOfTheBoard, TestAnOldNameRefIsNotMergedThroughALinkOutOfTheBoard
- [x] Echte Meilensteine mit Leerzeichen, Umlauten und umbenannte kommen unveraendert an; Test
  proof: TestRealMilestoneNamesArriveUnchanged (core/refsync/refname_test.go)
- [x] Regel: lieber ein von Hand seltsam benannter Meilenstein wird uebergangen und genannt, als dass eine Datei an unerwarteter Stelle geschrieben oder geloescht wird
  proof: core/refsync/refsync.go IncomingMilestones: refused -> skipped, genannt in internal/cli/fetch.go printSkippedMilestones; TestAFileNameThatIsNotPlainIsPassedOver

## Options

- [ ] brainstorm
- [ ] planning

## Plan

<Steps, in order — filled in by the pre-process step, or by you.>

- [x] core/gitref: eine Regel fuer den Dateinamen im Ref, an der einen Stelle, durch die alle Leser gehen
- [x] core/ticket: ein Ziel ausserhalb von .jaira wird vor dem Schreiben abgelehnt; Meilensteine und jaira pull nutzen das
- [x] core/refsync: uebergangene Eintraege melden (jaira fetch, --json, Board nur bei Aenderung); Ticket-Refs, deren Inhalt eine andere Kennung traegt, uebergehen
- [x] Tests ueber die Klassen (Schreiben, Loeschen, Link, echte Namen), Doku, Release-Notiz

## Progress
- **2026-12-27 06:31 · Sascha** — parent session: uds:/run/user/1001/cc-socks/1916361.sock
- **2026-12-27 06:34 · Sascha** — Entscheidungen: (1) Die Namensregel gilt auf jeder Plattform gleich, sonst haette dasselbe Board je nach Rechner andere Meilensteine. (2) 'einmal genannt': jaira fetch nennt einen uebergangenen Eintrag je Lauf in einer Zeile; das Board nur, wenn sich die Liste aendert, weil es alle paar Minuten holt. (3) Ein Link, der aus .jaira hinausfuehrt, wird abgelehnt statt ersetzt: Ersetzen wuerde die Datei still in zwei Fassungen teilen. (4) Einzelheiten zu Angriffswegen stehen absichtlich nirgends am Ticket.
- **2026-12-27 07:07 · Sascha** — Stellen, die einen Namen aus einem Ref zu einem Pfad machen (geprueft 2026-12-27).
Behoben: Meilensteine core/refsync/refsync.go:464,546,619,1151 und core/milestone/milestone.go:645, Name geprueft in core/gitref/gitref.go:398; Tickets core/refsync/refsync.go:2016 (Kennung im Inhalt muss die des Refs sein), Ziel geprueft in 2235 (refresh) und 2310 (Pull).
In Ordnung, nichts geaendert: Titel im Ticket-Dateinamen core/ticket/id.go:41 (Slug); Epics und Roads liegen nie als Datei auf dem Board, ihre Warteschlange core/outbox/outbox.go:142 nimmt den Ref-Namen, den git selbst prueft; Boards core/lane/boards.go:32 (feste Zeichen); Logbuch internal/cli/logbook.go:470 (Initialen, core/identity/identity.go:136) und core/ticket/store.go:653,683 (nur Basisname, von der Platte); Personen core/gitref/gitref.go PeopleFile (fester Name); Posteingang core/inbox/inbox.go:225 (eine feste Datei); Journal core/journal/journal.go:92 (feste Namen); Claims core/session/claimproc.go:40 (bereinigt); Snapshot core/snapshot/snapshot.go:145 (schreibt nur Git-Objekte).
- **2026-12-27 07:07 · Sascha** — worked: in-progress on opus-5-6 medium (by jaira move)
- **2026-12-27 07:07 · Sascha** — critique: core/refsync/refsync.go IncomingMilestones: fuehrt die Datei eines Meilensteins aus .jaira hinaus und gibt es noch einen Ref unter seinem alten Namen, bricht adoptOldRef das ganze Holen ab, statt nur diesen Meilenstein zu uebergehen wie beim Ziel selbst; denselben Weg nehmen (y.skipped, weiter). Stehen gelassen: y.skipped als Feld statt sechstem Rueckgabewert (kleiner Eingriff); Migrate bricht bei einem solchen Link weiter mit einer Meldung ab, die den Pfad nennt.
- **2026-12-27 07:07 · Sascha** — worked: critique on opus-5-6 medium (by jaira move)
- **2026-12-27 07:09 · Sascha** — worked: in-progress on opus-5-6 medium (by jaira move)
- **2026-12-27 07:09 · Sascha** — Zeilen in core/refsync/refsync.go nach der Nachbesserung: 412,468,550,623,1155,2020,2239,2314
