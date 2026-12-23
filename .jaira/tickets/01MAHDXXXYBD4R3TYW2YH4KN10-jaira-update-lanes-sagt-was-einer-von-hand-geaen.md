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
updated-at: 2026-12-23T14:58:19Z
updated-by: Sascha
claimed-by: NX2CFP-644209
claimed-at: 2026-12-23T14:36:16Z
outcome-what: "jaira update --lanes names an edited lane only when a newer version of it ships, with its board and the new command 'jaira lanes diff <id> [--board]'. That command prints what jaira changed since the version the copy was made from, as a patch, and on stderr the git apply command that takes it over from any directory. The lane versions of every release are archived gzipped in core/shipped/lanes; scripts/shipped-history.sh writes and checks them."
outcome-why: "An edited lane was reported as skipped forever, whether or not it missed anything, so nobody saw a missing rule."
outcome-resolves: "DoD 1-6, see proofs. Hunt round 1 closed: an edited line of the current version stays quiet (swept over every line of every lane), the apply command works from any directory, the patch ignores the person's git diff config and carries the lane's line ends."
review-summary: "none"
round: 3
back-from: testing
back-by: lane
back-count: 1
review-gaps: "none: searched for an existing diff helper (gitrepo has only diffs against HEAD or /dev/null) and for an older-version archive (core/shipped has hashes only); normaliseLaneFile and boardLanes are reused, nothing orphaned"
test-verdict: "fail: suite green (go test ./... RC=0, 38 packages at f90889fa5), but the hunt's blocker is an unmet DoD 2"
hunt-verdict: "fail: bughunt done at f90889fa5, 4 change, 1 blocker: an edited line of the current lane is reported as a missing newer version"
---

# jaira update --lanes sagt, was einer von Hand geaenderten Lane gegenueber der ausgelieferten fehlt

## Definition of Done

- [x] Eine uebersprungene Lane wird mit Namen und Board genannt, dazu, dass die ausgelieferte Fassung neuer ist, und ein Befehl, der den Unterschied zeigt; Test
  proof: TestUpdateLanesNamesAnEditedLaneThatMissesANewerVersion, TestLanesDiffIsThePatchToTheShippedVersion, TestLanesDiffPrintsACommandThatWorksAnywhere (internal/cli/lanesdiff_test.go)
- [x] Eine von Hand geaenderte Lane, deren ausgelieferte Fassung sich nicht geaendert hat, erzeugt keine Meldung; Test
  proof: TestAnEditedLaneOfTheCurrentVersionIsNotMentioned, TestRefreshShippedIsQuietAboutAnEditOfTheCurrentVersion
- [x] Gilt fuer das Standardboard und benannte Boards, auch mit --dry-run; geschrieben wird an der Lane nichts; Test
  proof: TestUpdateLanesNamesAnEditedLaneThatMissesANewerVersion: default und video, mit und ohne --dry-run, Dateien bytegleich
- [x] Release-Note in core/release/notes/<ID>.md
  proof: core/release/notes/H4KN10.md
