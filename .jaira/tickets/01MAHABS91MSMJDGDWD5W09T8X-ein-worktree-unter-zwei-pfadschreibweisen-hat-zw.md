---
id: 01MAHABS91MSMJDGDWD5W09T8X
title: "Ein Worktree unter zwei Pfadschreibweisen hat zwei Outboxen, und eine abgelehnte Aenderung ueberschreibt beim zweiten Versuch die fremde"
status: critique
ready: true
creator: Sascha
assignee: Sascha
goal: "Ein Worktree hat genau eine Ablage fuer ungesendete und abgelehnte Aenderungen, egal ob er ueber den echten Pfad oder ueber einen Symlink betreten wird."
context: |-
  Was falsch ist: jaira legt ungesendete und abgelehnte Aenderungen je Worktree-Pfad ab, und ein Symlink zaehlt als zweiter Pfad. Wird eine Aenderung abgelehnt, weil jemand anderes zuerst geschrieben hat, und derselbe Befehl laeuft danach ueber die andere Schreibweise, geht sie still hinaus und entfernt die fremde Aenderung vom Remote.
  Ursache: stateDir in core/ticket/store.go bildet den Schluessel aus dem nicht aufgeloesten Pfad.
  Gefunden: 23.12.2026 beim Beheben der macOS-Tests zu FYHJ39 (PR #299), dort nachgestellt. Selten: es braucht einen Checkout, der ueber beide Pfade benutzt wird; auf macOS sind /tmp und /var solche Symlinks.
  Bekannt: nur den Pfad aufzuloesen reicht nicht. Wer heute unter einem Symlink arbeitet, hat dort eine alte Ablage mit ungesendeten Aenderungen, Sitzungen und Zeitstempeln; die muss mitgenommen werden.
  In FYHJ39 bewusst nicht behoben, wegen dieser Uebernahme.
definition-of-done: Derselbe Worktree ueber echten Pfad und Symlink benutzt dieselbe Ablage; Test mit einem Symlink
tags:
  - concurrency
blocked-by: []
related: []
commits: []
created-at: 2026-12-23T11:25:10Z
updated-at: 2026-12-23T17:28:16Z
updated-by: Sascha
claimed-by: NX2CFP-142523
claimed-at: 2026-12-23T16:30:25Z
outcome-what: "Die Ablage eines Worktrees haengt am aufgeloesten Pfad; was eine aeltere jaira unter dem Symlink abgelegt hat, uebernimmt outbox.Adopt beim ersten Befehl ueber ihn."
outcome-why: "Zwei Schreibweisen ergaben zwei Outboxen: eine Ablehnung in der einen war der anderen unbekannt, und die Wiederholung ging ueber die fremde Aenderung. Geprueft: zwei Prozesse, Abbruch auf halbem Weg, gesperrte Ablage, entfernter Baum."
outcome-resolves: "Ein Worktree hat genau eine Ablage, ueber echten Pfad wie Symlink; ungesendete und abgelehnte Aenderungen bleiben erhalten."
---

# Ein Worktree unter zwei Pfadschreibweisen hat zwei Outboxen, und eine abgelehnte Aenderung ueberschreibt beim zweiten Versuch die fremde

## Definition of Done

- [x] Derselbe Worktree ueber echten Pfad und Symlink benutzt dieselbe Ablage; Test mit einem Symlink
  proof: core/ticket/store.go stateDir/RealRoot; core/refsync/symlink_test.go TestAWriteWaitsInOneOutboxUnderBothSpellings, rot auf master
- [x] Eine abgelehnte Aenderung geht auch ueber die andere Schreibweise nicht still hinaus; Test, der vorher rot ist
  proof: core/refsync/symlink_test.go TestARefusedWriteDoesNotGoOutUnderTheOtherSpelling, rot auf master
- [x] Eine vorhandene Ablage unter der alten Schreibweise wird uebernommen, nichts Ungesendetes geht verloren, auch wenn beide Ablagen Inhalt haben; Test
  proof: core/outbox/adopt.go Adopt; core/refsync/symlink_test.go TestAnOldOutboxIsTakenOver, TestTwoWritesOfOneTicketBecomeOne
- [x] Release-Note in core/release/notes/<ID>.md
  proof: core/release/notes/W09T8X.md
- [x] Annahmeregel: eine unnoetige Ablehnung ist besser als ein stilles Ueberschreiben; der Text einer ungesendeten Aenderung bleibt immer in der Queue oder unter outbox/refused
  proof: core/outbox/adopt.go adoptEntry (Keep, Contested), core/refsync/send.go send; core/refsync/symlink_test.go TestARefusalInOneOutboxHoldsTheWriteWaitingInTheOther
- [x] Randfaelle der Uebernahme haben Tests: Abbruch auf halbem Weg und zweiter Lauf, zwei Prozesse gleichzeitig, offene Ablehnung in der einen und wartender Eintrag in der anderen Ablage, Epics in beiden, ueber die andere Schreibweise schon weitergeschriebener Stand
  proof: core/refsync/symlink_test.go TestTakingOverAtOnceOrAgainLosesNothing, TestARefusalInOneOutboxHoldsTheWriteWaitingInTheOther, TestTwoEditsOfOneEpicAreUnited, TestAWriteTheTreeHasMovedOnFromIsNotSentOverTheNewerOne

## Options

- [ ] brainstorm
- [ ] planning

## Plan

<Steps, in order — filled in by the pre-process step, or by you.>

- [x] Schluessel aus dem aufgeloesten Pfad, alte Ablage benennbar (core/ticket/store.go)
- [x] Uebernahme in core/outbox/adopt.go: Eintraege, Tracks, uebrige Dateien, unter beiden Sperren
- [x] Senden: offene Ablehnung und Reihenfolge der Held-Staende beachten (core/refsync/send.go)
- [x] waiting-Marken unter dem alten Schluessel aufraeumen, Root-Vergleiche auf den aufgeloesten Pfad
- [x] Tests, erst rot gegen master
- [x] Release-Note

## Progress
- **2026-12-23 16:29 · Sascha** — teamlead 2026-12-23: der Branch geht von upstream/master ab (mit #300 bis #302). Klein halten: findet die Jagd immer neue Faelle derselben Regel, die Regel verkleinern. Die Jagd laeuft nach dem letzten Code-Commit, ihre Notiz nennt den Kopf des Branches. Als letzter Schritt vor signoff: git fetch upstream, upstream/master hineinnehmen, scripts/shipped-history.sh --write. Tests mit nice -n 19 und GOMAXPROCS=4 go test -p 2, einzeln unter flock -o -w 1200 -E 75 /tmp/claude-1000/locks/heavy-tests.lock.
- **2026-12-23 16:30 · Sascha** — parent session: uds:/run/user/1000/cc-socks/4072.sock
- **2026-12-23 16:33 · Sascha** — decision (worker): stateDir bildet den Schluessel aus dem aufgeloesten Pfad (EvalSymlinks; scheitert das, z.B. weil der Baum weg ist, bleibt der alte Schluessel). Die alte Ablage wird in refsync.New uebernommen, der Stelle, durch die jeder Befehl und das Board vor dem ersten Lesen gehen. Regeln, wenn beide Ablagen etwas haben: ein Ticket/Milestone nimmt den juengeren Inhalt mit dem aelteren Lease, wie Queue es in einer Box tut, und der aeltere Ticket-Inhalt bleibt unter outbox/refused; zwei Epic-Eintraege werden mit epic.Merge vereinigt, weil ein Epic keine Datei hat; Sessions, Stempel und refs-seen: die juengere Datei gewinnt. refused/ bleibt im alten Ordner liegen, weil gespeicherte Pfade darauf zeigen.
- **2026-12-23 16:53 · Sascha** — waiting: Testlaeufe core, internal und die Gegenprobe gegen master (heavy-tests.lock) since 17:53
- **2026-12-23 16:53 · Sascha** — Grenze: hat eine aeltere jaira eine Ablehnung unter dem Symlink abgelegt und der erste Befehl nach dem Upgrade laeuft ueber den echten Pfad, kennt jaira den Symlink nicht (der Schluessel ist ein Hash). Uebernommen wird beim ersten Befehl ueber den Symlink; wartende Schreibvorgaenge findet jeder Befehl ueber ihre Marke in repo/<key>/waiting. Dateien neben der Outbox werden nach bestem Vermoegen verschoben: eine unter Windows offene web.log darf keinen Schreibvorgang sperren.
