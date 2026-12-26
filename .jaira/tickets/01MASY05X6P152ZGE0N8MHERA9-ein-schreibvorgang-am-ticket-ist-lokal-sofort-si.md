---
id: 01MASY05X6P152ZGE0N8MHERA9
title: "Ein Schreibvorgang am Ticket ist lokal sofort sichtbar, auch ohne Netz"
status: testing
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
updated-at: 2026-12-26T21:00:14Z
assignee: "Sascha"
updated-by: Sascha
claimed-by: NVV6MG-1669644
claimed-at: 2026-12-26T20:30:16Z
executed-by: opus-5-6 medium
outcome-what: "Ein Schreibvorgang am Ticket liegt sofort auf refs/jaira-local/tickets/<ID>, den alle Worktrees eines Klons lesen (core/gitref/local.go, core/refsync/local.go). Gesendet wird von dort, mit dem Stand als Lease, auf dem die Aenderung aufbaut. Laufen zwei Staende auseinander, werden Aenderungen an verschiedenen Feldern zusammengefuehrt, sonst wird abgelehnt und die Fassung aufgehoben. Die Ticket-Sperre gilt klonweit."
outcome-why: "Das Board im Haupt-Checkout sah den Move eines Workers erst nach dem Push, ohne Netz gar nicht."
outcome-resolves: "DoD 1 bis 7, 9 und 10 mit Tests in core/refsync/local_test.go; geprueft: Nebenlaeufigkeit, Fehler auf halbem Weg, alte Builds, geloeschter Worktree. DoD 8 (Berks Ja) ist offen und Sache einer Person."
review-summary: none
review-gaps: "listHashes in core/gitref/gitref.go liest jetzt ueber refs() (war doppelt); HadNewest nutzt HadAt; tidyLocal liest den Blob nur noch einmal je Seite und nur, wenn die Historie nicht reicht. Gelassen: der alte Sendeweg in core/refsync/send.go, er sendet Eintraege aelterer Builds."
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
