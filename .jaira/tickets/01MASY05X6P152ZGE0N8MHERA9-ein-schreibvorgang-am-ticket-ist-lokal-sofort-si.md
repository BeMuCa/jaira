---
id: 01MASY05X6P152ZGE0N8MHERA9
title: "Ein Schreibvorgang am Ticket ist lokal sofort sichtbar, auch ohne Netz"
status: critique
ready: true
creator: Sascha
goal: "Jeder Worktree eines Klons sieht eine Aenderung am Ticket sofort, auch offline; gesendet wird danach, und nichts Ungesendetes geht verloren, auch nicht neben aelteren jaira-Versionen."
context: |-
  Heute sieht das Board im Haupt-Checkout den Move eines Workers erst, wenn der Remote ihn angenommen hat. Ohne Netz sieht es ihn gar nicht.
  Zu bauen: der sofortige Stand liegt auf refs/jaira-local/tickets/<ID>. refs/jaira/tickets/<ID> bleibt wie heute der bestaetigte Stand.
  Ursache heute: publish in core/gitref/gitref.go bewegt den lokalen Ref erst nach dem Push. Bis dahin steht die Aenderung nur in der Outbox des einen Worktrees (core/outbox/outbox.go).
  Rahmen (Entscheidung Alex 2026-12-26, Weg B, Ticket AMJB8G): geschrieben wird ein Ticket nur auf seinem Ref, einer git-Referenz unter refs/jaira/. Die Datei unter .jaira/tickets/ ist nur noch ein Abzug davon.
  Warum die Refs so herum liegen: ein Versuch am 2026-12-26 mit den Releases 0.6.16, 0.7.0 und 0.7.2 (Zahlen und Befehle als Notiz auf AMJB8G).
  - Alte Versionen holen mit 'git fetch --prune +refs/jaira/*:refs/jaira/*'. Alles unter refs/jaira/, was der Remote nicht kennt, setzen sie zurueck oder loeschen es, ohne Meldung. Schon 'jaira list' loest das im Hintergrund aus.
  - Unter refs/jaira-local/ ging in keinem der Faelle etwas verloren.
  - Keine alte Version hat auf dem Remote einen fremden Stand ueberschrieben.
  Regeln aus dem Versuch:
  - Der Lease (der Stand, den der Push auf dem Remote erwartet) ist der Stand, auf dem die Aenderung aufbaut, nie der gerade bestaetigte. Sonst ueberschreibt der Push fremde Arbeit; im Versuch ist genau das passiert.
  - Ist der bestaetigte Ref kein Vorfahre des lokalen, sind beide auseinandergelaufen: zusammenfuehren, nicht pushen.
  - Der lokale Ref braucht eine eigene Aufraeumregel. 'jaira snapshot' loescht Refs gelandeter Tickets, davon weiss refs/jaira-local/ nichts.
  Nicht geprueft: ein Prototyp in Go (der neue Build war mit git-Befehlen nachgestellt), das Ref-Format reftable, Windows, zwei Schreiber im selben Moment, Milestones, Epics und Roads.
definition-of-done: "Ein Move im Worktree ohne Netz steht sofort im Board und in 'jaira list' des Haupt-Checkouts; ein Test baut den Fall"
tags:
  - concurrency
