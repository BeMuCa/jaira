---
id: 01M5ZJ57ARFWR06TS7TJFYHJ39
title: "Ein Lane-Schreibbefehl aus einem Worktree sagt einmal, wenn der Ref ihn nicht genommen hat, und was zu tun ist"
status: critique
ready: true
creator: BeMuCa
goal: "Nimmt der Ref einen Schreibbefehl nicht (jemand anders schrieb zuerst), sagt jaira es einmal, klar und mit dem naechsten Schritt (fetch und wiederholen); stimmt der Ref laengst mit der Datei ueberein, kommt keine Meldung."
context: |-
  Was schief ist: 'was not sent: BeMuCa wrote it first' kam bei fast jedem Lane-Schreibbefehl aus einem Ticket-Worktree, obwohl niemand anders schrieb; der Ref hinkte der Datei hinterher und holte beim naechsten Schreiben auf (O1). Bei 1K3RA8 kam die Meldung, obwohl der Ref schon passte. 4N1B66: jaira pull brach mit 'taken while you were pulling it' ab, jaira fetch plus Wiederholung half (O9).
  Agenten lernten, die Meldung zu ignorieren - und damit auch echte Konflikte.
  Bekannt: alle Worktrees teilen ein .git; parallele Driver schreiben denselben Ref (Notiz vom 15.10. zu TS6YCJ-aehnlichen Faellen).
  Zu finden: warum der Vergleich 'jemand anders schrieb zuerst' bei gleichem Inhalt anschlaegt (core/sync oder core/ref: grep 'wrote it first').
definition-of-done: "Ein Schreibbefehl, dessen Inhalt schon auf dem Ref liegt, meldet nichts"
tags:
  - concurrency
  - cli
blocked-by: []
related: []
commits: []
created-at: 2026-10-27T20:52:17Z
updated-at: 2026-12-22T18:16:49Z
assignee: Sascha
updated-by: Sascha
claimed-by: NX2CFP-1132898
claimed-at: 2026-12-22T18:01:54Z
outcome-what: "Nach einer Ablehnung urteilt refsync/send.go neu: Ref schon gleich oder eigener frueherer Stand -> gesendet ohne Meldung; Server lehnt aus eigenem Grund ab -> bleibt in der Outbox; sonst Konflikt mit Name und 'jaira fetch, dann wiederholen'. Offline wird einmal gemeldet; jede Outbox eines Worktrees wird vom naechsten jaira-Befehl irgendeines Worktrees gesendet."
outcome-why: "Die Meldung kam meist vom eigenen vorigen Schreibvorgang (alte Lease), wurde ignoriert, und offline sagte niemand etwas."
outcome-resolves: "DoD 1-6, je mit Test; 339 Wortlaut in README, COMMANDS.md und Release-Notiz."
review-summary: "internal/cli/refs.go tellLostRaces/maybeFetch und core/refsync/send.go waitingDir fragen RepoStateDir je selbst, also bis zu 2 git-Prozesse mehr pro Befehl, auch bei 'jaira list'; stattdessen eine einmal berechnete Syncer.RepoState() fuer alle drei"
round: 2
back-from: critique
back-by: lane
back-count: 1
---

# Ein Lane-Schreibbefehl aus einem Worktree sagt einmal, wenn der Ref ihn nicht genommen hat, und was zu tun ist

## Definition of Done

- [x] Ein Schreibbefehl, dessen Inhalt schon auf dem Ref liegt, meldet nichts
  proof: core/refsync/send_test.go TestAWriteTheRefAlreadyCarriesIsSentSilently, TestAWriteOnTopOfThisTreesOwnWriteIsNotAConflict
- [x] Ein echter Konflikt wird einmal gemeldet, nennt den Schreiber und sagt 'jaira fetch, dann wiederholen'
  proof: internal/cli/resend_test.go TestAWriteTheRefDidNotTakeIsToldOnceAndResentFromAnotherWorktree; core/refsync/send_test.go TestAConflictBetweenTwoTreesIsToldOnceAndRepeatingLosesNothing
- [x] Ein Test mit zwei Worktrees auf einem .git belegt beide Faelle
  proof: core/refsync/send_test.go twoTrees (git worktree add) + die Tests aus 1 und 2
- [x] Release-Notiz in core/release/notes/<ID>.md
  proof: core/release/notes/FYHJ39.md
