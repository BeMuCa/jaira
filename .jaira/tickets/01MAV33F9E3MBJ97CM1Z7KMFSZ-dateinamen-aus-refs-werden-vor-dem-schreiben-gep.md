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
updated-at: 2026-12-27T08:26:38Z
assignee: Sascha
updated-by: Sascha
claimed-by: NVV6MG-1824703
claimed-at: 2026-12-27T06:31:25Z
executed-by: opus-5-6 medium
outcome-what: "Den Dateinamen eines Meilensteins auf der Platte bildet jetzt milestone.SafeFile: ein einfacher Name aus dem Ref bleibt, sonst entsteht einer aus dem lesbaren Teil und der ID; auch auf den Ref kommt nur ein solcher. Nichts wird uebergangen. Meilensteine und jaira pull schreiben nicht durch einen Link aus .jaira hinaus. Ein Ticket-Ref, dessen Inhalt eine andere Kennung traegt, ist kein Ticket. Eine alte Datei wird in ihren ID-Ref gemischt statt darueber geschrieben."
outcome-why: Beim Holen wurde vom Dateinamen nur die Endung geprueft.
outcome-resolves: "DoD 2, 3, 4, 6, 7 mit Tests belegt; 1 und 5 sind ersetzt. Geprueft: gleichzeitige Schreiber, Fehlerpfade, ungewoehnliche Eingaben, Rechte."
review-summary: "none"
round: 5
back-from: testing
back-by: lane
back-count: "0"
review-gaps: "none: gesucht nach vorhandener Pruefung (ValidID, boardNameRe, NormalizeName), keine passt fuer von Hand benannte Meilensteine; die Pruefung in RecordMilestone bleibt neben checkRef, weil logbook, restore und publishUnsent nur dort vorbeikommen"
test-verdict: "pass: affected tests green (rc=0), DoD 1-5 checked, binary run on a scratch board: skip named, link not followed, directory link exits 1 with nothing written, two fetches beside a create lose nothing"
hunt-verdict: "fail: ein Ref mit abgelehntem Namen laesst sich mit keinem Befehl reparieren, und Migrate verliert dabei eine alte Aenderung (bughunt at 71e00da04)"
question: ""
---

# Dateinamen aus Refs werden vor dem Schreiben geprueft

## Definition of Done

- [-] Ein Dateiname aus einem Ref gilt nur als einfacher Name ohne Pfadanteile, auch nicht mit Backslash oder Laufwerk (Windows); sonst wird der Eintrag uebergangen und einmal genannt; Test fuer Schreiben und Loeschen
  proof: ersetzt durch den Entwurf vom 2026-12-27: sicherer Name statt Uebergehen
- [x] Alle anderen Stellen, die einen Namen aus einem Ref zu einem Pfad machen (Tickets, Epics, Boards, Logbuch, Personen), sind geprueft und am Ticket mit Datei:Zeile genannt; was dieselbe Luecke hat, ist mit behoben
  proof: Notiz 'Stellen, die einen Namen aus einem Ref zu einem Pfad machen'; core/refsync/refsync.go ticketOf, TestARefThatCarriesAnotherIDIsNoTicket
- [x] Ein symbolischer Link am Ziel fuehrt das Schreiben nicht aus .jaira hinaus; Test
  proof: core/ticket/inboard.go InBoard, core/milestone/milestone.go WriteFile; TestALinkOutOfTheBoardIsReplacedNotFollowed, TestAMilestoneDirectoryThatLeadsOutOfTheBoardIsRefused, TestAPullDoesNotFollowALinkOutOfTheBoard
- [x] Echte Meilensteine mit Leerzeichen, Umlauten und umbenannte kommen unveraendert an; Test
  proof: TestRealMilestoneNamesArriveUnchanged (core/refsync/refname_test.go)
- [-] Regel: lieber ein von Hand seltsam benannter Meilenstein wird uebergangen und genannt, als dass eine Datei an unerwarteter Stelle geschrieben oder geloescht wird
  proof: ersetzt durch den Entwurf vom 2026-12-27: nichts wird uebergangen, der Name wird sicher gebildet
