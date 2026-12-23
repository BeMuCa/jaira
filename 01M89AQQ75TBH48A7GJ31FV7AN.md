---
id: 01M89AQQ75TBH48A7GJ31FV7AN
title: "Windows-CI: TestSpawnOffsetLock wartet 5 Minuten nach einem getöteten spawn.sh"
status: done
ready: true
creator: Sascha
goal: "TestSpawnOffsetLock läuft auf windows-latest zuverlässig grün, oder der Test sagt, warum er dort nicht gilt."
context: |-
  TestSpawnOffsetLock (core/role/role_test.go:1801) fällt auf windows-latest mit: spawn.sh waited 5m after a killed spawn.sh: the lock outlived it.
  Gesehen: PR #260 (574VCW) zweimal hintereinander am 25.11.2026 (run 45609911982), vorher feat/mmkena run 45345857992 am 24.11. feat/pgxjg0 war am selben Tag grün - also Flake.
  Nicht von 574VCW: dort ändert spawn.sh nur --back und den discuss-Text.
  Master-CI fährt auf push nur Linux; Windows/macOS laufen nur auf PRs, darum sieht master grün aus.
  Unerklärt: warum genau ~300 s. Weder spawn.sh noch der Test hat diesen Timeout (flock -w 600). Verdacht: auf Windows (Git-Bash) gibt ein getöteter Prozess das flock-FD nicht sofort frei, oder ein Kindprozess hält es.
definition-of-done: Ursache der ~300 s Wartezeit gefunden und als Notiz am Ticket
tags:
  - ci
blocked-by: []
related: []
commits:
  - eb74f448d5f852b252db9e4b35085da0b0b5607d
created-at: 2026-11-25T12:26:22Z
updated-at: 2026-12-23T21:16:37Z
assignee: Sascha
updated-by: Sascha
claimed-by: NX2CFP-3431363
claimed-at: 2026-12-23T20:16:04Z
outcome-what: "TestSpawnOffsetLock toetet spawn.sh erst, wenn dessen Checkout-Hook laeuft, und prueft, dass der naechste Spawn fertig ist, bevor der Hook endet."
outcome-why: Der Kill traf auf Windows manchmal bash mitten im fork; das fork-Kind haelt dann den Lock 300 s (Cygwin FORK_WAIT_TIMEOUT).
outcome-resolves: "DoD 1, 3, 4 belegt; DoD 2 braucht den Pull Request. Geprueft: Nebenlaeufigkeit (Kill nie im fork), Fehlerpfade (Hook endet nach 60 s von selbst, Test wartet darauf), Pfade mit Leerzeichen und Windows, Rechte nicht betroffen."
review-summary: "Only the test TestSpawnOffsetLock changes, spawn.sh does not. Before, the test killed spawn.sh as soon as the worktree folder appeared, which on Windows can hit bash in the middle of starting git; the half-started child then keeps the lock for 300 s. Now the checkout hook writes a file when it starts, the test kills only after that, and then checks that the next spawn.sh finishes while the hook is still running. The 3 s limit is gone. At the end the test releases the hook and waits for it to finish. Checked in this review: 3 of 3 green on Linux; with 9>&- taken off 'git worktree add' the test fails as it should."
review-gaps: |-
  note: limit: the hook ends by itself after about 60 s, so a next spawn.sh slower than that would fail the test without a held lock; it takes seconds
  note: limit: spawn.sh itself is unchanged - on Windows a kill exactly while bash starts a child can still hold the lock up to 300 s, the next spawn waits (limit 600 s) and goes on
  note: elsewhere: core/role/role_test.go:1919 keeps a fixed 5 s limit on the "cannot open the lock" step, there before this change