blocked-by: []
related: []
follows: 01M5GFB0CEC5NVDXHQWSAMJB8G
commits: []
created-at: 2026-12-26T19:42:17Z
updated-at: 2026-12-26T21:43:08Z
assignee: "Sascha"
updated-by: Sascha
claimed-by: NVV6MG-1669644
claimed-at: 2026-12-26T20:30:16Z
executed-by: opus-5-6 medium
outcome-what: "Ein Schreibvorgang am Ticket liegt sofort auf refs/jaira-local/tickets/<ID>, den alle Worktrees eines Klons lesen (core/gitref/local.go, core/refsync/local.go). Gesendet wird von dort, mit dem Stand als Lease, auf dem die Aenderung aufbaut. Laufen zwei Staende auseinander, werden Aenderungen an verschiedenen Feldern zusammengefuehrt, sonst wird abgelehnt und die Fassung aufgehoben. Ein abgelegtes Ticket gilt nur als gesendet, wenn das Remote genau seinen Text hat, sonst wird es gesagt."
outcome-why: "Das Board im Haupt-Checkout sah den Move eines Workers erst nach dem Push, ohne Netz gar nicht."
outcome-resolves: "DoD 1 bis 7, 9 und 10 mit Tests in core/refsync/local_test.go; elf Funde aus drei Jagden behoben, je mit Test. DoD 8 (Berks Ja) ist offen und Sache einer Person."
review-summary: none
review-gaps: "Runde 3: takeSent und der Zweig fuer abgelegte Dateien sind weg; nichts weiter zu kuerzen. Runde 2: queued und DropUnsent teilen sich waitingTrees. Gelassen: ofLostChain und hadBefore lesen beide hadCache, ein gemeinsamer Helfer wuerde laenger; der alte Sendeweg in send.go bleibt fuer Eintraege aelterer Builds."
test-verdict: "pass: Runde 3 auf 7ac735c92: refsync 161 Tests, merge, outbox, release mit -race, gitref, snapshot, journal, ticket (Auswahl), internal/cli (Ref-, Merge-, Logbook-Auswahl), tui, web, wintrap, role gruen; von Hand (Runde 1 und 2): offline, zwei Schreiber, Konflikt mit zweitem Klon, drop, Loeschen, Schreibfehler mit rc 1 ohne Verlust, 0.7.1 daneben. Ganze Suite: nicht gelaufen. DoD 8 offen: Berk"
hunt-verdict: "fail: bughunt done at 7ac735c92, 3 change, davon 2 Blocker"
round: 4
back-from: testing
back-by: lane
back-count: 3
---

# Ein Schreibvorgang am Ticket ist lokal sofort sichtbar, auch ohne Netz

## Definition of Done

- [x] Ein Move im Worktree ohne Netz steht sofort im Board und in 'jaira list' des Haupt-Checkouts; ein Test baut den Fall
  proof: core/refsync/local_test.go TestAMoveMadeOfflineShowsInEveryTreeAtOnce