- [x] Ist ein Dateiname aus einem Ref kein einfacher Name (Pfadanteile, Backslash, Laufwerk, auf Windows Unzulaessiges), legt jaira den Meilenstein unter einem selbst gebildeten sicheren Namen ab; nichts wird uebergangen, geschrieben oder geloescht wird nur in .jaira/milestones; Test
  proof: core/milestone/safename.go SafeFile; TestSafeFile, TestAFileNameThatIsNotPlainGetsASafeOne (write, remove)
- [x] Ein Meilenstein, der so ankam, laesst sich normal aendern und umbenennen, und gleichzeitige Aenderungen zweier Leute daran bleiben beide erhalten; Test
  proof: TestAMilestoneWithASafeNameIsEditedAndRenamed, TestTwoChangesOfAMilestoneWithASafeNameAreBothKept (core/refsync/refname_test.go)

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
- **2026-12-27 07:09 · Sascha** — worked: critique on opus-5-6 medium (by jaira move)
- **2026-12-27 07:09 · Sascha** — worked: optimize on opus-5-6 medium (by jaira move)
- **2026-12-27 07:30 · Sascha** — waiting: Fehlersuche (jaira-role-bughunt) und letzter Testlauf (gitref, milestone, ticket, tui) since 07:30
- **2026-12-27 07:36 · Sascha** — bughunt: change: blocker: core/refsync/refsync.go:598 (CatchUpMilestones) - class: a milestone whose file name on its ref is refused is passed over silently by the catch-up, but the milestone command then writes on from the old local file with the ref's CURRENT SHA as lease (RecordMilestone, refsync.go:328), so the teammate's version is overwritten without a word - what lockAndMigrate's comment calls KWQCYZ; mergeRefused (refsync.go:1119) reads through the same refusal and gives up; example: a teammate renames a milestone by hand to 'Q4: launch' and adds a ticket, I have it as 'a' and run a milestone add: the push is accepted, their ticket and their name are gone from the ref; the fetch before it did list the milestone as skipped; ran: heavy go test -overlay (scratch test) ./core/refsync -run TestZLostUpdate: on the branch the ref holds only my ticket, on cdf07c5f6 both; fix idea: refuse the write of that milestone while its ref's name is refused
- **2026-12-27 07:36 · Sascha** — bughunt: change: core/milestone/migrate.go:183 - class: ErrOutsideBoard from one linked milestone file ends the whole walk instead of passing that file over, also in CatchUpMilestones (refsync.go:623), where it stops the edit of every other milestone (the release note announces that one for milestone commands); example: q4-<ID>.md is a link out of .jaira, it has no ref, and an old q4.md with an edit lies beside it: every fetch writes what the refs bring, then ends with the error, zz.md is never moved to its ID, publishUnsent never runs, and Skipped is empty; ran: scratch test TestZMigrateLink: error on both of two fetches on the branch, none on cdf07c5f6. No data lost
- **2026-12-27 07:36 · Sascha** — bughunt: pre-existing: core/refsync/refsync.go:438 - class: the branch for a rename mark of the name-keyed era trusts the file name on the ref without comparing it with the ref's key, unlike the ID branch above it, which checks ref.ID != key; blame: b54bb3a5e (before the ticket); ran: scratch test TestZMark, same result on the branch and on cdf07c5f6. Effect and example are in the hunt's report to the worker, not here
- **2026-12-27 07:36 · Sascha** — hunt report: 3 findings, 2 change (1 blocker), 1 pre-existing, all as notes on 7KMFSZ | read whole: core/gitref/gitref.go, core/refsync/refsync.go, core/milestone/milestone.go and migrate.go (and write.go), core/ticket/inboard.go, internal/cli/fetch.go, internal/tui/refs.go, the new tests; as a diff only: internal/tui/model.go, docs/COMMANDS.md | not checked: Windows and case-insensitive file systems (no machine here); the hunter saw the ticket's goal and context by mistake through one plain jaira show, so this hunt was not fully blind
- **2026-12-27 07:36 · Sascha** — bughunt: done at 87ff3ae37 - 3 findings (2 change, 1 pre-existing) in 6 modules, first hunt; concurrency, error paths, input, permissions checked; files: core/gitref/gitref.go core/milestone/migrate.go core/milestone/milestone.go core/refsync/refname_test.go core/refsync/refsync.go core/release/notes/7KMFSZ.md core/ticket/inboard.go docs/COMMANDS.md internal/cli/fetch.go internal/cli/fetchskipped_test.go internal/tui/model.go internal/tui/refs.go internal/tui/skipped_test.go
- **2026-12-27 07:37 · Sascha** — decision (worker 2026-12-27): alle drei Funde der Fehlersuche werden hier behoben, auch der aeltere: er betrifft genau das Ziel (ein Holen loescht nur, was jaira dort anlegen wuerde).
- **2026-12-27 07:37 · Sascha** — worked: testing on opus-5-6 medium (by jaira move)
- **2026-12-27 07:41 · Sascha** — Behoben nach der Fehlersuche: RecordMilestone stellt nichts ueber einen Ref, dessen Datei hier nicht gelesen wurde (gitref.ErrMilestoneFile; die Datei hier bleibt geaendert, der Befehl warnt). Migrate und CatchUpMilestones uebergehen eine verlinkte Datei und machen mit den anderen weiter. Ein Ref unter altem Namen gilt nur fuer <Name>.md (IncomingMilestones, file != key+.md). Tests: TestAnEditDoesNotOverwriteARefThatWasPassedOver, TestALinkedMilestoneDoesNotHoldUpTheOthers, TestACatchUpGoesOnPastALinkedMilestone, TestAnOldNameRefSpeaksForItsOwnFileOnly. Die Zeilennummern der ersten Stellen-Notiz sind dadurch verschoben: 419,480,562,635,1170,2035,2254,2329 in refsync.go.
- **2026-12-27 07:41 · Sascha** — worked: in-progress on opus-5-6 medium (by jaira move)
- **2026-12-27 07:41 · Sascha** — worked: critique on opus-5-6 medium (by jaira move)
- **2026-12-27 07:42 · Sascha** — worked: optimize on opus-5-6 medium (by jaira move)
- **2026-12-27 07:51 · Sascha** — bughunt: change: blocker: core/refsync/refsync.go:318 (RecordMilestone), with core/milestone/write.go:413 (saveAndRecord) - class: an edit whose ref write is refused stays in the local file with no queued entry, so once the ref is readable again nothing knows the edit was made from an older state, and one side is lost without a word; two ways: (1) the next milestone command overwrites the teammate's version: CatchUpMilestones takes the file for a hand edit and leaves it, and the write is leased on the current SHA; (2) the next jaira fetch overwrites the refused edit instead. Way 1 needs no fetch of files: Flush (refsync.go:1031) fetches the refs for any queued ticket write, and a sibling worktree shares them. Example: my edit is refused, the teammate adds a line and gives the file a plain name again, I run a second milestone edit: sent, their line is gone from the ref, no conflict reported; ran: heavy go test -overlay (scratch test) ./core/refsync -run TestZ: TestZEditAfterRepair (ref holds only my goal), TestZFetchAfterRepair (my goal gone from disk, no conflict); the Flush path is read, not run; fix idea: refuse before the file is saved, or put it back when the ref is refused, as logbook.go:440 does; the release note promises the change-the-file-only behaviour and would change with it
- **2026-12-27 07:51 · Sascha** — bughunt: change: core/refsync/refsync.go:706 - class: a milestone skipped both by IncomingMilestones (its old name ref) and by Migrate (its old file) is listed twice, identically, in jaira fetch, milestones_skipped and on the board; example: q4-<ID>.md is a link out of .jaira, the ref q4 and the file q4.md both carry edits; ran: scratch test TestZDouble: Skipped holds the same line twice. No data touched
- **2026-12-27 07:51 · Sascha** — hunt report: 2 findings, both change (1 blocker), as notes on 7KMFSZ | no module read whole this round; read as a diff since 87ff3ae37 with the surrounding functions: core/gitref/gitref.go, core/milestone/migrate.go, core/refsync/refsync.go, core/refsync/refname_test.go, core/release/notes/7KMFSZ.md | not checked: Windows and case-insensitive file systems (no machine here); not fully blind: the hunter ran one plain jaira show before reading the skill and saw the goal, outcome and notes of the ticket
- **2026-12-27 07:51 · Sascha** — bughunt: done at 465e0d904 - 2 findings (2 change, 0 pre-existing) in 5 modules, follow-up hunt; concurrency, error paths, input, permissions checked; files: core/gitref/gitref.go core/milestone/migrate.go core/milestone/milestone.go core/refsync/refname_test.go core/refsync/refsync.go core/release/notes/7KMFSZ.md core/ticket/inboard.go docs/COMMANDS.md internal/cli/fetch.go internal/cli/fetchskipped_test.go internal/tui/model.go internal/tui/refs.go internal/tui/skipped_test.go
- **2026-12-27 08:07 · Sascha** — worked: testing on opus-5-6 medium (by jaira move)
- **2026-12-27 08:09 · Sascha** — Behoben nach der zweiten Fehlersuche: Der Ref wird gefragt, bevor die Datei gespeichert wird (core/milestone/write.go checkRef, vor saveAll/saveAndRecord und in AdoptOld). Ein abgelehnter Befehl aendert nichts und endet mit Fehler; vorher blieb die Aenderung in der Datei und galt spaeter als auf dem neuen Stand gemacht. logbook und restore nehmen ihre Aenderung bei einem Fehler schon selbst zurueck. PassOver ist die eine Regel, wann ein Meilenstein uebergangen wird. Doppelt uebergangene werden einmal genannt. Tests: TestAnEditDoesNotOverwriteARefThatWasPassedOver, TestAnOldEditWaitsWhileTheIDRefIsPassedOver, TestALinkedMilestoneDoesNotHoldUpTheOthers.
- **2026-12-27 08:09 · Sascha** — worked: in-progress on opus-5-6 medium (by jaira move)
- **2026-12-27 08:09 · Sascha** — worked: critique on opus-5-6 medium (by jaira move)
- **2026-12-27 08:09 · Sascha** — worked: optimize on opus-5-6 medium (by jaira move)
- **2026-12-27 08:13 · Sascha** — bughunt: change: blocker: core/refsync/refsync.go:330 (CheckMilestoneRef), asked by core/milestone/write.go:426 (checkRef) and refsync.go:318 - class: once a milestone ref carries a refused file name, no jaira command can repair it, not even for the person who wrote it: Rename is refused by the same check, and renaming the file by hand changes nothing, because publishUnsent (refsync.go:768) skips an ID that has a ref. This build still puts such names on refs itself: publishUnsent, and by reading also Migrate (migrate.go:220), queue a hand-named file without checking the name. The error text and the release note both tell the reader to rename it, which does not work; example: a file 'Q4: launch-K3F9QZ.md' made by hand, jaira fetch publishes it, from then on it is skipped everywhere, and rename and edit are refused before and after a rename by hand; ran: heavy go test -overlay (scratch test) ./core/refsync -run TestZRepair: ref stays refused for good; on cdf07c5f6 the same rename succeeds and the ref gets the plain name; fix idea: do not queue a name that is not plain, and give the writer a way to put a plain name on a refused ref without losing what the ref holds
- **2026-12-27 08:13 · Sascha** — bughunt: change: blocker: core/milestone/migrate.go:206-219 (Migrate, no ID file here yet), reached through a refused ID ref - class: PassOver covers only the branch where an ID file lies here; without one Migrate moves the old file to its ID name although the ID ref is refused, queues nothing (HasMilestoneRef is true) and names the milestone as moved; once the ref has a plain name again the next fetch overwrites that file, and the old edit is gone without a conflict; example: q4.md with an added ticket, no q4-<ID>.md, ID ref refused; fetch, ref repaired, fetch: my ticket is gone, theirs is there; without the refused round the same fetch merges both; ran: scratch test TestZOldFetch on the branch (lost); on cdf07c5f6 the first fetch writes the ref's file and adopts the old edit; fix idea: leave the old file where it is and name it as skipped while the ID ref is refused
- **2026-12-27 08:13 · Sascha** — bughunt: pre-existing: core/milestone/migrate.go:206-219 - class: a milestone command run when the ID ref is in this tree but only the old file is on disk moves the old file to its ID and then writes it over the ref with the current SHA as lease; the ref's content is never merged (CatchUpMilestones leaves refs without an ID file to the fetch); example: refs fetched by a sibling worktree or a flush, q4.md here, a milestone edit: the teammate's ticket is gone from the ref, no conflict; blame: before the ticket; ran: scratch test TestZOldEdit, same result on the branch and on cdf07c5f6
- **2026-12-27 08:13 · Sascha** — hunt report: 3 findings, 2 change (both blocker), 1 pre-existing, all as notes on 7KMFSZ | core/milestone/write.go read whole (new to the change); as a diff since 465e0d904 with the surrounding functions: core/milestone/migrate.go, core/refsync/refsync.go, core/refsync/refname_test.go, core/release/notes/7KMFSZ.md | not checked: Windows and case-insensitive file systems (no machine here); not fully blind: the hunter ran one plain jaira show beside loading the skill and saw goal, outcome and notes
- **2026-12-27 08:13 · Sascha** — bughunt: done at 71e00da04 - 3 findings (2 change, 1 pre-existing) in 5 modules, follow-up hunt; concurrency, error paths, input, permissions checked; files: core/gitref/gitref.go core/milestone/migrate.go core/milestone/milestone.go core/milestone/write.go core/refsync/refname_test.go core/refsync/refsync.go core/release/notes/7KMFSZ.md core/ticket/inboard.go docs/COMMANDS.md internal/cli/fetch.go internal/cli/fetchskipped_test.go internal/tui/model.go internal/tui/refs.go internal/tui/skipped_test.go
- **2026-12-27 08:17 · Sascha** — decision (teamlead 2026-12-27): Entwurf geaendert. Alle Blocker der drei Runden kommen aus derselben Regel: ein Meilenstein mit unzulaessigem Namen wird uebergangen. Die Regel faellt weg. Der Dateiname auf der Platte kommt nicht mehr ungeprueft aus dem Ref: ist er kein einfacher Name, bildet jaira selbst einen sicheren aus dem, was es kennt (Kennung, bereinigter Name), und liest, mischt und schreibt den Meilenstein wie jeden anderen; der naechste Schreibvorgang bringt den sicheren Namen auf das Ref. Damit entfallen PassOver, Skipped, CheckMilestoneRef und ihre Meldungen, soweit sie nur dem Uebergehen dienen. Die Pruefung auf symbolische Links bleibt.
- **2026-12-27 08:19 · Sascha** — worked: testing on opus-5-6 medium (by jaira move)
- **2026-12-27 08:19 · Sascha** — decision (worker 2026-12-27): Dritte Rueckgabe aus testing. Ursache aller Funde seit Runde 1 ist, dass mit dem Namen auch der Inhalt des Refs abgelehnt wird: niemand kann ihn dann mehr zusammenfuehren. Die Sperren beim Schreiben (CheckMilestoneRef, checkRef) kommen wieder weg. Neu: abgelehnt wird nur der Name. Der Inhalt wird ueber sein Git-Objekt gelesen und gilt fuer die Datei, die jaira hier unter ihrem eigenen Namen schon hat; liegt keine hier, wird der Eintrag ganz uebergangen. Genannt wird er immer. Der naechste Meilenstein-Befehl setzt so den Ref wieder auf einen einfachen Namen, ohne etwas zu verlieren. Und jaira selbst legt keinen solchen Namen mehr auf einen Ref. DoD 1 bleibt im Wortlaut; ob 'uebergangen' so gemeint ist, bitte im Review ansehen.
- **2026-12-27 08:24 · Sascha** — Umbau nach der Teamlead-Entscheidung (sie gilt statt meiner von 08:19). Eine Stelle bildet den Namen: milestone.SafeFile(Schluessel, Name). ID-Ref: einfacher Name bleibt, sonst <bereinigter Name>-<ID>.md; Ref unter altem Namen: <Schluessel>.md, der Name im Ref zaehlt dort nicht. Eindeutig, weil die ID bzw. der Hash des Schluessels im Namen steht. Auch was jaira selbst schickt, geht durch SafeFile. Datei-Link aus .jaira hinaus: wird jetzt durch die echte Datei ersetzt (das Ziel bleibt unberuehrt), damit auch dafuer nichts uebergangen werden muss; massgeblich ist ohnehin der Ref. Ein Verzeichnis-Link hinaus bleibt ein Fehler.
- **2026-12-27 08:26 · Sascha** — Stand der Stellen nach dem Umbau (ersetzt die Zeilen der ersten Notiz): Name aus dem Ref -> 314,327,349,423,435,553,626,1128,1156,2022,2241,2316 in core/refsync/refsync.go; core/milestone/safename.go; core/milestone/milestone.go WriteFile. Die uebrigen Stellen der ersten Notiz sind unveraendert in Ordnung.
- **2026-12-27 08:26 · Sascha** — worked: in-progress on opus-5-6 medium (by jaira move)
