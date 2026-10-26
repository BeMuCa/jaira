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
updated-at: 2026-10-26T20:14:00Z
assignee: BeMuCa
updated-by: BeMuCa
claimed-by: fix-1K3RA8
claimed-at: 2026-10-26T19:12:16Z
outcome-what: "Schreibbefehle (Mutate, Archive, Logbook, move) holen eine Ticketdatei hinter ihrem lokalen Ref selbst nach (Store.BringUp, Syncer.BringUp, kein Netz), melden das auf stderr mit was/now und schreiben dann; 'jaira fetch <id>' lehnt in einer Zeile ab und nennt 'jaira pull <id>'."
outcome-why: "Jede Ablehnung mit 'pull zuerst' kostete eine Runde, und Agenten rieten dabei 'jaira fetch <id>'; das Nachholen im Store nimmt die ganze Klasse weg, fuer jeden Schreibbefehl und die TUI."
outcome-resolves: "DoD 1: Datei hinter dem Ref wird nachgeholt und beschrieben, Tests bauen den Fall (stalefile_test.go). DoD 2: ungesendeter Schreibvorgang bleibt Ablehnung mit Grund (reason unsent), Datei unberuehrt (refsync_test.go). DoD 3: fetch <id> sagt in einer Zeile pull <id>. DoD 4: Release-Notiz geschrieben; race-Suite laeuft vor dem PR."
review-summary: "Ein Schreibbefehl auf einer Ticketdatei hinter ihrem lokalen Ref lehnt nicht mehr ab: er schreibt erst die Bytes des Refs ueber die Datei, dann seine Aenderung. Store.Mutate holt unter dem Ticket-Lock nach (core/ticket/store.go:1488); Archive, Logbook und move (core/move/move.go:96) rufen Store.BringUp, das den Lock selbst nimmt. Syncer.bringUp (core/refsync/refsync.go:1262) ist refresh ohne Fetch; pull fetcht weiter und ruft dieselbe Funktion. Datei mit ungesendetem Schreibvorgang bleibt unberuehrt: exit 3, reason unsent, kein Verweis auf pull. Hinweis auf stderr ('<H> was behind its ref and was brought up before writing' + was/now), mit --json ein Objekt brought_up auf stderr; TUI still. Entfernt: CheckFresh, StaleError, FreshnessChecker, ErrStale, reason stale_file. jaira fetch <id> lehnt in einer Zeile ab (exit 2) und nennt jaira pull <id>. Release-Notiz: drei Zeilen, Format stimmt."
round: 3
review-gaps: |-
  1. DEFEKT: Nachgeholt wird erst in Mutate; Pruefungen davor lesen die alte Datei, der Schreibvorgang landet auf einem ungeprueften Ref-Stand. Mit Binary gegen Basis 13aaa578 nachgestellt (Basis lehnt in allen drei ab): a) logbook: done-Pruefung liest die alte Datei (internal/cli/logbook.go:293), Ticket landet im Logbuch mit status in-progress; auch logbook --all, FileLane/TrimLane (core/ticket/trim.go:91, :161, :176); Store.Logbook (store.go:480) prueft nach dem Nachholen nicht neu. b) claim: ClaimActive liest die alte Datei (internal/cli/claim.go:136, --release :111); Session B bekommt den Claim von A ohne --steal. c) move --what/--why/--resolves: guardOutcome liest die alte Datei (internal/cli/flow.go:120); Outcome des Implementers wird schon beim Staging ersetzt, auch wenn das Gate danach ablehnt. Fix: nachholen, wo der Befehl das zu pruefende Ticket liest (nach s.Load in logbook.go:256, flow.go:56, claim.go:101, oder gemeinsamer Helfer); Store.Logbook/Archive lehnen ab, wenn das Nachholen die Lane geaendert hat; je ein Test.
  2. Klein: core/role/builtin/jaira-role-pr/SKILL.md:193-197 sagt 'jaira logbook refuses an older file' - stimmt nicht mehr (pull vor logbook bleibt richtig, nur die Begruendung ist falsch).
  3. Klein: Kommentar ueber TestPullBringsAStaleFileUpToItsRef (internal/cli/stalefile_test.go:146-148) spricht noch von 'the refusal'.
  4. Bekannt, kein Befund gegen diesen Diff: ein Schreibvorgang, der das Rennen verlor, fliegt aus der Outbox (core/outbox/outbox.go:476-480, Meldung 'your file is unchanged'); ist der Stempel des Gewinners spaeter, ersetzt der naechste Schreibbefehl die Datei jetzt ohne pull. Laut Driver-Entscheidung bis Repo.Had (K6BGB0) so gewollt; Folge-Ticket fehlt.
  5. DoD 4: Release-Notiz ok; go test ./... -race offen, laeuft vor dem PR.
