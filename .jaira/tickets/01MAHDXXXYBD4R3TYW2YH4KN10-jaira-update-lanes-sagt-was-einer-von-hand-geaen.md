---
id: 01MAHDXXXYBD4R3TYW2YH4KN10
title: "jaira update --lanes sagt, was einer von Hand geaenderten Lane gegenueber der ausgelieferten fehlt"
status: critique
ready: true
creator: Sascha
assignee: Sascha
goal: "Wer eine Lane von Hand geaendert hat, erfaehrt beim Update, dass die ausgelieferte Fassung inzwischen mehr kann, und wie er es uebernimmt."
context: |-
  Was falsch ist: 'jaira update --lanes' ueberspringt eine von Hand geaenderte Lane und sagt nur 'skipped'. Dass ihr dadurch eine neue Regel fehlt, sieht niemand.
  Beleg: auf einem Board fehlte in der Review-Lane deshalb seit 0.6.2 die Regel fix-now (R2X4TJ). Mehrere Tickets kamen am 23.12.2026 wegen Kleinigkeiten aus signoff zurueck, die sonst vorher geschlossen worden waeren.
  Klein halten: nicht den Text deuten. Es genuegt, was sich seit der Fassung geaendert hat, von der die Lane abstammt, etwa die Release-Notes dazu oder ein Diff-Befehl zum Kopieren.
  Gilt auch fuer Lanes unter .jaira/boards/<name>/lanes.
definition-of-done: "Eine uebersprungene Lane wird mit Namen und Board genannt, dazu, dass die ausgelieferte Fassung neuer ist, und ein Befehl, der den Unterschied zeigt; Test"
tags:
  - lanes
blocked-by: []
related: []
commits: []
created-at: 2026-12-23T12:27:31Z
updated-at: 2026-12-23T14:50:58Z
updated-by: Sascha
claimed-by: NX2CFP-644209
claimed-at: 2026-12-23T14:36:16Z
outcome-what: "jaira update --lanes names an edited lane only when a newer version of it ships, with its board and the new command 'jaira lanes diff <id> [--board]'. That command prints what jaira changed since the version the copy was made from, as a patch git apply takes. The lane versions of every release are archived gzipped in core/shipped/lanes; scripts/shipped-history.sh writes and checks them."
outcome-why: "An edited lane was reported as skipped forever, whether or not it missed anything, so nobody saw a missing rule."
outcome-resolves: "DoD 1-6, see proofs. Critique round 1 closed: archive step of the script simplified (25s to 8s, same 47 files), trimEOL gone, comments wrapped. Checked by hand with the review lane of v0.6.3 on a board in a subdirectory: named, git apply took the diff, own line kept, then quiet."
review-summary: "scripts/shipped-history.sh keep_lane: Temp-Datei, zweite Hash-Rechnung und zweiter trap sind unnoetig; der Dateiname kommt schon aus hashed|archived, gzip direkt dorthin, und nur Lane-Blobs hashen. core/gitrepo/textdiff.go trimEOL: strings.TrimRight reicht. core/lane/refresh.go, internal/cli/update.go: Kommentare umbrechen."
round: 2
back-from: critique
back-by: lane
back-count: 1
---

# jaira update --lanes sagt, was einer von Hand geaenderten Lane gegenueber der ausgelieferten fehlt

## Definition of Done

- [x] Eine uebersprungene Lane wird mit Namen und Board genannt, dazu, dass die ausgelieferte Fassung neuer ist, und ein Befehl, der den Unterschied zeigt; Test
  proof: TestUpdateLanesNamesAnEditedLaneThatMissesANewerVersion (internal/cli/lanesdiff_test.go), TestLanesDiffIsThePatchToTheShippedVersion
- [x] Eine von Hand geaenderte Lane, deren ausgelieferte Fassung sich nicht geaendert hat, erzeugt keine Meldung; Test
  proof: TestAnEditedLaneOfTheCurrentVersionIsNotMentioned, TestRefreshShippedIsQuietAboutAnEditOfTheCurrentVersion
- [x] Gilt fuer das Standardboard und benannte Boards, auch mit --dry-run; geschrieben wird an der Lane nichts; Test
  proof: TestUpdateLanesNamesAnEditedLaneThatMissesANewerVersion: default und video, mit und ohne --dry-run, Dateien bytegleich