- [x] Annahmeregel: die Lane stammt von der veroeffentlichten Fassung ab, von der sie sich in den wenigsten Woertern unterscheidet; gemeldet wird nur, wenn eine aeltere nach Zeilen und nach Woertern naeher liegt als die heutige und mindestens die Haelfte ihrer Zeilen noch in der Lane steht. Im Zweifel schweigt es: eine Dauermeldung ohne Grund ist schlimmer als eine verpasste. Ein Test ueber die Klassen Zeile geaendert (jede Zeile jeder Lane), Zeilen geloescht, CRLF, creator-Zeile, von Hand uebernommen, ganz eigene Lane, leer
  proof: Origin in core/lane/refresh.go; TestOriginFollowsTheVersionTheEditWasMadeFrom, TestOriginIsQuietAboutAnyEditedLineOfTheCurrentVersion, TestOriginKnowsEveryReleasedVersion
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
- **2026-12-23 14:51 · Sascha** — critique: Runde 2: die drei Punkte sind behoben, sonst nichts.
- **2026-12-23 14:51 · Sascha** — testing: der Testlauf in Runde 2 vor dem critique lief nicht (Sperre nach 1200 s abgelaufen, tail verdeckte den Code); der volle Lauf jetzt deckt ihn. waiting: voller go test ./... und Bughunt-Agent since 15:51
- **2026-12-23 14:53 · Sascha** — bughunt: change: blocker: core/lane/refresh.go:114 (d < best in Origin) - class: an edit of the CURRENT version on a line that an older version lacks or has different makes the older version nearer, because the edited line costs 2 against current and 1 against the older one; the lane is then reported as missing a newer version it already has, with exit 3 on every update. Example: optimize as shipped today, only "max-rounds: 3" changed to "max-rounds: 5" (or the line deleted): "skipped ... a newer version ships", exit 3 on the second run too; "lanes diff optimize | git apply" ends in "patch does not apply", so nothing ends the notice except undoing the edit. A sweep changing or deleting each single line of every shipped lane hits only this line today; any release whose change is one line adds another. TestOriginFollowsTheVersionTheEditWasMadeFrom misses it because its changed line is one both versions have; ran: jaira lanes add optimize; sed max-rounds 3 to 5; jaira update --lanes (exit 3, twice)
- **2026-12-23 14:53 · Sascha** — bughunt: change: internal/cli/lanesdiff.go:34 (same line in README.md and core/release/notes/H4KN10.md) - class: the documented "jaira lanes diff <id> | git apply" run anywhere but in the root of the working tree that holds the board; the patch names paths from the root and git apply silently leaves out paths outside the current directory. Example: run in src/ of a repository with the board at its root: exit 0, no output, lane file unchanged (same md5), so the change looks taken over. In a linked worktree of a private board it fails loudly instead (No such file or directory, exit 1). Not marked blocker: the patch itself is right; ran: cd src && jaira lanes diff review | git apply (exit 0, file unchanged)
- **2026-12-23 14:53 · Sascha** — bughunt: change: core/gitrepo/textdiff.go:32 - class: git config that still shapes the patch although the comment says it is shut out; diff.context is not overridden (no -U3). Example: diff.context=0 in the global config: the patch has no context lines and git apply refuses it on an otherwise unedited old lane; ran: git config --global diff.context 0; jaira lanes diff review | git apply (exit 1, patch does not apply; exit 0 without the setting)
- **2026-12-23 14:53 · Sascha** — bughunt: change: internal/cli/lanesdiff.go:78 - class: a lane file with CRLF line ends in a repository without core.autocrlf; Origin ignores line ends, the patch is always LF, so the printed patch can never apply, while the help blames edits of the same lines. Example: an old review lane with only its line ends changed to CRLF is named as edited, and git apply refuses the patch. With core.autocrlf=true it applies; ran: sed s/$/\r/ on review.md; jaira lanes diff review | git apply (exit 1)
- **2026-12-23 14:53 · Sascha** — hunt report: 4 findings, all change, 1 of them a blocker, as notes on H4KN10 | read whole: core/shipped, scripts/shipped-history.sh, core/lane/refresh.go, core/gitrepo/textdiff.go, internal/cli lanesdiff.go, update.go, updatesetup.go; every archived .gz checked against the hash in its name; read as a diff only: README.md, docs/COMMANDS.md, internal/cli/tickets.go, updateauto_test.go; the other files of core/lane, core/gitrepo and internal/cli only where the call path led | not fresh eyes: the hunter printed the whole ticket (goal, context, notes) before the skill had loaded; Windows and the Go test suite were not run
- **2026-12-23 14:53 · Sascha** — bughunt: done at f90889fa5 - 4 findings (4 change, 1 of them a blocker, 0 pre-existing) in 5 modules, first hunt; concurrency, error paths, input, permissions checked; files: .gitattributes README.md core/gitrepo/textdiff.go core/lane/refresh.go core/lane/refresh_test.go core/release/notes/H4KN10.md core/shipped/history_test.go core/shipped/lanes.go core/shipped/lanes/backlog.0d7addf8b729a05a.md.gz core/shipped/lanes/blocked.42a119137a13a210.md.gz core/shipped/lanes/brainstorm.c244f36f541edcf0.md.gz core/shipped/lanes/critique.1a5497ad8cde416f.md.gz core/shipped/lanes/critique.37d32fbd2fe80053.md.gz core/shipped/lanes/critique.597c94e8138664ed.md.gz core/shipped/lanes/critique.7d3e33a062df131c.md.gz core/shipped/lanes/critique.9532957a8c333e69.md.gz core/shipped/lanes/critique.dabf76d9aa42f539.md.gz core/shipped/lanes/done.1d6320cdbc5e47e5.md.gz core/shipped/lanes/done.bae3e93afc7533c4.md.gz core/shipped/lanes/done.e17906f20ff914b7.md.gz core/shipped/lanes/human.672f47cd99b0c07f.md.gz core/shipped/lanes/in-progress.27f67d99ce9332b2.md.gz core/shipped/lanes/in-progress.4766a5d4739f4bc7.md.gz core/shipped/lanes/in-progress.62e41668f63c5603.md.gz core/shipped/lanes/in-progress.93e0d59858945614.md.gz core/shipped/lanes/in-progress.bb95dbf47f246880.md.gz core/shipped/lanes/in-progress.d3170152c9fb77c5.md.gz core/shipped/lanes/in-progress.e3eb5dfec3b72941.md.gz core/shipped/lanes/optimize.04212e036c61800c.md.gz core/shipped/lanes/optimize.430c375348fd618c.md.gz core/shipped/lanes/optimize.7118f4ba21aaff36.md.gz core/shipped/lanes/pre-process.659575a3123612d8.md.gz core/shipped/lanes/pre-process.9ea4cf853aa8a637.md.gz core/shipped/lanes/pre-process.aacc5039da9541eb.md.gz core/shipped/lanes/pre-process.bf873fe4d064498d.md.gz core/shipped/lanes/review.44fec037f7594d65.md.gz core/shipped/lanes/review.4aa88b5217c02cab.md.gz core/shipped/lanes/review.768daff4340c748e.md.gz core/shipped/lanes/review.9eac34beffc8eac8.md.gz core/shipped/lanes/review.ae89d798d9213e35.md.gz core/shipped/lanes/review.c47f111f15d65c85.md.gz core/shipped/lanes/review.d4ec71124a3c3459.md.gz core/shipped/lanes/review.d7c3299c16b800b8.md.gz core/shipped/lanes/review.e9ebd8a78680ce79.md.gz core/shipped/lanes/signoff.592326d745bd007b.md.gz core/shipped/lanes/testing.0b12cce56410588d.md.gz core/shipped/lanes/testing.39c281ab32c7f8ca.md.gz core/shipped/lanes/testing.77386c90f82cd529.md.gz core/shipped/lanes/testing.80d1c0b15fa88576.md.gz core/shipped/lanes/testing.8ca7a24ed296e0de.md.gz core/shipped/lanes/testing.be2e6669132c25c4.md.gz core/shipped/lanes/testing.d6a9528cf268a1f7.md.gz core/shipped/lanes/testing.ec553a06d261c426.md.gz core/shipped/lanes/testing.fd7239d62183ea99.md.gz core/shipped/lanes/todo.eecdbd58e5790c4a.md.gz docs/COMMANDS.md internal/cli/lanesdiff.go internal/cli/lanesdiff_test.go internal/cli/tickets.go internal/cli/update.go internal/cli/updateauto_test.go internal/cli/updatesetup.go scripts/shipped-history.sh
- **2026-12-23 14:58 · Sascha** — Alle vier bughunt-Funde behoben. Nur Zeilen zu zaehlen haelt eine geaenderte neue Zeile fuer eine aeltere Fassung; nur Woerter zu zaehlen haelt einen geloeschten Abschnitt dafuer. Deshalb muessen beide zustimmen. Bekannte Grenze: wer genau die Zeile loescht, die die letzte Fassung brachte, und sonst etwas aendert, hat dieselben Bytes wie eine geaenderte alte Lane und wird gemeldet.