- [x] Ein Test zeigt: fetch, list und snapshot eines alten Builds (Fetch mit --prune auf refs/jaira/*) im selben Klon verlieren keine ungesendete Aenderung und kein ungesendetes neues Ticket
  proof: core/refsync/local_test.go TestAnOlderFetchLosesNothingUnsent; von Hand mit jaira 0.7.1 (Notiz)
- [x] Der Lease ist der Stand, auf dem die Aenderung aufbaut; sind bestaetigter und lokaler Ref auseinandergelaufen, wird zusammengefuehrt statt gepusht; ein Test hat danach beide Aenderungen auf dem Remote
  proof: core/refsync/local_test.go TestChangesToDifferentFieldsAreBroughtTogether; Lease in core/refsync/local.go pushLocal
- [x] Zwei Prozesse, die dasselbe Ticket gleichzeitig schreiben, verlieren keine Aenderung; Test
  proof: core/refsync/local_test.go TestWritersInTwoTreesLoseNothing
- [x] Verschwindet der bestaetigte Ref (gelandet, geloescht), wird der lokale aufgeraeumt; traegt er Ungesendetes, bleibt er und jaira sagt es; Test
  proof: core/refsync/local_test.go TestALocalRefWhoseTicketIsGoneFromTheRemote
- [x] Eine Notiz am Ticket sagt, ob Milestones, Epics und Roads denselben Weg gehen oder vorerst nicht, mit Grund
  proof: Notiz 'Milestones, Epics und Roads' vom 2026-12-26
- [x] go test fuer die beruehrten Pakete gruen, mit -race; Release-Notiz unter core/release/notes/<ID>.md
  proof: -race: core/refsync, gitref, outbox, snapshot, merge, journal, ticket; ohne: internal/cli und internal/tui (Ref-Tests), core/epic, milestone, move; core/release/notes/MHERA9.md
- [ ] Nach master kommt das erst, wenn Berk dem Weg zugestimmt hat (Notiz am Ticket)
- [x] Zwei Aenderungen an verschiedenen Feldern werden zusammengefuehrt; haben beide Seiten dasselbe Feld oder den Text geaendert, gilt wie bisher: wer zuerst auf dem Remote war gewinnt, die andere Fassung wird aufgehoben und gemeldet (Regel: ein zweites Mal schreiben ist besser als still etwas ueberschreiben); Test fuer beide Faelle
  proof: TestChangesToDifferentFieldsAreBroughtTogether und TestAConflictWithAnotherMachineIsToldOnceAndRepeatingLosesNothing
- [x] Fehler auf halbem Weg: Abbruch zwischen Push und Aufraeumen, eine Outbox aus einem aelteren Build und ein geloeschter Worktree verlieren nichts und schicken nichts doppelt; Tests
  proof: TestASendKilledAfterThePushIsNotRepeated, TestALocalRefWithoutAnOutboxEntryIsSent, TestTwoWritesOfOneTicketBecomeOne, TestARefusedWriteOfARemovedTreeIsKept

## Options

- [ ] brainstorm
- [ ] planning

## Plan

<Steps, in order — filled in by the pre-process step, or by you.>

- [x] core/gitref: lokaler Ref refs/jaira-local/tickets/<ID> samt Basis, wirksamer Stand (lokal vor bestaetigt), Aufraeumen beim Fetch
- [x] core/ticket: Ticket-Sperre auch klonweit, damit Pruefen, Schreiben und Vormerken eines Tickets in allen Worktrees nacheinander laufen
- [x] core/merge: melden, welche Felder beide Seiten geaendert haben
- [x] core/refsync: Record schreibt den lokalen Ref; CheckFresh, Extra, Ahead und refresh lesen den wirksamen Stand
- [x] core/refsync: Senden vom lokalen Ref, Lease = Stand darunter, zusammenfuehren oder ablehnen, verwaiste und verschwundene Refs
- [x] Tests je DoD-Punkt, vorhandene Konflikt-Tests auf zwei Klone umstellen
- [x] CLI: verschwundener Ref mit Ungesendetem wird gemeldet und laesst sich wegwerfen; README, Release-Notiz, Notiz zu Milestones/Epics/Roads
- [ ] SA3BER einmischen, sobald es auf master ist

## Progress
- **2026-12-26 20:29 · Sascha** — Teamlead 2026-12-26: SA3BER (feat/sa3ber) aendert gerade auch core/refsync und core/gitref und kommt zuerst nach master. Also zuerst planen, dabei den Stand von feat/sa3ber lesen (Worktree ../.worktrees/jaira-sa3ber, nur lesen); gebaut wird auf master, nach dem Merge von SA3BER einmischen. Nach master erst, wenn Berk Weg B zugestimmt hat. AMJB8G liegt in done und wird mit diesem Branch abgelegt (jaira pull AMJB8G, jaira logbook AMJB8G), sobald Code committet wird.
- **2026-12-26 20:30 · Sascha** — parent session: uds:/run/user/1001/cc-socks/1916361.sock
- **2026-12-26 20:34 · Sascha** — Planung, Entscheidungen des Workers (2026-12-26), widersprechbar:
1) Die Outbox bleibt. Ihr Eintrag sagt, welcher Worktree geschrieben hat (Meldung, Ablehnung, Waiting); gesendet wird vom lokalen Ref. Grund: Milestones/Epics/Roads und Eintraege aelterer Builds brauchen sie weiter.
2) Der lokale Ref ist eine Kette, je Schreibvorgang ein Commit; er liegt neben refs/jaira-local/ticket-bases/<ID> = Stand auf dem Remote, auf dem die Kette aufbaut. Ohne die Basis liesse sich 'neu, nie gesendet' nicht von 'auf dem Remote geloescht' unterscheiden.
3) Zwei Worktrees eines Klons laufen nicht mehr auseinander: der zweite sieht den Stand des ersten sofort und wird wie heute bei einem aelteren File abgewiesen ('jaira pull', geht offline). Zusammengefuehrt wird nur gegen andere Klone und alte Builds.
4) Zusammengefuehrt wird nur, was sich nicht ueberschneidet. core/merge allein wuerde zwei claims nach Uhrzeit entscheiden, der spaetere naehme dem frueheren das Ticket still weg. Grenze: zwei Notizen von zwei Rechnern liegen beide im Text, das bleibt eine Ablehnung mit Kopie wie heute.
5) SA3BER gelesen: beruehrt Fetch (Wiederholung), Delete (deleteRef) und die Nachrichten in refsync.go, nicht die Schreib- und Sendewege. Kleine Konflikte in gitref.go zu erwarten.
- **2026-12-26 20:50 · Sascha** — Milestones, Epics und Roads gehen den Weg vorerst nicht. Milestones: sie sind Dateien im Repo, werden beim Fetch auf die Platte geschrieben und fuehren eine abgewiesene Aenderung schon zusammen (mergeRefused); ein zweiter Ref daneben waere ein dritter Stand. Epics und Roads: sie haben keine Datei, ihre ungesendete Fassung liegt in der Outbox des einen Worktrees und wird beim Senden zusammengefuehrt (rebaseRef). Verloren geht dort nichts, ein anderer Worktree sieht sie nur erst nach dem Senden. Wer das aendert, kann core/gitref/local.go nehmen, die Namen sind bisher nur fuer Tickets.
- **2026-12-26 20:51 · Sascha** — Gefunden beim Bauen: ein frisch angelegtes Ticket hat kein updated-at, und isStale gab dann kein Urteil. Mit dem gemeinsamen lokalen Ref haette ein zweiter Worktree die Aenderung des ersten still ueberschrieben. Jetzt entscheidet ohne Stempel die Historie des Refs, wie bei gleichem Stempel.
Bestehende Konflikt-Tests bauten den Konflikt zwischen zwei Worktrees eines Klons; den gibt es nicht mehr. Sie schreiben jetzt von einem zweiten Klon (elsewhere in send_test.go).
Mit der echten 0.7.1 in einem Wegwerf-Repo geprueft: offline move und create im Worktree, Liste im Haupt-Checkout zeigt beides; danach fetch, list, snapshot und note mit 0.7.1 im selben Klon, nichts verloren, Remote hat beides.
- **2026-12-26 20:58 · Sascha** — worked: in-progress on opus-5-6 medium (by jaira move)
- **2026-12-26 20:58 · Sascha** — critique: geprueft gegen die Planungsnotiz. Einfachere Form erwogen: die Outbox fuer Tickets ganz streichen. Bleibt, weil sie sagt, welcher Worktree zu benachrichtigen ist, und weil Eintraege aelterer Builds gesendet werden muessen. Der alte Sendeweg in send.go laeuft nur noch fuer solche Eintraege.
- **2026-12-26 20:58 · Sascha** — worked: critique on opus-5-6 medium (by jaira move)
- **2026-12-26 21:00 · Sascha** — worked: optimize on opus-5-6 medium (by jaira move)
- **2026-12-26 21:04 · Sascha** — bughunt: change: blocker: core/refsync/local.go:178 (mergeApart, rule in core/merge/merge.go mergeList) - class: a value taken out of a list field on one side only (tags, blocked-by, related, commits) comes back when the send merges it with another person's change of any other field; mergeList unions and does not report it in Contested, so the write counts as sent; example: bob removes tag 'wrong', ada changes the context, bob's flush says sent and the remote carries 'wrong' again; the other way round bob's goal edit undoes ada's removal the remote had accepted. mergeList is older, but until this change the send refused here instead of merging; ran: scratch tests with twoTrees, both directions, Setenv-free 'go test ./core/refsync -run TestZZ' (both fail)
- **2026-12-26 21:04 · Sascha** — bughunt: change: blocker: core/refsync/refsync.go:2099 (CheckFresh), core/refsync/local.go:242 and 252 (sendLocal) - class: a deletion waiting on the local ref reads as 'no ref', so a write from another worktree passes the freshness check and goes on top of it; sendLocal checks only OpWrite entries against the tip, so the delete entry then sends that write and is reported as sent; example: offline, worktree A runs delete, the main checkout changes the goal without a refusal, back online A's flush reports 'delete sent' and the ticket is still on the remote, no lost race on file; by reading, a delete queued by an older jaira over a local tip takes the same path; ran: scratch test (store.Delete in wt, Mutate in main, Flush in both, then for-each-ref on the remote: ref still there)
- **2026-12-26 21:04 · Sascha** — bughunt: change: blocker: core/snapshot/snapshot.go:278 (Drop) - class: dropping a ticket takes its local ref away but leaves the outbox entry, so a ticket the remote never had is created there by the next send; example: create a ticket offline, 'jaira snapshot --drop' reports success, the next flush reports write sent and the ticket is on the remote. Before this change Drop answered ErrNoRef for such a ticket; ran: scratch test (Runner.Drop, remove the file, go online, Flush: ref is on the remote)
- **2026-12-26 21:04 · Sascha** — bughunt: change: blocker: core/refsync/refsync.go:2675 (Ahead, via isStale at 2010) - class: a worktree that took over an unsent state keeps showing it after that state lost; only the writing tree has the Refused mark, and ofLostChain is asked in CheckFresh and refresh but not in Ahead; example: wt moves to in-progress, main pulls it, ada's move to blocked wins, wt's flush is refused: wt shows blocked, main shows in-progress with BehindRef=false until somebody writes or pulls there; ran: scratch test (Store.Newest in both trees after the refusal)
- **2026-12-26 21:04 · Sascha** — bughunt: change: blocker: core/refsync/local.go:191 (takeMerged) - class: a merged state reaches only a file under .jaira/tickets, so a ticket already filed in the logbook or archive keeps the unmerged version and nobody is told; the comment there relies on 'the next write says so', and a filed ticket has no next write; example: bob logs the ticket, ada changes the context, bob's flush says sent, the ref has ada's context and bob's logbook file, the one that lands in the branch, does not; the snapshot run deletes the ref once that file has landed (read, not run). Before this change the send was refused and told; ran: scratch test (Logbook, elsewhereSets context, Flush, read the filed file)
- **2026-12-26 21:04 · Sascha** — hunt report: 5 findings, 5 change, all blockers, all as notes on MHERA9 | read whole: core/gitref (non-test), core/refsync refsync.go local.go send.go lost.go, core/outbox outbox.go track.go, core/merge, core/snapshot, internal/cli/fetch.go, internal/tui/refs.go; core/ticket/store.go only its write, lock, filing and lookup parts; read as a diff: README.md, the release note; test files only local_test.go and the top of send_test.go | not checked: a real older jaira binary beside this one, Windows locks, a remote over a real network, the full test suite; the hunter saw the ticket's goal and part of its context before reading the role, so the eyes were not fully fresh
- **2026-12-26 21:04 · Sascha** — bughunt: done at 8c104700e - 5 findings (5 change, 0 pre-existing) in 7 modules, first hunt; concurrency, error paths, input, permissions checked; files: README.md core/gitref/gitref.go core/gitref/local.go core/merge/merge.go core/refsync/behind_test.go core/refsync/local.go core/refsync/local_test.go core/refsync/refsync.go core/refsync/refsync_test.go core/refsync/send.go core/refsync/send_test.go core/refsync/symlink_test.go core/release/notes/MHERA9.md core/snapshot/snapshot.go core/ticket/store.go internal/cli/fetch.go internal/cli/lostraces_test.go internal/cli/resend_test.go internal/tui/refs.go
- **2026-12-26 21:05 · Sascha** — worked: testing on opus-5-6 medium (by jaira move)
- **2026-12-26 21:17 · Sascha** — Jagd auf 8c104700e, fuenf Blocker, alle an der Ursache behoben: (1) mergeList uebernimmt eine Liste, die nur eine Seite geaendert hat, ganz, Entfernungen inklusive; haben beide sie geaendert und kommt etwas Entferntes zurueck, steht das in Contested. Listen unter unbekannten Schluesseln fielen still weg, jetzt wie external. (2) Eine wartende Loeschung ist ein eigener Stand: ein anderer Worktree wird abgewiesen, der loeschende selbst darf weiterschreiben. Eine Loeschung aus einem aelteren Build nimmt nur einen Stand mit, den dieser Worktree hatte. (3) snapshot --drop raeumt auch die Outbox jedes Worktrees (DropUnsent). (4) Ahead fragt nach der verlorenen Kette. (5) Eine abgelegte Datei bekommt den zusammengefuehrten Stand, auch wenn ein anderer Worktree gesendet hat.
Folge von (1): der git-Merge-Treiber haelt einseitige Entfernungen jetzt auch ein, so wie sein Kommentar es schon sagte.
Umgebung: /tmp (tmpfs, 7,9 GB) ist voll; Tests von internal/cli liefen deshalb mit TMPDIR unter ~/.cache.
- **2026-12-26 21:17 · Sascha** — worked: in-progress on opus-5-6 medium (by jaira move)
- **2026-12-26 21:17 · Sascha** — critique, Runde 2: gelesen nur f8bfd4c17 gegen die fuenf Funde; jeder an der Ursache behoben, kein neuer Einwand.
- **2026-12-26 21:17 · Sascha** — worked: critique on opus-5-6 medium (by jaira move)
- **2026-12-26 21:18 · Sascha** — worked: optimize on opus-5-6 medium (by jaira move)
- **2026-12-26 21:18 · Sascha** — needs you: /tmp (tmpfs, 7,9 GB) ist voll, 6,3 GB davon Scratchpads unter /tmp/claude-1001/s; Tests fallen dort mit 'no space left on device' aus. Fremde Ordner habe ich nicht angefasst.
- **2026-12-26 21:18 · Sascha** — waiting: zweite Fehlersuche auf f8bfd4c17 (Agent Bug hunt MHERA9 round 2) since 21:18
- **2026-12-26 21:21 · Sascha** — bughunt: change: blocker: core/merge/merge.go:326 (mergeList) - class: a list field (tags, blocked-by, related, commits) that one side holds as something other than a list reads as empty, because the error of Doc.List is dropped; since the one-side rule, that empty list replaces the good one and nothing is reported in Contested or Conflicts; example: base and ours 'tags: [a, b]', theirs hand-edited to 'tags: urgent', ours changed only the goal: the merge says 'tags: []', so both versions of the tags are gone; the git merge driver takes the same path. At 8c104700e the same input kept [a, b]; ran: scratch test on merge.Merge (tags: [] at f8bfd4c17, [a, b] with merge.go of 8c104700e laid over)
- **2026-12-26 21:21 · Sascha** — bughunt: change: blocker: core/refsync/local.go:199 (takeMerged, takeSent) - class: filing is not a field, so a lane change somebody else made to a ticket that is being filed here merges cleanly and is written into the filed file; example: ticket in done, bob logs it, ada moves it back to in-progress before bob's send: the flush reports sent, no lost race is on file, and bob's logbook file now says 'status: in-progress', which 'jaira logbook' itself refuses (not_terminal). Once that file lands, the snapshot run takes the ref away by id alone (Landed, reap; read, not run), so ada's reopened ticket leaves the board. The state before this ticket refused that send and told bob (read); ran: scratch test (setLane done, Logbook, elsewhereSets status, Flush, read the filed file), with and without a commits stamp
- **2026-12-26 21:21 · Sascha** — bughunt: change: blocker: core/refsync/local.go:199 and 228 (takeMerged, takeSent), with inTree in core/refsync/send.go:285 - class: a filed file is looked for only below the sending process's own board root; a worktree without .jaira/tickets uses the main checkout's board and outbox but files into its own .jaira/logbook (Store.branchRoot), so a send from the main checkout, or from a third tree through inTree, does not find it, settles the entry and nothing brings the file up later; example: worktree wt2 logs the ticket while the remote is out of reach, ada changes the context, the main checkout sends: reported sent, the ref has ada's context, the file in wt2/.jaira/logbook, the one that lands, does not. Sent from wt2 itself it works; ran: scratch test (ticket.Discover in a worktree without a tickets directory, Logbook, elsewhereSets, Flush from wt2: ok, from main: fails; through inTree read, not run)
- **2026-12-26 21:21 · Sascha** — hunt report: 3 findings, 3 change, all blockers, all as notes on MHERA9 | read whole: internal/cli/snapshot.go (new to the change); read as a diff since 8c104700e with the functions around it: core/merge, core/refsync (local.go, refsync.go), the release note, merge_test.go, local_test.go | not checked: the snapshot run removing the reopened ticket's ref, a real older jaira binary, Windows, the full test suite; the hunter ran 'jaira show' on the ticket before reading the role and so saw its goal, context and notes: the eyes were not fresh
- **2026-12-26 21:21 · Sascha** — bughunt: done at f8bfd4c17 - 3 findings (3 change, 0 pre-existing) in 4 modules, follow-up hunt; concurrency, error paths, input, permissions checked; files: README.md core/gitref/gitref.go core/gitref/local.go core/merge/merge.go core/merge/merge_test.go core/refsync/behind_test.go core/refsync/local.go core/refsync/local_test.go core/refsync/refsync.go core/refsync/refsync_test.go core/refsync/send.go core/refsync/send_test.go core/refsync/symlink_test.go core/release/notes/MHERA9.md core/snapshot/snapshot.go core/ticket/store.go internal/cli/fetch.go internal/cli/lostraces_test.go internal/cli/resend_test.go internal/cli/snapshot.go internal/tui/refs.go
- **2026-12-26 21:21 · Sascha** — worked: testing on opus-5-6 medium (by jaira move)
- **2026-12-26 21:28 · Sascha** — Jagd auf f8bfd4c17, drei Blocker, zwei mit derselben Ursache: die Ergaenzung der abgelegten Datei. Sie ist ganz wieder draussen (takeSent weg). Stattdessen traegt der Outbox-Eintrag eines abgelegten Tickets 'filed' (outbox.MarkFiled); solange so einer in irgendeinem Worktree wartet, wird nicht zusammengefuehrt, sondern abgewiesen und gesagt, wie vor diesem Ticket. Dritter Fund: eine Liste, die jemand von Hand zu etwas anderem gemacht hat, gilt nicht mehr als leer (mergeOpaque).
- **2026-12-26 21:28 · Sascha** — worked: in-progress on opus-5-6 medium (by jaira move)
- **2026-12-26 21:28 · Sascha** — critique, Runde 3: nur die Antwort auf die drei Funde gelesen; die Ursache ist entfernt statt bewacht, kein Einwand.
- **2026-12-26 21:28 · Sascha** — worked: critique on opus-5-6 medium (by jaira move)
- **2026-12-26 21:28 · Sascha** — worked: optimize on opus-5-6 medium (by jaira move)
- **2026-12-26 21:28 · Sascha** — waiting: dritte Fehlersuche auf 7ac735c92 (Agent Bug hunt MHERA9 round 3) since 21:28
- **2026-12-26 21:31 · Sascha** — bughunt: change: blocker: core/refsync/local.go:246 (sendLocal, l.Tip empty), with tidyLocal in core/gitref/local.go - class: a filing that does not change the ticket's text never reaches the Filed check in mergeLocal: the fetch at the start of the send drops the local ref, because its text equals the confirmed one, and after that fetch the entry counts as sent, because the remote's history holds its text; example: a lane with 'holds' (TrimLane, no commits stamp) files a done ticket that was sent before, ada has moved it back to in-progress on the remote and this clone has not fetched that: the flush reports sent, no lost race is on file, and the filed file, which lands in the branch, still says done. The same with her context. 'jaira logbook <id>' stamps updated-at first and is not hit. Before this ticket the write was refused and told; ran: scratch test (TrimLane with holds 1, elsewhereSets, FlushAll), silent at 7ac735c92, one lost race told at f632334c1
- **2026-12-26 21:31 · Sascha** — bughunt: change: blocker: core/refsync/refsync.go:293 (RecordFiled) and core/refsync/local.go:162 (waitingTrees) - class: the Filed mark is found only in trees that have a file in the waiting directory, and that is written in Flush, not when the ticket is filed; a send from another tree in between sees no entry (queued says no as well), takes the ref for an orphan and merges it; example: a worktree files a ticket and is killed before its flush, or 'jaira logbook --all' is still running, ada changes the context, the main checkout flushes: it merges, the worktree's own flush then reports sent, nobody is told and the filed file lacks ada's context. Needs that timing or a kill. TestAFiledTicketIsNotMerged flushes once after filing and so does not see it; ran: scratch test (setLane, Logbook, elsewhereSets, main FlushAll, wt FlushAll without a flush in between), silent at 7ac735c92, told at f632334c1
- **2026-12-26 21:31 · Sascha** — bughunt: change: core/merge/merge.go:139 (isList) - class: a list field with nothing behind the colon (null) counts as not a list, since Doc.List errors on it, so additions on both sides are a conflict now where they were a union; example: base 'blocked-by:', ours [01BBB], theirs [01CCC]: conflict on blocked-by with only 01BBB in the field, before the ticket both were in it. Nothing is lost, theirs is parked in conflict-theirs-blocked-by; jaira itself writes [], so it takes a hand edit; ran: scratch test on merge.Merge at 7ac735c92 and f632334c1
- **2026-12-26 21:31 · Sascha** — hunt report: 3 findings, 3 change, 2 of them blockers, all as notes on MHERA9 | read whole: core/outbox/outbox.go and track.go (outbox.go is new to the change); read as a diff since f8bfd4c17 with the functions around it: core/merge/merge.go, core/refsync/local.go, refsync.go, their tests | not checked: core/outbox/adopt.go with a Filed entry, a real older jaira binary, Windows, the full test suite; the second blocker was run as a sequence, not with two live processes; the hunter ran 'jaira show' on the ticket before reading the role and so saw its goal, context and notes: the eyes were not fresh
- **2026-12-26 21:31 · Sascha** — bughunt: done at 7ac735c92 - 3 findings (3 change, 0 pre-existing) in 4 modules, follow-up hunt; concurrency, error paths, input, permissions checked; files: README.md core/gitref/gitref.go core/gitref/local.go core/merge/merge.go core/merge/merge_test.go core/outbox/outbox.go core/refsync/behind_test.go core/refsync/local.go core/refsync/local_test.go core/refsync/refsync.go core/refsync/refsync_test.go core/refsync/send.go core/refsync/send_test.go core/refsync/symlink_test.go core/release/notes/MHERA9.md core/snapshot/snapshot.go core/ticket/store.go internal/cli/fetch.go internal/cli/lostraces_test.go internal/cli/resend_test.go internal/cli/snapshot.go internal/tui/refs.go
- **2026-12-26 21:33 · Sascha** — worked: testing on opus-5-6 medium (by jaira move)
- **2026-12-26 21:33 · Sascha** — Dritte Rueckgabe aus testing. Die Pruefung auf abgelegte Tickets beim Zusammenfuehren kommt weg: sie musste raten, ob irgendwo abgelegt wurde, und kam je nach Zeitpunkt zu spaet; daraus kamen die Funde der zweiten und dritten Jagd. Statt dessen eine Regel an der Stelle, an der ueber den Eintrag entschieden wird: er gilt nur als gesendet, wenn das Remote genau seinen Text hat, sonst wird es gesagt. Der Zaehler der Rueckgaben bleibt stehen (3 von 3): eine vierte entscheidet der Teamlead oder eine Person.
- **2026-12-26 21:43 · Sascha** — worked: in-progress on opus-5-6 medium (by jaira move)
