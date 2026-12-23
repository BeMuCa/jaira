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
updated-at: 2026-12-23T17:42:55Z
updated-by: Sascha
claimed-by: NX2CFP-142523
claimed-at: 2026-12-23T16:30:25Z
outcome-what: "Die Ablage eines Worktrees haengt am aufgeloesten Pfad; was eine aeltere jaira unter dem Symlink abgelegt hat, uebernimmt outbox.Adopt beim ersten Befehl ueber ihn, Sammeldateien daneben werden vereint, ein strittiges Loeschen wird gemeldet statt gesendet."
outcome-why: "Zwei Schreibweisen ergaben zwei Outboxen: eine Ablehnung in der einen war der anderen unbekannt, und die Wiederholung ging ueber die fremde Aenderung."
outcome-resolves: "Ein Worktree hat genau eine Ablage, ueber echten Pfad wie Symlink; ungesendete und abgelehnte Aenderungen bleiben erhalten."
review-summary: none
review-gaps: "none: zweite Runde liest nur die Behebung; nichts doppelt oder ungenutzt"
test-verdict: "fail: wartendes Loeschen in der neuen Ablage nimmt einen spaeteren Stand vom Remote"
hunt-verdict: "fail: bughunt done at e3773b047, 1 Blocker (adoptTrack, Loeschen)"
round: 3
back-from: testing
back-by: lane
back-count: 2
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
  proof: core/refsync/symlink_test.go TestTakingOverAtOnceOrAgainLosesNothing, TestARefusalInOneOutboxHoldsTheWriteWaitingInTheOther, TestTwoEditsOfOneEpicAreUnited, TestAWriteTheTreeHasMovedOnFromIsNotSentOverTheNewerOne, TestFilesBesideTheOutboxAreTakenOver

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
- **2026-12-23 17:28 · Sascha** — critique: geprueft, ob es kleiner ginge: den ganzen Ordner umzubenennen reicht nicht, wenn beide Ablagen Inhalt haben, und macht die gespeicherten Pfade nach outbox/refused ungueltig; ein Weg je Eintrag deckt beide Faelle.
- **2026-12-23 17:29 · Sascha** — waiting: Bugjagd (Agent) und Race-Lauf outbox/refsync/ticket since 18:29
- **2026-12-23 17:34 · Sascha** — bughunt: change: blocker: core/outbox/adopt.go:203 - class: Dateien neben der Outbox, die eine Sammlung sind und kein Stempel, werden als Ganzes nach "neuere Datei gewinnt" ersetzt, und die aeltere wird geloescht (os.Remove), statt beide zu vereinen: sessions/task-map.json (internal/cli/sync.go:57) und refs-seen.json (core/refsync/refsync.go:165); example 1: Task 1 ueber den Symlink gespiegelt, danach Task 2 ueber den echten Pfad, dann Task 1 umbenannt und ueber den Symlink gespiegelt: die Zuordnung von Task 1 ist weg, es entsteht ein zweites Ticket fuer dieselbe Aufgabe; example 2: ein Ticket, dessen weggenommenen Ref nur die alte refs-seen.json kennt, wird von Departed() nicht mehr gemeldet; ran: sync-tasks mit dem Build von HEAD~1 und von HEAD auf derselben Ausgangslage (HEAD~1: 0 created, 1 updated; HEAD: 1 created, 3 Ticketdateien statt 2), refs-seen mit einem Wegwerf-Test
- **2026-12-23 17:34 · Sascha** — bughunt: change: core/outbox/adopt.go:167 - class: eine Ablehnung aus der alten Ablage wird uebernommen, auch wenn der Baum sie unter dem echten Pfad schon beendet hat (Hold/Queue loeschen Refused nur in der eigenen Ablage, adoptTrack vergleicht nicht, was spaeter war); example: ueber den Symlink abgelehnt, ueber den echten Pfad jaira pull und danach offline geschrieben; nach der Uebernahme wird jeder weitere Write mit "somebody else had written the ticket" abgewiesen, obwohl die Datei auf der fremden Version aufbaut. Kein Blocker: es geht nichts verloren, nach dem naechsten Senden loest es sich, und ueber den Symlink wies schon der alte Build so ab; neu ist es auch ueber den echten Pfad; ran: Wegwerf-Test in core/refsync (Refused vor der Uebernahme leer, danach gesetzt, Mutate liefert StaleError, der Flush danach sendet)
- **2026-12-23 17:34 · Sascha** — bughunt: change: core/outbox/adopt.go:104 - class: die mtime des Tracks gilt als Zeitpunkt des letzten Schreibens, aber ClearRefused und Refuse (core/outbox/track.go:111,146) schreiben ihn auch ohne neuen Dateistand; dieselbe Annahme ordnet Held in adopt.go:156; example: Write ueber den echten Pfad abgelehnt, jaira delete ueber den Symlink wartet, jaira fetch ueber den echten Pfad raeumt nur die Ablehnung auf; bei der Uebernahme faellt das wartende Loeschen weg, ohne Meldung. Kein Blocker: gesendet wuerde dieses Loeschen auch abgelehnt, es fehlt aber die Meldung samt naechstem Schritt; ran: Wegwerf-Test in core/refsync (Pending nach der Uebernahme false, Flush leer; Kontrolllauf ohne den fetch meldet rejected)
- **2026-12-23 17:34 · Sascha** — bughunt: pre-existing: core/refsync/refsync.go:1024 - class: ein aelterer wartender Meilenstein-Write wird in den Ref gemischt, auch wenn derselbe Baum ihn inzwischen selbst ueberholt hat; Meilensteine haben kein Gegenstueck zu Held/HeldBefore; example: Ticket offline ueber den Symlink in einen Meilenstein aufgenommen, ueber den echten Pfad wieder herausgenommen und gesendet; der alte Write wird abgelehnt, gemischt, und das Ticket steht wieder im Meilenstein; blame: mergeRefused ist aelter als das Ticket, und dieselbe Wirkung tritt ein, wenn die alte Ablage ohne Uebernahme selbst sendet; ran: Wegwerf-Test in core/refsync, mit und ohne Uebernahme dasselbe Ergebnis
- **2026-12-23 17:34 · Sascha** — hunt report: 4 Funde, 3 davon change (1 Blocker), alle als Notizen auf W09T8X | ganz gelesen: core/outbox (adopt, outbox, track), core/refsync (refsync, send, epic, lost, schedule, symlink_test), internal/cli/refs.go; core/ticket/store.go nur State-, Lock-, Discover- und Delete-Teile, nicht die ganze Datei und nicht den Rest des Pakets; nichts nur als Diff | nicht geprueft: Windows und macOS (Aufloesung von Laufwerken, Gross-/Kleinschreibung, offene Logdateien), nur Linux vorhanden; Ziel, Kontext und DoD des Tickets waren vor der Jagd durch ein zu frueh gestartetes jaira show sichtbar, der Blick war also nicht ganz unvoreingenommen
- **2026-12-23 17:34 · Sascha** — bughunt: done at e1ef4076e - 4 findings (3 change, 1 pre-existing) in 4 modules, first hunt; concurrency, error paths, input, permissions checked; files: core/outbox/adopt.go core/outbox/outbox.go core/outbox/track.go core/refsync/epic.go core/refsync/refsync.go core/refsync/send.go core/refsync/symlink_test.go core/release/notes/W09T8X.md core/ticket/store.go internal/cli/refs.go
- **2026-12-23 17:36 · Sascha** — Behoben nach der ersten Jagd: refs-seen.json und task-map.json werden vereint (adopt.go unite); ein uebernommenes Loeschen, nach dem am Ticket noch etwas geschah, wird gemeldet statt weggelassen. Nicht geaendert: eine unter dem Symlink offene Ablehnung gilt nach der Uebernahme auch ueber den echten Pfad, bis zum naechsten Senden oder fetch (Annahmeregel).
- **2026-12-23 17:38 · Sascha** — waiting: zweite Bugjagd ueber die Behebung since 18:38
- **2026-12-23 17:40 · Sascha** — bughunt: change: blocker: core/outbox/adopt.go:150 - class: ob ein wartendes Loeschen ueberholt ist, wird nur geprueft, wenn es in der alten Ablage liegt (adoptEntry, Zeile 113); liegt es in der neuen und der Baum hat das Ticket danach ueber den Symlink weitergeschrieben, setzt adoptTrack Contested nicht (nur bei was.Refused), uebernimmt aber die Held-Staende der alten Ablage, und send.go:78 haelt den spaeteren Stand deshalb fuer den eigenen aelteren und loescht ihn; example: Loeschen wartet unter dem echten Pfad, danach ueber den Symlink mit einem aelteren Build geschrieben und gesendet, dann Uebernahme und Flush: Ergebnis sent, der Ref mit dem neueren Stand ist vom Remote weg; ran: Wegwerf-Test in core/refsync (ohne Uebernahme: rejected, Ref steht; mit Uebernahme: contested=false, sent, "no ref for this ticket")
- **2026-12-23 17:40 · Sascha** — bughunt: change: core/outbox/adopt.go:206 - class: nach unite entscheidet weiter allein die mtime, welche Datei bleibt, auch wenn nichts vereint wurde oder das Vereinte in dst schon steht; die andere wird geloescht oder ueberschrieben; example 1: die neuere task-map.json ist leer oder abgeschnitten (taskMap.save schreibt mit os.WriteFile, nicht atomar), die aeltere lesbar: es bleibt die unlesbare, die lesbare ist weg, in beiden Richtungen, entgegen dem Kommentar "leaves dst as it is"; example 2: die alte Datei hat eine mtime in der Zukunft: das vereinte dst wird durch os.Rename mit der alten Datei ueberschrieben. Folge: Zuordnungen von Aufgaben zu Tickets fehlen, sync-tasks kann ein zweites Ticket anlegen (gelesen, nicht ausgefuehrt). Nicht als Blocker markiert, weil es einen abgebrochenen Schreibvorgang oder eine verstellte Uhr braucht und kein ungesendeter Ticket-Text betroffen ist; ran: Wegwerf-Test mit outbox.Adopt, alle drei Faelle
- **2026-12-23 17:40 · Sascha** — hunt report: 2 Funde, beide change (1 Blocker), als Notizen auf W09T8X | nichts neu ganz gelesen, Folgejagd: Diff seit e1ef4076e in core/outbox/adopt.go, core/outbox/outbox.go, core/refsync/send.go, core/refsync/symlink_test.go und der Release-Note, mit den Aufrufern (internal/cli/sync.go, Departed/ForgetDeparted, Flush, lost.go) | nicht geprueft: Windows und macOS, nur Linux vorhanden; volle Testsuite nicht gelaufen, nur die Wegwerf-Tests; der Jaeger hat vor dem Laden des Skills jaira show ungefiltert gelesen und kannte Ziel, Outcome und die Funde der ersten Jagd, der Blick war also nicht unvoreingenommen
- **2026-12-23 17:40 · Sascha** — bughunt: done at e3773b047 - 2 findings (2 change, 0 pre-existing) in 3 modules, follow-up hunt; concurrency, error paths, input, permissions checked; files: core/outbox/adopt.go core/outbox/outbox.go core/outbox/track.go core/refsync/epic.go core/refsync/refsync.go core/refsync/send.go core/refsync/symlink_test.go core/release/notes/W09T8X.md core/ticket/store.go internal/cli/refs.go
- **2026-12-23 17:41 · Sascha** — Regel verkleinert statt nachgebessert: ob ein uebernommenes Loeschen ueberholt ist, entscheidet kein Zeitstempel mehr. Kennt die andere Ablage das Ticket, gilt es als strittig und wird gemeldet statt gesendet, gleich in welcher Ablage es wartet. Sammeldateien: vereinen, wenn beide lesbar sind, sonst bleibt die lesbare; auch dort entscheidet keine mtime mehr, welche Datei wegfaellt.