- [x] Erreicht ein Schreibbefehl das Remote nicht (kein Netz), sagt er das einmal und nennt, wann der Stand nachgesendet wird; er wird beim naechsten jaira-Befehl nachgesendet, auch wenn der aus einem anderen Worktree kommt; Test
  proof: core/refsync/send_test.go TestAnUnsentWriteGoesOutFromAnotherTree; internal/cli/resend_test.go (Binary, 'jaira list' im anderen Worktree sendet nach)
- [x] Nach einem echten Konflikt ueberschreibt das Wiederholen des Befehls die fremde Aenderung nicht; Test
  proof: core/refsync/send_test.go TestAConflictBetweenTwoTreesIsToldOnceAndRepeatingLosesNothing

## Options

- [ ] brainstorm
- [ ] planning

## Plan

<Steps, in order — filled in by the pre-process step, or by you.>

- [x] outbox: pro Ticket merken, was dieser Worktree eingereiht hat und was abgelehnt wurde
- [x] refsync: Ablehnung beurteilen (gleich / unbewegt / eigener Stand / Konflikt)
- [x] refsync: Offline meldet Unsent; wartende Outboxen anderer Worktrees finden und senden
- [x] cli: Meldungen, fetch sendet und holt abgelehnte Tickets nach, Hintergrund-Nachsenden
- [x] Tests mit zwei Worktrees, README, Release-Notiz

## Progress
- **2026-12-22 18:01 · Sascha** — Teamlead 22.12.2026: gestartet auf Wunsch von Alex, vorher ohne Bearbeiter. Beispiel von heute: 2AYQY0 ging um 14:06 UTC aus seinem Worktree nach signoff, waehrend GitHub nicht erreichbar war. Datei: signoff, lokaler Ref und Remote blieben fast vier Stunden auf review, niemand sagte es, und das Ticket fehlte im Cockpit. Erst eine neue Notiz aus dem Worktree hat den Stand gesendet; 'jaira fetch' tat es nicht. Dazu der neue DoD-Punkt. Der Commit mit .jaira/lanes/in-progress.md ist vom Teamlead und Absicht. 1K3RA8 aendert denselben Schreibweg (Store.BringUp, refsync), dessen Branch liegt noch nicht auf GitHub: Aenderungen klein halten. Hoechstens 4 schwere Prozesse gleichzeitig.
- **2026-12-22 18:02 · Sascha** — parent session: uds:/run/user/1000/cc-socks/9143.sock
- **2026-12-22 18:06 · Sascha** — Ursache (aus 33 Meldungen alter Sessions): der 'Gewinner' ist fast immer der vorige Schreibvorgang DESSELBEN Worktrees. Der lokale Ref hing hinter dem Remote (update-ref/fetch-Rennen, parallele jaira-Befehle, Lease vor dem Lock gelesen = AEZ3HD), die neue Lease war alt. Zweite Ursache: gitref.classify haelt jedes 'rejected' fuer ein verlorenes Rennen (= QYXC2H), der Eintrag fliegt dann aus der Outbox. Offline: Syncer.Flush gibt nil,nil zurueck, also Schweigen; die Outbox liegt pro Worktree, niemand sonst sendet sie.
- **2026-12-22 18:06 · Sascha** — Entscheidungen: (1) nach einer Ablehnung neu fetchen und urteilen: Ref == Inhalt -> still gesendet; Ref unbewegt -> Fehler, Eintrag bleibt; Ref haelt einen Stand, den dieser Worktree selbst eingereiht hat -> einmal neu auf dessen SHA senden; sonst echter Konflikt. (2) Nach echtem Konflikt gilt die Datei mit genau diesen Bytes als hinter dem Ref, sonst ueberschriebe das Wiederholen (juengerer Zeitstempel) still die fremde Aenderung; ein Vordergrund-'jaira fetch' legt die fremde Fassung in die Datei, damit 'fetch, dann wiederholen' stimmt. (3) Lesebefehle warten nie aufs Netz: liegt etwas ungesendet, starten sie 'jaira fetch' im Hintergrund, hoechstens alle 10 s; Schreibbefehle und fetch senden die Outboxen aller Worktrees selbst. Konflikte aus dem Hintergrund werden abgelegt und vom naechsten Befehl einmal gemeldet.
- **2026-12-22 18:15 · Sascha** — critique: internal/cli/refs.go tellLostRaces/maybeFetch und core/refsync/send.go waitingDir fragen RepoStateDir je selbst, also bis zu 2 git-Prozesse mehr pro Befehl, auch bei 'jaira list'; stattdessen eine einmal berechnete Syncer.RepoState() fuer alle drei