test-verdict: "pass: go test ./... RC=0, go test -race -count=1 ./core/role RC=0, vet (Linux and Windows) and shipped manifest green at eb74f448d. TestSpawnOffsetLock 10x in a row green on real Windows 11 with Git Bash; failure path: without 9>&- it fails as it should; parallel spawns get different offsets. DoD 1, 3, 4 verified; DoD 2 (windows-latest) open: CI runs Windows only on a pull request"
hunt-verdict: "pass: bughunt done at eb74f448d, 0 change, 0 pre-existing"
review-verdict: "accept: DoD 1, 3 and 4 are met and no defect found; DoD 2 (3 green runs on windows-latest) is not proven yet and can only be proven on the pull request"
review-round: 1
review-verdict-gaps: |-
  note: edge: DoD 2 is still open - 3 green runs in a row on windows-latest need the pull request, ci.yaml runs Windows nowhere else; tick it from those runs before done
  note: limit: the hook ends by itself after about 60 s, so a next spawn.sh slower than that would fail the test without a held lock; it takes seconds
  note: limit: spawn.sh itself is unchanged - on Windows a kill exactly while bash starts a child can still hold the lock up to 300 s, the next spawn waits (limit 600 s) and goes on
  note: elsewhere: core/role/role_test.go:1919 keeps a fixed 5 s limit on the "cannot open the lock" step, there before this change
review-check: "1. In the repository run: go test ./core/role -run TestSpawnOffsetLock -count=3 -v  -> three lines '--- PASS: TestSpawnOffsetLock', a few seconds each.  2. Open the pull request for feat/1fv7an and wait for the three 'test (windows-latest ...)' jobs -> all green.  3. Press 'Re-run all jobs' on that run, wait, then do it once more -> the windows-latest jobs are green all three times and no log says 'the lock outlived it'.  4. Tick the open item: jaira dod 1FV7AN 2 --done --proof '<links of the three runs>' -> jaira show 1FV7AN lists no open definition-of-done item."
round: 3
back-from: signoff
back-by: person
back-count: 1
---

# Windows-CI: TestSpawnOffsetLock wartet 5 Minuten nach einem getöteten spawn.sh

## Definition of Done

- [x] Ursache der ~300 s Wartezeit gefunden und als Notiz am Ticket
  proof: Notiz 'Ursache bestaetigt'; Repro auf Windows: held for 5m0.1067481s; Kommentar in core/role/role_test.go TestSpawnOffsetLock
- [x] TestSpawnOffsetLock auf windows-latest 3 Läufe hintereinander grün
  proof: test (windows-latest 0/3) auf PR #305 dreimal hintereinander gruen, Paket core/role ok: https://github.com/BeMuCa/jaira/actions/runs/51424668725/job/158901953294 https://github.com/BeMuCa/jaira/actions/runs/51424668725/job/158912543315 https://github.com/BeMuCa/jaira/actions/runs/51424668725/job/158917533052
- [x] Der Test toetet spawn.sh erst, wenn der Checkout-Hook nachweislich laeuft, und prueft ohne feste Sekundengrenze, dass der naechste Spawn nicht auf den Hook wartet
  proof: core/role/role_test.go TestSpawnOffsetLock: waitFor(started) vor Process.Kill, danach Stat(ended) statt '> 3 s'
- [x] Gegenprobe: ohne 9>&- an 'git worktree add' faellt der Test weiterhin
  proof: Windows, spawn.sh ohne 9>&-: FAIL 'spawn.sh waited for the checkout hook of a killed spawn.sh'

## Options

- [ ] brainstorm
- [ ] planning

## Plan

<Steps, in order — filled in by the pre-process step, or by you.>

- [x] Ursache auf echtem Windows nachstellen und Haltezeit messen
- [x] TestSpawnOffsetLock auf Hook-Marken umstellen
- [x] Test unter Linux und auf Windows (Git Bash) laufen lassen, Gegenprobe ohne 9>&-

