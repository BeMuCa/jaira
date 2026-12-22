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
updated-at: 2026-12-22T18:26:45Z
assignee: Sascha
updated-by: Sascha
claimed-by: NX2CFP-1132898
claimed-at: 2026-12-22T18:01:54Z
outcome-what: "Nach einer Ablehnung urteilt refsync/send.go neu: Ref schon gleich oder eigener frueherer Stand -> gesendet ohne Meldung; Server lehnt aus eigenem Grund ab -> bleibt in der Outbox; sonst Konflikt mit Name und 'jaira fetch, dann wiederholen'. Offline wird einmal gemeldet; jede Outbox eines Worktrees wird vom naechsten jaira-Befehl irgendeines Worktrees gesendet."
outcome-why: "Die Meldung kam meist vom eigenen vorigen Schreibvorgang (alte Lease), wurde ignoriert, und offline sagte niemand etwas."
outcome-resolves: "DoD 1-6, je mit Test; 339 Wortlaut in README, COMMANDS.md und Release-Notiz."
review-summary: "none"
round: 3
back-from: testing
back-by: lane
back-count: 1
review-gaps: "nichts entfernt; geprueft: track.go wiederholt keinen vorhandenen Speicher (refs-seen.json merkt SHAs je Clone, nicht eigene Staende), LockFile/WriteAtomic/bgrun wiederverwendet; jaira pull meldet bei einem verlorenen Rennen weiter 'taken while you were pulling' ohne die neue Pruefung (nicht DoD)"
test-verdict: "fail: aelterer Schreibvorgang desselben Worktrees geht ueber einen neueren (sender.Write ohne Reihenfolge); Suite -race sonst gruen"
hunt-verdict: "fail: 0a210ba19, 6 change (4 Blocker), 1 pre-existing"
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
  proof: core/refsync/send_test.go TestAConflictBetweenTwoTreesIsToldOnceAndRepeatingLosesNothing, TestARefusedFileStaysRefusedWhateverIsDoneToItsBytes, TestARefusedWriteOfARemovedTreeIsKept, TestAnOlderSendDoesNotGoOverANewerWrite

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
- **2026-12-22 18:17 · Sascha** — waiting: bughunt (subagent) since 19:17
- **2026-12-22 18:18 · Sascha** — testing: class: ein aelterer Schreibvorgang desselben Worktrees geht ueber einen neueren auf den Ref; example: 3 parallele 'jaira note' auf ein Ticket, 1 von 36 mit exit 3 'older than its ref'. core/refsync/send.go sender.Write fragt nur, ob der Ref einen eigenen Stand haelt (Held), nicht ob dieser aelter ist als der gesendete. Prozess 1 sendet F4, Prozess 2 hatte F5 schon gesendet, Prozess 1 legt F4 auf F5. fix: Reihenfolge in Held auswerten; ist der Ref-Stand juenger, ist der Eintrag ueberholt und gilt als gesendet; Test ueber beide Reihenfolgen. Messung sonst: Basis 11 falsche 'wrote it first' auf 36 parallele Notizen, neu 0.
- **2026-12-22 18:18 · Sascha** — waiting: bughunt (subagent) und race-Suite since 19:18; danach zurueck nach in-progress
- **2026-12-22 18:21 · Sascha** — bughunt: change: blocker: core/refsync/send.go:43 (Held check in sender.Write; same in sender.Delete, send.go:66) - class: a process sending from an old outbox listing takes a NEWER state of the same tree for an earlier one, because Held ignores order; two sends of one outbox at once are normal now (FlushAll from every worktree, SpawnFetch and SpawnResend from one command, board, web). Example: process P2 has listed write C and is busy pushing another ticket; P1 sends C, then the tree writes and sends D; P2 pushes C, is refused, finds D 'held', and writes C over D with a fresh lease. The remote ends on C, the outbox is empty, everything reports 'sent'. Delete can remove a ref written again later the same way (read only). ran: scratch Go test with a pre-receive hook delaying P2's first push (remote ends on C)
- **2026-12-22 18:21 · Sascha** — bughunt: change: blocker: core/refsync/refsync.go:1445 (isStale) with core/refsync/send.go:205 (TakeRefused) - class: a refusal is remembered as the digest of the exact file bytes, so any byte change of the file after it lifts the protection, and the next command overwrites the winner without a word. Example 1: write refused, one line added by hand to the ticket file, then a jaira write: accepted and sent, the teammate's change is gone from the ref. Example 2: the file is rewritten with CRLF (git checkout with autocrlf), then the advised 'jaira fetch' takes nothing (0 taken) and still clears the refusal, and the repeated command overwrites the winner. Needs the refused file to carry the later updated-at. Repeats overwrote before this change too; marked change because the new guard and the release note promise it no longer happens. ran: two scratch Go tests (both lose the winner's context field)
- **2026-12-22 18:21 · Sascha** — bughunt: change: blocker: internal/cli/fetch.go:97 (TakeRefused; overwrite in core/refsync/refsync.go:1582) - class: 'jaira fetch' replaces the refused file with the ref's version although the file holds every write queued since the lease, not only the last command; nothing is kept or listed. Example: three 'jaira note' offline in worktree wt, another worktree writes the ticket first, 'jaira fetch' in wt: exit 0, all three notes gone from file and ref, and the only line is 'repeat the command that was not sent'. It also happens when that same fetch is the one that meets the conflict, so the person has no moment to save the text. ran: scratch binary, two worktrees (grep -c of the notes in the file: 3 before, 0 after)
- **2026-12-22 18:21 · Sascha** — bughunt: change: blocker: core/refsync/send.go:177 (inTree sets Store nil) with core/refsync/refsync.go:933 (mergeRefused drops the entry) and send.go:155 (Root left empty) - class: a refused write from a worktree that was removed is deleted, and the message says otherwise. Example milestone: 'milestone set alpha --goal' offline in wt, wt removed, main sets the same goal first: main prints 'alpha was not sent ... your edit stays queued and is merged into it at the next send', but the queue is empty and the edit is nowhere. Example ticket: the entry is dropped and the report has no Root, so main is told to run 'jaira fetch' for 'your file', which takes nothing for that write. ran: scratch binary (milestone), scratch Go test (ticket: rejected, root empty, no longer pending)
- **2026-12-22 18:21 · Sascha** — bughunt: change: internal/cli/refs.go:365 (tellLostRaces) and refs.go:270 (flushRefs) - class: a conflict is told once to whichever command runs next in any worktree, not to the tree that wrote; if that command's stderr is not read, nobody learns of it. Example: bob's write from wt is refused while ada's 'jaira note' in main sends it: only ada sees the line. The cockpit runs 'jaira list --json' and 'lanes --json' on a refresh and uses only exit code and stdout (core/mod/builtin/jaira-cockpit/hooks/register.tsx:551), so it can use up the filed line. Edge: bob's next write is still refused as stale. ran: scratch binary (line appears in main only); read for the cockpit
- **2026-12-22 18:21 · Sascha** — bughunt: change: core/refsync/refsync.go:849 (Flush returns before noteWaiting on an empty outbox) - class: a waiting mark whose outbox is already empty is never removed, neither by the tree's own Flush nor by FlushAll, so Waiting() stays true and commands that only read start a background fetch every 10 s. Example: a send killed between emptying the outbox and the deferred noteWaiting; the next successful write in that tree clears it, a removed tree never does. ran: scratch Go test (outbox emptied by Drop, then FlushAll and Flush: Waiting() still true); the kill itself not tried
- **2026-12-22 18:21 · Sascha** — bughunt: pre-existing: internal/tui/refs.go:90 and internal/cli/refs.go:92 (fileOnRefOnly) - class: a caller of Flush that drops the Rejected report of a ticket; the entry is gone after it, so the conflict is never told. Example: the open board sends a queued ticket write that lost the race and handles only r.Merged; 'jaira create' and 'jaira release' skip reports of any other ticket id. blame: 733df8f4f, 19419ee23 (before the ticket); read
- **2026-12-22 18:21 · Sascha** — hunt report: 7 findings, 6 of them change (4 blocker), 1 pre-existing, all as notes on FYHJ39 | read whole: core/outbox (without its old tests), core/refsync (refsync.go without lines 560-685 and 711-745, schedule, send, epic, send_test), internal/cli refs.go and fetch.go, resend_test.go; web.go from line 120; only as diff: README, COMMANDS.md, release note, lanes/in-progress.md; not opened: the changed lines in epics_test.go and milestoneref_test.go | not independent of the story: the hunter printed the whole ticket with 'jaira show' before reading the skill's rule against it; not checked: native Windows, a real kill in mid-send, the live cockpit; the repository's test suite was not run
- **2026-12-22 18:21 · Sascha** — bughunt: done at 0a210ba19 - 7 findings (6 change, 1 pre-existing) in 5 modules, first hunt; concurrency, error paths, input, permissions checked; files: .jaira/lanes/in-progress.md README.md core/outbox/outbox.go core/outbox/track.go core/refsync/refsync.go core/refsync/schedule.go core/refsync/send.go core/refsync/send_test.go core/release/notes/FYHJ39.md docs/COMMANDS.md internal/cli/epics_test.go internal/cli/fetch.go internal/cli/milestoneref_test.go internal/cli/refs.go internal/cli/resend_test.go internal/cli/web.go
- **2026-12-22 18:23 · Sascha** — Entscheidung zu den Hunt-Funden: statt eines Digests bleibt die abgelehnte Fassung als Datei liegen (outbox/refused/), die Meldung nennt den Pfad, und die Sperre haengt am Ticket, nicht an den Bytes. fetch/pull legen vor dem Ueberschreiben den aktuellen Dateistand dorthin. Reihenfolge: nach einer Ablehnung zaehlt, ob der Eintrag in der Outbox noch derselbe ist; sonst ist er ueberholt und wird nicht nachgelegt. --json-Befehle verbrauchen die abgelegte Konfliktmeldung nicht (Cockpit liest stderr nicht).