- [x] Release-Note in core/release/notes/<ID>.md
  proof: core/release/notes/H4KN10.md
- [x] Annahmeregel: die Lane stammt von der veroeffentlichten Fassung ab, mit der sie die meisten Zeilen teilt; gemeldet wird nur, wenn eine aeltere naeher liegt als die heutige und mindestens die Haelfte ihrer Zeilen noch in der Lane steht. Gleichstand oder eine ganz eigene Lane schweigt: eine Dauermeldung ohne Grund ist schlimmer als eine verpasste. Ein Test ueber die Klassen Zeile geaendert, Zeilen geloescht, CRLF, creator-Zeile, von Hand uebernommen, ganz eigene Lane, leer
  proof: Origin in core/lane/refresh.go; TestOriginFollowsTheVersionTheEditWasMadeFrom, TestOriginKnowsEveryReleasedVersion
- [x] Eine Fassung, die ein Release-Tag ausgeliefert hat und die im Binary fehlt, laesst scripts/shipped-history.sh --check scheitern; Test
  proof: TestLaneVersionsOfEveryTagAreArchived (core/shipped/history_test.go)

## Options

- [ ] brainstorm
- [x] planning

## Plan

<Steps, in order — filled in by the pre-process step, or by you.>

- [x] scripts/shipped-history.sh: --write legt jede von einem v*-Tag ausgelieferte Lane-Fassung als core/shipped/lanes/<id>.<sha>.md.gz ab, --check verlangt sie; Test in history_test.go
- [x] core/shipped: Versions(id) liest sie; core/lane: Abstammung bestimmen, Refreshed bekommt Newer; Klassentest
- [x] jaira lanes diff <id> [--board]: Unterschied Abstammung -> ausgeliefert, mit git apply uebernehmbar
- [x] Meldungen in update --lanes, --dry-run, --json und in der Zeile nach dem Upgrade; aktuelle geaenderte Lane schweigt; Tests
- [x] Hilfe, README, docs/COMMANDS.md, Release-Note

## Progress
- **2026-12-23 14:35 · Sascha** — teamlead 2026-12-23: der Branch geht von upstream/master ab. Klein halten. Die Person arbeitet am Rechner: Tests mit nice -n 19, GOMAXPROCS=4 go test -p 2, einzeln unter flock -o -w 1200 -E 75 /tmp/claude-1000/locks/heavy-tests.lock.
- **2026-12-23 14:36 · Sascha** — parent session: uds:/run/user/1000/cc-socks/4072.sock
- **2026-12-23 14:38 · Sascha** — decision: woher die Lane stammt, steht nirgends. Git-Historie der Lane scheidet aus: private Boards (Standard nach jaira init) haben keine. Ein Merker beim Schreiben scheidet aus: schon geaenderte Lanes haetten keinen. Deshalb liegen die ausgelieferten Lane-Fassungen aller Release-Tags gezippt im Binary (~45 Dateien, ~100 KB), und die naechste gilt als Abstammung. Wer den neuen Text von Hand uebernimmt, liegt damit der heutigen naeher und wird nicht mehr gemeldet.
- **2026-12-23 14:38 · Sascha** — decision: neuer Befehl 'jaira lanes diff <id> [--board <name>]' zeigt, was sich von der Abstammung zur ausgelieferten Fassung geaendert hat, ohne die eigenen Aenderungen dazwischen. Eine geaenderte, aber aktuelle Lane wird nicht mehr genannt und macht auch keinen Exit 3 mehr.
- **2026-12-23 14:44 · Sascha** — critique: scripts/shipped-history.sh keep_lane: Temp-Datei, zweite Hash-Rechnung und zweiter trap sind unnoetig; der Dateiname kommt schon aus hashed|archived, gzip direkt dorthin, und nur Lane-Blobs hashen. core/gitrepo/textdiff.go trimEOL: strings.TrimRight reicht. core/lane/refresh.go, internal/cli/update.go: Kommentare umbrechen.
- **2026-12-23 14:46 · Sascha** — waiting: Test-Sperre heavy-tests.lock, dann core/shipped, core/lane, core/gitrepo (Hintergrundlauf dieser Session) since 15:46