## Progress
- **2026-12-23 11:12 · Sascha** — Wieder aufgetreten am 2026-12-23 in PR #298 (test (windows-latest 0/3), Job 158525276546): role_test.go:1877, spawn.sh wartete 5m1.5s nach einem getoeteten spawn.sh. Der PR aendert spawn.sh nicht, die Ursache ist also aelter.
- **2026-12-23 16:29 · Sascha** — teamlead 2026-12-23: der Branch geht von upstream/master ab (mit #300 bis #302). Klein halten: findet die Jagd immer neue Faelle derselben Regel, die Regel verkleinern. Die Jagd laeuft nach dem letzten Code-Commit, ihre Notiz nennt den Kopf des Branches. Als letzter Schritt vor signoff: git fetch upstream, upstream/master hineinnehmen, scripts/shipped-history.sh --write. Tests mit nice -n 19 und GOMAXPROCS=4 go test -p 2, einzeln unter flock -o -w 1200 -E 75 /tmp/claude-1000/locks/heavy-tests.lock.
- **2026-12-23 16:31 · Sascha** — Verdacht mit Fundstelle: Cygwin/MSYS2 winsup/cygwin/fork.cc:32 FORK_WAIT_TIMEOUT = 300 s. Ein fork-Kind, dessen Elternprozess mitten im fork getoetet wird, wartet so lange auf ihn und haelt dabei das geerbte fd 9 (das 9>&- laeuft erst nach dem fork). Der Test toetet bash, sobald das Verzeichnis da ist - genau dann forkt bash fuer 'git worktree add'. Wird jetzt auf echtem Windows nachgestellt.
- **2026-12-23 16:32 · Sascha** — decision: nur der Test wird geaendert, nicht spawn.sh. Er toetet spawn.sh erst, wenn der Checkout-Hook laeuft (Marke vom Hook), also nie mitten in einem fork. Statt '< 3 s' prueft er, dass der naechste Spawn fertig ist, waehrend der Hook noch laeuft - keine Zeitgrenze, die unter Last kippt. Restfall in spawn.sh auf Windows: ein Kill genau im fork haelt den Lock bis 300 s; der naechste Spawn wartet das ab (Limit 600 s) und laeuft dann durch.
- **2026-12-23 16:42 · Sascha** — Ursache bestaetigt auf Windows (Git Bash 3.6.12): bash mit dem Lock auf fd 9, 8 ms nach dem mkdir getoetet -> der naechste perl-flock bekam den Lock nach 300,1 s. Das fork-Kind des getoeteten bash wartet FORK_WAIT_TIMEOUT (300 s, Cygwin fork.cc:32) auf sein Elternteil und haelt fd 9 offen. Trifft der Kill nicht den fork, sind es 0 s - darum Flake.
- **2026-12-23 16:47 · Sascha** — Gemessen: neuer Test 10x hintereinander gruen auf echtem Windows 11 mit Git Bash (je ~20 s), 3x gruen unter Linux bei Last 42. DoD 2 (windows-latest) bleibt offen: ci.yaml faehrt Windows nur auf Pull Requests, die 3 Laeufe gehen erst dort.
- **2026-12-23 16:48 · Sascha** — waiting: bug hunt (subagent) and full go test ./... behind the shared test lock since 17:48
- **2026-12-23 17:13 · Sascha** — waiting: bug hunt (subagent, its test run queues behind the shared test lock) since 18:13; full suite done, green
- **2026-12-23 17:21 · Sascha** — hunt report: 0 findings; TestSpawnOffsetLock 5/5 green on Linux at load ~37, and without 9>&- on 'git worktree add' (scratch copy) it fails with 'the lock outlived it' after 65 s | read whole: core/role/role_test.go, install.go, role.go, target.go, main_test.go; spawn.sh from line 200 on; reap_test.go only around its lock test; the other test files of core/role not read | not checked: Windows (no run there by this hunt). The hunter had read the whole ticket (goal, context, notes) before loading the role, so this was not a hunt without the ticket's story
- **2026-12-23 17:21 · Sascha** — bughunt: done at eb74f448d - 0 findings (0 change, 0 pre-existing) in 1 module, first hunt; concurrency, error paths, input, permissions checked; files: core/role/role_test.go
- **2026-12-23 17:22 · Sascha** — waiting: fresh review agent in its own tab since 18:22
- **2026-12-23 17:39 · Sascha** — review: done at eb74f448d
- **2026-12-23 17:40 · Sascha** — report: only TestSpawnOffsetLock changed: it kills spawn.sh once the checkout hook runs; cause of the 300 s found and reproduced on Windows; branch pushed at eb74f448d, upstream/master had nothing new, shipped-history --check green | signoff, context 156k of 1000k, cache warm 60 min after the last answer | open: DoD 2 (3 green windows-latest runs) needs the pull request, which a person opens
- **2026-12-23 20:15 · Sascha** — Given back from signoff: beheben:
- note: edge: DoD 2 is still open - 3 green runs in a row on windows-latest need the pull request, ci.yaml runs Windows nowhere else; tick it from those runs before done
angenommen:
- note: limit: the hook ends by itself after about 60 s, so a next spawn.sh slower than that would fail the test without a held lock; it takes seconds
- note: limit: spawn.sh itself is unchanged - on Windows a kill exactly while bash starts a child can still hold the lock up to 300 s, the next spawn waits (limit 600 s) and goes on
- note: elsewhere: core/role/role_test.go:1919 keeps a fixed 5 s limit on the "cannot open the lock" step, there before this change
- **2026-12-23 20:16 · Sascha** — cockpit: given back to a new worker - the old worker runs in no Herdr tab any more; branch feat/1fv7an is the ticket's worktree's, worktree /home/alex/projects/.worktrees/jaira-1fv7an; reports to this session (no parent session noted on the ticket)
- **2026-12-23 20:16 · Sascha** — waiting: windows-latest 0/3 of PR #305, run 51424668725 attempt 2 (attempt 1 green, job 158901953294) since 21:16
- **2026-12-23 20:20 · Sascha** — waiting: windows-latest 0/3 of PR #305, run 51424668725 attempt 3 (attempts 1 and 2 green, jobs 158901953294 and 158912543315) since 21:20
- **2026-12-23 20:29 · Sascha** — decision: straight from in-progress to signoff, as the teamlead asked: no code changed since review and bug hunt at eb74f448d. The review verdict and its DoD 2 note were written before the three runs; DoD 2 is now ticked. upstream/master (#303, #304) not merged in: all three runs tested the merge with it (48995fd68), and a merge would only move the reviewed head.
- **2026-12-23 20:29 · Sascha** — parent session: uds:/run/user/1000/cc-socks/4072.sock
- **2026-12-23 20:30 · Sascha** — report: no code changed; DoD 2 proven by three green windows-latest 0/3 runs in a row on PR #305 | signoff, context unknown | open: macOS never got a GitHub runner (cancelled in all attempts), so PR #305 shows a cancelled check; does not concern this ticket
- **2026-12-23 20:30 · Sascha** — report, context added: context 104k of 1000k, cache warm 60 min after the last answer
- **2026-12-23 21:07 · Sascha** — Given back from signoff: beheben:
- note: edge: DoD 2 is still open - 3 green runs in a row on windows-latest need the pull request, ci.yaml runs Windows nowhere else; tick it from those runs before done
angenommen:
- note: limit: the hook ends by itself after about 60 s, so a next spawn.sh slower than that would fail the test without a held lock; it takes seconds
- note: limit: spawn.sh itself is unchanged - on Windows a kill exactly while bash starts a child can still hold the lock up to 300 s, the next spawn waits (limit 600 s) and goes on
- note: elsewhere: core/role/role_test.go:1919 keeps a fixed 5 s limit on the "cannot open the lock" step, there before this change
- **2026-12-23 21:07 · Sascha** — cockpit: given back to nobody (no worker started) - herdr tab list failed: herdr-hc.sh: tab list incomplete: hc get gave no answer for t3cs; the tab state could not be read, so no worker started and nothing typed
- **2026-12-23 21:07 · Sascha** — teamlead 2026-12-23: PR #305 wurde von der Person um 21:06 UTC gemerged (81aec47d7), die Rueckgabe kam eine Minute spaeter ohne Grund und ohne Worker. Kein Code offen, alle Punkte der Definition of Done erfuellt; zurueck nach signoff, damit die Person annehmen kann.
- **2026-12-23 21:08 · Sascha** — teamlead 2026-12-23: die Notiz 'edge: DoD 2 is still open' aus review-gaps genommen, sie war ueberholt: windows-latest 0/3 war dreimal hintereinander gruen (Lauf 51424668725, Versuche 1 bis 3).
- **2026-12-23 21:16 · Sascha** — Accepted from signoff: angenommen:
- note: edge: DoD 2 is still open - 3 green runs in a row on windows-latest need the pull request, ci.yaml runs Windows nowhere else; tick it from those runs before done
- note: limit: the hook ends by itself after about 60 s, so a next spawn.sh slower than that would fail the test without a held lock; it takes seconds
- note: limit: spawn.sh itself is unchanged - on Windows a kill exactly while bash starts a child can still hold the lock up to 300 s, the next spawn waits (limit 600 s) and goes on
- note: elsewhere: core/role/role_test.go:1919 keeps a fixed 5 s limit on the "cannot open the lock" step, there before this change
- **2026-12-23 21:16 · Sascha** — cockpit: accepted by the person, signoff -> done
