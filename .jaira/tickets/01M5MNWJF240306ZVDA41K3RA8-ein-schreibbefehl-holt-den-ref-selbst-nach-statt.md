---
id: 01M5MNWJF240306ZVDA41K3RA8
title: "Ein Schreibbefehl holt den Ref selbst nach, statt mit 'pull zuerst' abzulehnen"
status: critique
ready: true
creator: BeMuCa
goal: "Jeder Schreibbefehl auf einer Ticketdatei, die hinter ihrem Ref liegt, holt den lokalen Ref selbst nach, sagt das und schreibt dann - abgelehnt wird nur noch, wenn das Ueberschreiben etwas verlieren wuerde (etwa einen ungesendeten Schreibvorgang), und dann mit Grund."
context: |-
  Beobachtet 22.-23.10.2026 (Feedback Punkt 6): jede Schreiboperation auf einer Datei hinter ihrem Ref wird abgelehnt und verlangt 'jaira pull <id>'. Agenten rieten 'jaira fetch <id>' - jaira fetch nimmt kein Argument (Usage: jaira fetch [flags]). Eine ganze Klasse von Ablehnungen, jedes Mal eine Runde.
  K6BGB0 (signoff) zeigt inzwischen den Stand des Refs an, verweigert das Schreiben aber weiterhin - mit Absicht, damit kein Stand verloren geht. Der naechste Schritt ist: vor dem Schreiben selbst pullen, wenn die Datei keinen ungesendeten Schreibvorgang traegt.
  Nicht entschieden: Auto-Pull in jedem Schreibbefehl, oder ein 'jaira sync <id>' als eine Operation fuer beides. Brainstorm entscheidet.
definition-of-done: "Ein Schreibbefehl auf einer Datei, die hinter ihrem Ref liegt und keinen ungesendeten Schreibvorgang traegt, holt den Ref zuerst und schreibt dann; er sagt, dass er geholt hat; ein Test baut den Fall"
tags:
  - gates
blocked-by: []
related: []
commits: []
created-at: 2026-10-23T15:25:49Z
updated-at: 2026-10-26T19:29:41Z
assignee: BeMuCa
updated-by: BeMuCa
claimed-by: fix-1K3RA8
claimed-at: 2026-10-26T19:12:16Z
outcome-what: "Schreibbefehle (Mutate, Archive, Logbook, move) holen eine Ticketdatei hinter ihrem lokalen Ref selbst nach (Store.BringUp, Syncer.BringUp, kein Netz), melden das auf stderr mit was/now und schreiben dann; 'jaira fetch <id>' lehnt in einer Zeile ab und nennt 'jaira pull <id>'."
outcome-why: "Jede Ablehnung mit 'pull zuerst' kostete eine Runde, und Agenten rieten dabei 'jaira fetch <id>'; das Nachholen im Store nimmt die ganze Klasse weg, fuer jeden Schreibbefehl und die TUI."
outcome-resolves: "DoD 1: Datei hinter dem Ref wird nachgeholt und beschrieben, Tests bauen den Fall (stalefile_test.go). DoD 2: ungesendeter Schreibvorgang bleibt Ablehnung mit Grund (reason unsent), Datei unberuehrt (refsync_test.go). DoD 3: fetch <id> sagt in einer Zeile pull <id>. DoD 4: Release-Notiz geschrieben; race-Suite laeuft vor dem PR."
---

# Ein Schreibbefehl holt den Ref selbst nach, statt mit 'pull zuerst' abzulehnen

## Definition of Done

- [x] Ein Schreibbefehl auf einer Datei, die hinter ihrem Ref liegt und keinen ungesendeten Schreibvorgang traegt, holt den Ref zuerst und schreibt dann; er sagt, dass er geholt hat; ein Test baut den Fall
  proof: internal/cli/stalefile_test.go TestMoveOnAFileOlderThanItsRefBringsItUpFirstEvenWithForce, TestANoteOnAStaleFileBringsItUpAndSaysSo
- [x] Traegt die Datei einen ungesendeten Schreibvorgang, bleibt die Ablehnung, und sie nennt den Grund
  proof: core/refsync/refsync_test.go TestAWriteOnAStaleFileWithAnUnsentWriteIsRefusedWithItsReason
- [x] 'jaira fetch <id>' wird akzeptiert oder sagt in einer Zeile, was stattdessen gemeint ist
  proof: internal/cli/stalefile_test.go TestFetchWithATicketIdPointsAtPull; internal/cli/fetch.go Args
- [ ] go test ./... -race gruen; Release-Notiz unter core/release/notes/