test-verdict: "pass: gates green (gofmt/vet/build, race on refsync/ticket/move/cli), DoD 1-3 verified by named tests and proof lines, scratch binary shows bring-up notice, pure --json, unsent refusal (exit 3, reason unsent), fetch <id> one line rc=2"
review-verdict: "Zurueck nach in-progress. DoD 1-3 fuer sich erfuellt und mit dem Binary geprueft. Aber die Aenderung hebelt drei Schutzregeln aus, die die Ablehnung bisher deckte: logbook legt ein Ticket ab, das auf dem Ref nicht in done steht (internal/cli/logbook.go:293, core/ticket/store.go:480); claim nimmt einen laufenden Claim einer anderen Session ohne --steal (internal/cli/claim.go:136); move --what ersetzt den Outcome einer anderen Lane (internal/cli/flow.go:120). Widerspricht dem Ziel (abgelehnt wird, wenn Ueberschreiben etwas verlieren wuerde). Fix: nachholen bevor der Befehl prueft; Lane in Store.Logbook/Archive nach dem Nachholen pruefen; Tests fuer alle drei Faelle. DoD 4: race-Suite offen, mit Absicht."
review-round: 2
review-check: "Wird nach dem Fix neu geschrieben. Stand Runde 1: Binary bauen (go build -o /tmp/j1k3/jaira ./cmd/jaira), Wegwerf-Board mit lokalem Bare-Remote unter /tmp/j1k3, HOME/JAIRA_HOME=/tmp/j1k3/home, JAIRA_NO_FETCH=1; Datei mit cp auf alten Stand zuruecksetzen und updated-at per sed vordatieren; dann note -> Hinweis 'was behind its ref and was brought up before writing' + was/now; fetch <H> -> eine Zeile mit 'jaira pull <H>', exit 2; Remote wegschieben, note, Remote zurueck, vordatieren, note -> exit 3 'has not been sent', Datei unberuehrt. Volle Schritte im Review-Bericht (Driver-Scratchpad)."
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
- [x] Runde 3: Helfer in internal/cli (z.B. loadForWrite(s, id) = s.Load + s.BringUp). Jede s.Load-Stelle in einem Schreibbefehl pruefen (flow.go:56, claim.go:101, logbook.go:256 und :395, checklist.go, tickets.go, tags.go, archive.go, ...): speist das geladene Ticket eine Pruefung oder den Schreibvorgang, den Helfer nehmen; Liste der Stellen mit Entscheidung in eine Notiz
- [x] Runde 3: Store.Logbook und Store.Archive lehnen ab (nichts abgelegt, Lane auf dem Ref genannt), wenn BringUp die Lane geaendert hat - deckt logbook --all, FileLane/TrimLane (core/ticket/trim.go)
- [x] Runde 3: Tests fuer die drei Review-Faelle (logbook auf done-Datei mit Ref in in-progress lehnt ab; claim auf Datei ohne Claim mit Ref claimed-by A lehnt ohne --steal ab; move --what auf alter Datei mit Ref in review und Outcome lehnt ab und laesst den Outcome auf dem Ref stehen)
- [x] Runde 3: core/role/builtin/jaira-role-pr/SKILL.md:193-197 Begruendung korrigieren (logbook lehnt keine alte Datei mehr ab; pull vor logbook bleibt, weil pull fetcht); Kommentar ueber TestPullBringsAStaleFileUpToItsRef (internal/cli/stalefile_test.go:146-148) korrigieren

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
- **2026-10-26 19:30 · BeMuCa** — Driver: Commit 5562a3c8 traegt Code und Ticket. Der Move nach critique wurde vom Ref zunaechst abgewiesen (Ref stand auf dem letzten Schreibvorgang des in-progress-Agenten, 19:26:39); kein Outbox-Eintrag blieb liegen. Diese Notiz schickt den Stand neu.
- **2026-10-26 19:37 · BeMuCa** — critique: two findings, back to in-progress.
- (1) refsync.go:1299 bringUp loads the ticket again via y.Store.Load(id); in the CLI that is a scan of every ticket file's frontmatter (Load -> resolve -> idIndex, no header cache outside the TUI) on every write, twice more for a move. Fix: bringUp takes the decoded file; refresh keeps its Store.Load (the earlier critique on 4QED6Y wanted Store.Load there) and passes it in; Syncer.BringUp passes t. The plan's 'bringUp(id, path)' was a sketch, not a decided trade-off, and the isStale/Pending lines K6BGB0 edits stay untouched.
- (2) store.go:259 the FreshnessChecker fallback cannot run: Syncer is the only Recorder with CheckFresh and is matched as Refresher first. So CheckFresh, StaleError, FreshnessChecker, ErrStale and root.go's stale_file case are orphans of this change. Remove them (user rule: remove what your change made unused); move CheckFresh's yardstick and clock-skew paragraph onto Syncer.BringUp. The K6BGB0 cost is one modify/delete hunk; its ErrStale tests need rewriting on merge either way, because they assert the refusal this ticket removes. The note 'Konflikt klein halten' is honoured.
- Left alone: the re-read in Store.BringUp (store.go:250-258). The same ReadFile/ParseDoc/Decode is inline in Load, in the filed lookup and in Mutate, there is no helper, and it runs only on the brought-up path.
- Left alone: OnBroughtUp is the same func-field pattern as IsMine (refsync.go:51, set in refs.go:39); plan step 5 settles nil for the TUI.
- Left alone: the inline fetch Args matches archive.go:33 and logbook.go:74; Brainstorm 3/4 keeps noArgs() for the rest.
- Left alone: the unsent hint text in core follows StaleError.Error, and Brainstorm 3/4 asked for pull.go:69's wording.
- Left alone: auto bring-up, the unsent refusal and no Had guard (Brainstorm 3/4, Driver-Entscheidung).
- For review, not a design question: move.go:96, Archive and Logbook now write the file outside the per-ticket lock, the same way pull's refresh already does.
- **2026-10-26 19:38 · BeMuCa** — Driver zu critique (L5, mit in Runde 2): move.go:96, Archive und Logbook rufen Store.BringUp ausserhalb des Ticket-Locks - und BringUp SCHREIBT jetzt (vorher las CheckFresh nur). Ein paralleles Mutate auf dasselbe Ticket kann so zwischen Load und WriteAtomic seinen Stand schreiben und einreihen, der dann von den Ref-Bytes ueberschrieben wird; der naechste Schreibvorgang reiht dann einen Stand ohne diese Aenderung ein. Fix: exportiertes Store.BringUp nimmt s.lock(id) selbst; Mutate (haelt den Lock schon) ruft eine unexportierte Variante. Der Lock ist nicht reentrant.
- **2026-10-26 19:40 · BeMuCa** — in-progress Runde 2: bringUp nimmt das dekodierte Ticket (kein Load mehr im Schreibweg; nur refresh laedt nach dem Fetch). Entfernt: CheckFresh, StaleError, FreshnessChecker, ErrStale, stale_file-Case, Fallback in Store.BringUp; stateOf bleibt (wird von bringUp genutzt). Lock-Check: s.lock(id) hat nur einen Ticket-Aufrufer (Mutate); alle anderen Lock(name)-Aufrufer nehmen Namen (milestone, epic, tags), nie eine Ticket-ID. Keine Mutate-Closure ruft Move/Archive/Logbook; Reject, StampCommits und Trim rufen Mutate und Archive/Logbook nacheinander, nie geschachtelt. Kein Deadlock-Pfad gefunden. Exportiertes Store.BringUp nimmt den Lock, Mutate ruft bringUp.
- **2026-10-26 19:44 · BeMuCa** — critique 2: nothing left, review-summary none.
- Round-1 (1) addressed: bringUp takes the decoded ticket (core/refsync/refsync.go:1262); only refresh loads, after its fetch (:1252).
- Round-1 (2) addressed: CheckFresh, StaleError, FreshnessChecker, ErrStale and stale_file are gone; no reference left outside .jaira history; go build ./... and go vet on core/ticket, core/refsync, core/move, internal/cli are clean.
- L5 addressed: exported Store.BringUp takes the ticket lock (core/ticket/store.go:226-236); Mutate calls bringUp under its own lock (:1491).
- Checked, left alone: Store.BringUp judges a ticket loaded before the lock (core/move/move.go:75, Archive store.go:330, Logbook :474). A write landing in that gap is a Mutate, which writes and queues under the same lock, so it is Pending when BringUp gets the lock, and the Pending check refuses instead of overwriting. Worst case: a needless 'unsent' refusal that names the pre-lock state; running the command again goes through. Losing a write would need the other command's whole flush to finish, and be rejected, inside that gap. Not a DoD break, so by the lane rule for later passes not a finding. If review wants it closed: re-read t.Path under the lock in Store.BringUp, as Mutate does (store.go:1474-1486).
- Left alone, wording only: store.go:207 still says a Refresher 'can do more than refuse a stale file'; no Recorder refuses any more.
- **2026-10-26 20:08 · BeMuCa** — Driver zu review (Runde 1): Befund 1 stimmt - Pruefungen VOR Mutate lesen die alte Datei (logbook done-Check, claim ClaimActive, move guardOutcome). Mit dem Binary gegen Basis 13aaa578 nachgestellt (Review-Bericht). Fix in Runde 3: (a) ein Helfer in internal/cli, der s.Load + s.BringUp macht, an jeder Stelle eines Schreibbefehls, deren geladenes Ticket eine Pruefung oder den Schreibvorgang speist; (b) Store.Logbook und Store.Archive lehnen ab, wenn das Nachholen die Lane geaendert hat - deckt logbook --all und FileLane/TrimLane (core/ticket/trim.go), die aus einer Liste waehlen. Befund 2/3 (SKILL.md-Begruendung, Testkommentar) mit. Befund 4 (Race-Verlierer fliegt aus der Outbox, naechster Schreibbefehl ersetzt ihn) bleibt Frage an den Maintainer, kein Code hier.
- **2026-10-26 20:12 · BeMuCa** — in-progress Runde 3: Helfer loadForWrite(s,id) = Load+BringUp (internal/cli/flow.go). Stellen, Entscheidung: HELFER: flow.go move (nur ohne --dry-run, der schreibt nichts), claim.go:101 (inkl. --release), logbook.go logbookOut (Load, dann BringUp getrennt, damit ein BringUp-Fehler nicht als 'kein Ticket' zum Milestone-Zweig faellt), logbook.go Milestone-Mitglieder (Load, bei Fehler weiter, dann BringUp), checklist.go:132 (unknown_lane-Pruefung), tickets.go set:1037 (dito), tags.go:316 (dito), archive.go:76 und reject.go:52 (speisen StampCommits, das t.Commits als Union schreibt - ein alter Stand wuerde Ref-Commits droppen). BLEIBT Load: delete.go (loescht nur, schreibt keine alten Bytes), resume.go:133 (Anzeige), release.go:104 (Datei ohne Ref, nichts nachzuholen), sync.go:285 (syncOwned, nur lesen; :318/:379 schreiben via Mutate, das holt selbst nach), mergedriver.go:210 (liest Konflikt-Felder der Arbeitsdatei, Nachholen wuerde sie ueberschreiben), session.go:63, tickets.go:164/233, refs.go:240 (nur ID aufloesen). show/list/next unberuehrt. Store.Logbook/Archive: bringUpInLane lehnt ab, wenn BringUp die Lane aendert (ticket.ErrLaneChanged, exit 3 reason lane_changed). Sackgasse: Store.BringUp im Helfer fuer --dry-run waere ein Schreiben gewesen, darum dort s.Load.