## Options

- [x] brainstorm
- [ ] planning

## Plan

<Steps, in order — filled in by the pre-process step, or by you.>

- [x] core/refsync/refsync.go: refresh in fetch + bringUp(id, path) teilen; pull ruft beides, der Schreibweg nur bringUp (kein Netz, nur lokaler Ref). isStale und die Pending-Pruefung bleiben wie sie sind (K6BGB0 aendert dieselben Zeilen)
- [x] core/ticket/store.go: neues optionales Interface neben FreshnessChecker (z.B. Refresher: BringUp(t) (neuer Pfad, error)). Store.CheckFresh wird zu einem Schritt, der bei alter Datei ohne ungesendeten Schreibvorgang nachholt und das neu gelesene Ticket samt neuem Pfad zurueckgibt; mit ungesendetem Schreibvorgang bleibt die Ablehnung
- [x] Mutate (store.go ~1462), Archive (~312), Logbook (~456) und move.go ~96 benutzen das nachgeholte Ticket und dessen Pfad (Titel auf dem Ref geaendert = neuer Dateiname, alter ist geloescht). Mutate liest unter dem Lock neu, erst dann fn
- [x] Ablehnung bei ungesendetem Schreibvorgang: Text nennt den Grund und schickt NICHT zu jaira pull (Wortlaut wie pull.go:69); JSON-reason 'unsent' in root.go ~129 statt 'stale_file'
- [x] Hinweis 'erst nachgeholt': Callback-Feld am Syncer (nil = still, so bleibt die TUI ohne stderr-Ausgabe), gesetzt in internal/cli/refs.go ~42, gibt ueber warnRef aus: Text '<H> was behind its ref and was brought up before writing' + was/now; mit --json ein Objekt auf stderr, stdout unveraendert
- [x] internal/cli/fetch.go ~63: Args so, dass 'jaira fetch <id>' mit einer Zeile ablehnt (exit 2 wie heute), die 'jaira pull <id>' nennt
- [x] Tests: internal/cli/stalefile_test.go :70 und :95 umdrehen (Schreiben gelingt, Hinweis steht auf stderr, alter Stand landet nicht auf dem Ref); neuer Test fuer ungesendeten Schreibvorgang (Ablehnung bleibt, Datei unberuehrt; Vorlage core/refsync/refsync_test.go:853); Test fuer fetch <id>
- [x] core/release/notes/1K3RA8.md: je eine '- '-Zeile als Anweisung fuer Schreibbefehle und fuer fetch <id>

## Progress
- **2026-10-26 19:20 · BeMuCa** — Brainstorm 1/4 - was im Code falsch ist:
- Jeder Schreibweg prueft, ob die Datei hinter ihrem Ref liegt, und lehnt dann ab: Store.Mutate core/ticket/store.go:1462, Archive :312, Logbook :456; move prueft zusaetzlich vor dem Gate core/move/move.go:96.
- Die Pruefung ist Syncer.CheckFresh core/refsync/refsync.go:1224. Sie vergleicht updated-at der Datei mit dem LOKALEN Ref, ohne Netz.
- Die Ablehnung (StaleError, refsync.go:1171) sagt immer 'run jaira pull <id> ... then run this again' - auch wenn pull danach selbst ablehnt (ungesendeter Schreibvorgang, refsync.go:1298).
- Das Nachholen gibt es schon: Syncer.refresh refsync.go:1284. Es fetcht (:1286), vergleicht, lehnt bei ungesendetem Schreibvorgang ab (:1298), schreibt sonst die Bytes des Refs ueber die Datei (:1303), bei geaendertem Titel unter neuem Dateinamen (:1302, alte Datei weg :1308).
- Nur jaira pull ruft refresh (internal/cli/pull.go:55 -> refsync.go:1353). Kein Schreibbefehl tut es. Das ist die ganze Luecke: Pruefen und Nachholen sind getrennt, und dazwischen muss jemand eine Runde drehen.
- jaira fetch nimmt kein Argument (Args: noArgs(), internal/cli/fetch.go:63). Heute ausprobiert: 'jaira fetch 1K3RA8' -> 'fetch takes no arguments, received 1' plus Usage-Zeile, exit 2, kein Wort zu pull.
- **2026-10-26 19:20 · BeMuCa** — Brainstorm 2/4 - drei Wege:
A) Nachholen im Schreibweg selbst - einmal im Store, nicht in jedem Befehl.
- Ort: der Freshness-Check (core/ticket/store.go:213-232) darf statt 'abgelehnt' auch 'nachgeholt' antworten; Mutate, Archive, Logbook und move.go:96 lesen danach die nachgeholte Datei.
- Kosten: grob 60-90 Zeilen in core/ticket, core/refsync, core/move, ein Hinweis-Hook in internal/cli/refs.go:42. Zwei bestehende Tests drehen sich um (internal/cli/stalefile_test.go:70 und :95).
- Gibt: die ganze Klasse von Ablehnungen ist weg, fuer jeden Schreibbefehl und fuer die TUI (sie schreibt durch denselben Store, internal/tui/model.go:340 und :375). Kein neuer Befehl.
- Gibt auf: ein Schreibbefehl ueberschreibt die Datei, ohne dass jemand pull gesagt hat. Darum der Hinweis, und darum die Grenzen in Notiz 3.
B) Neuer Befehl jaira sync <id>.
- Kosten: neuer Befehl, Hilfe, Release-Notiz. Fuer eine Datei, die schon da ist, macht er genau das, was jaira pull <id> heute schon tut (refresh, refsync.go:1353).
- Gibt: alles bleibt ausdruecklich.
- Gibt auf: die Ablehnung bleibt und die Runde bleibt - nur der Name aendert sich. Ein dritter Name neben fetch und pull (Agenten haben schon zwischen zweien falsch geraten); sync-tasks gibt es schon (internal/cli/sync.go:91). Erfuellt den Titel des Tickets nicht.
C) Der Hintergrund-Fetch holt alte Dateien nach (maybeFetch, internal/cli/refs.go:216, laeuft nach jedem Befehl als eigener Prozess).
- Gibt auf: schreibt Ticketdateien neben laufenden Befehlen (Lock-Wettlaeufe; vgl. den Kommentar zu fetchMilestones, internal/cli/fetch.go:131ff).
- Deckt den haeufigsten Fall nicht: die Datei wird durch git checkout eine Sekunde vor dem Schreiben alt. Verworfen.
- **2026-10-26 19:20 · BeMuCa** — Brainstorm 3/4 - Entscheidung: Weg A (Nachholen im Schreibweg). jaira fetch <id>: ablehnen, eine Zeile.
Warum A:
- Nur A nimmt die Runde weg. B gibt ihr nur einen neuen Namen.
- A ist fuer den Nutzer die kleinere Aenderung: kein neuer Befehl, nichts zu lernen. Im Code eine Stelle (Store) statt jedes Befehls.
Regeln fuer A:
- Kein Netz im Schreibweg. Nachgeholt wird auf den LOKALEN Ref - genau das, wogegen CheckFresh misst (Kommentar refsync.go:1210ff). refresh fetcht vorher (:1286); dieser Teil wird abgetrennt, nur pull fetcht weiter.
- Ungesendeter Schreibvorgang (y.Pending, refsync.go:1298): Ablehnung bleibt, Datei unberuehrt. Die Meldung nennt den Grund und schickt NICHT zu jaira pull - pull lehnt denselben Fall ab (pull.go:67). Wortlaut wie pull.go:69 ('the file here is not lost; to take the ref's state instead, move the file aside and pull again'). JSON-reason 'unsent' wie bei pull, nicht 'stale_file' (root.go:129).
- Empfehlung dazu: nur dann ueberschreiben, wenn die Bytes der Datei ein Stand sind, den der Ref schon einmal getragen hat (Repo.Had - gibt es nur auf dem Branch von K6BGB0, core/gitref/gitref.go dort). Grund: eine Handbearbeitung aendert updated-at nicht. Ohne diese Pruefung wuerde 'jaira note' sie still wegschreiben. Sonst Ablehnung mit Grund ('die Datei hat Aenderungen, die der Ref nie hatte') und Hinweis auf jaira pull. Kostet einen git-Aufruf, nur auf dem seltenen Weg 'Datei ist alt'.
- Der Hinweis 'erst nachgeholt' geht auf stderr ueber warnRef (internal/cli/refs.go:350): Text ohne --json, ein JSON-Objekt mit --json. Das JSON auf stdout bleibt, wie es ist. Inhalt wie bei pull (pull.go:79): Handle, was: <Lane, Zeit>, now: <Lane, Zeit>.
jaira fetch <id>:
- Ablehnen, eine Zeile, exit 2 wie heute, z.B. 'fetch takes no ticket id - it fetches every ref; to bring a ticket file here up to its ref, run jaira pull <id>'.
- Nicht annehmen: fetch <id> waere ein zweiter Weg neben pull <id> mit eigener Ausgabe. Und nach A gibt es kaum noch einen Grund, es zu tippen.
- Ort: Args in internal/cli/fetch.go:63. noArgs() (internal/cli/root.go:77) bleibt fuer alle anderen Befehle, wie es ist.
- **2026-10-26 19:20 · BeMuCa** — Brainstorm 4/4 - Fallen fuer pre-process:
- Neuer Dateiname: refresh schreibt bei geaendertem Titel unter neuem Namen und loescht den alten (refsync.go:1302-1312). Mutate schreibt am Ende auf 'path' (store.go:1474). Nach dem Nachholen muss path der neue sein, sonst liegen zwei Dateien mit derselben ID da. Archive und Logbook benutzen danach t.Path (store.go:318, :465) - dort das nachgeholte Ticket nehmen.
- Lock: das Nachholen laeuft in Mutate unter dem Ticket-Lock (store.go:1440). Es darf nichts rufen, das denselben Lock nimmt. Store.Load nimmt keinen (store.go:1174) - ok.
- Neu lesen: nach dem Nachholen die Datei unter dem Lock neu lesen und decodieren, erst dann fn anwenden.
- move: das Gate muss den nachgeholten Stand beurteilen, nicht die alte Datei (move.go:93-96; das ist der K1W2JR-Unfall mit --force). Die Stage-Mutate davor (move.go:80-91) holt selbst nach.
- Tests drehen sich um: stalefile_test.go:70 (TestMoveRefusesAFileOlderThanItsRefEvenWithForce) und :95 (TestANoteOnAStaleFileIsRefusedToo) erwarten heute die Ablehnung. Neu: Schreiben gelingt, Hinweis steht da, der alte Stand landet NICHT auf dem Ref. Dazu ein Test mit ungesendetem Schreibvorgang (Vorlage: core/refsync/refsync_test.go:853 TestPullLeavesAStaleFileWithAnUnsentWriteAlone).
- staleOnDisk (stalefile_test.go:18) stellt updated-at von Hand um - diese Bytes waren nie auf dem Ref. Mit der Had-Pruefung wird so eine Datei abgelehnt. Fuer den Erfolgsfall die alten Bytes unveraendert zurueckschreiben; der veraenderte Fall ist dann der Test fuer 'Aenderungen, die der Ref nie hatte'.
- K6BGB0 (signoff, nicht in master, Branch origin/feat/k6bgb0) aendert dieselben Zeilen: isStale wird die Methode y.isStale(file, ref, content) mit Gleichstand-Regel, refresh ruft sie (refsync.go:1295). Repo.Had gibt es nur dort. Auf feat/k6bgb0 aufbauen oder warten, bis es gemergt ist - sonst Konflikt.
- TUI: schreibt durch denselben Store und bekommt das Nachholen von selbst. Empfehlung: denselben Hinweis als Statuszeile (m.notify) zeigen; pre-process entscheidet.
- Release-Notiz noetig (core/release/notes/1K3RA8.md): Schreibbefehle verhalten sich anders, und die fetch-Meldung aendert sich.
- **2026-10-26 19:21 · BeMuCa** — Driver-Entscheidung zur offenen Frage aus Brainstorm 3/4 (Handbearbeitung):
- Dieses Ticket baut auf master. Repo.Had gibt es dort nicht (nur auf feat/k6bgb0, PR #91). Darum KEINE Had-Pruefung hier.
- Regel hier: abgelehnt wird nur, wenn die Datei einen ungesendeten Schreibvorgang traegt (y.Pending). Das ist dieselbe Grenze, die jaira pull heute schon hat.
- Eine Handbearbeitung an einer alten Datei kann damit ueberschrieben werden - wie heute bei jaira pull. Ticketdateien sind laut CLAUDE.md nicht von Hand zu bearbeiten. Der Hinweis nennt den ersetzten Stand (was/now).
- Nachfolger, sobald K6BGB0 auf master ist: das Nachholen lehnt Dateien ab, deren Bytes der Ref nie hatte (Repo.Had). Beim Maintainer nachfragen.
- Nicht auf isStale/refresh-Zeilen umbauen, die K6BGB0 auch aendert, ausser es geht nicht anders - Konflikt klein halten.
- **2026-10-26 19:24 · BeMuCa** — in-progress: Weg A gebaut. Store.BringUp (Refresher, optional) ersetzt Store.CheckFresh in Mutate/Archive/Logbook/move; Syncer.BringUp = bringUp ohne Fetch. FreshnessChecker bleibt als Fallback fuer Recorder ohne Refresher. Notice via Syncer.OnBroughtUp, nur in cli/refs.go gesetzt (TUI nil).
