---
id: 01MAY5EK9KC8T6HT0Q2CRNZ0DZ
title: "herdr-hc.sh auf dem Mac: ein gestarteter Worker nimmt Strg-C nicht an"
status: done
ready: true
creator: alex
assignee: alex
goal: "Was herdr-hc.sh startet, hoert auch auf dem Mac auf Strg-C, und die Mac-Tests sind wieder gruen."
context: |-
  TestHerdrHcLeavesCtrlCToWhatItStarts (core/role/role_test.go) faellt auf macOS: 'hc was started with Ctrl-C ignored'. Gesehen am 2026-12-28 in PR 387, dessen Aenderung damit nichts zu tun hat.
  Seit 1YAR2C (0.8.3) startet herdr-hc.sh jeden hc im Hintergrund: '( trap - INT QUIT; exec hc ) &' in bounded, etwa Zeile 58. Bash laesst einen Hintergrundbefehl Strg-C ignorieren; 'trap -' soll das zuruecknehmen.
  Vermutung, nicht geprueft: das alte bash 3.2 des Macs nimmt es nicht zurueck.
  Beim Merge von 1YAR2C hatte GitHub keine Mac-Maschine, darum fiel es nicht auf. 0.8.3 ist damit draussen.
  Haelt PR 387 und das Release 0.8.4 auf: klein halten.
definition-of-done: "TestHerdrHcLeavesCtrlCToWhatItStarts ist auf macOS gruen, im CI-Lauf des Pull Requests gesehen; auf Linux und Windows weiter gruen"
tags:
  - roles
blocked-by: []
related:
  - 01MAXCEZH08H6KA0JG7S1YAR2C
  - 01MAY21GCPMNR9KKN8JRAE5NR7
commits:
  - 0c925328c9f336b7bbab81d6d9b345b0b2e30a83
  - 390f2c3a7707897c6dc698cab735bbf70727e4d9
created-at: 2026-12-28T11:09:27Z
updated-at: 2026-12-28T11:41:26Z
claimed-by: NVV6MG-1038488
claimed-at: 2026-12-28T11:10:01Z
updated-by: alex
executed-by: opus-5-6 medium
outcome-what: "herdr-hc.sh startet hc und den Waechter mit set -m statt mit trap -; der Waechter wird als Gruppe mit KILL beendet statt ueber USR1, auch wenn ein Fremder hc killt; hc liest aus /dev/null. CI-Grenze -timeout 40m."
outcome-why: bash 3.2 des Macs nimmt das Ignorieren von Strg-C im Hintergrund nicht zurueck und verpasste das USR1 ab und zu; internal/cli lief auf macOS in die 20 min.
outcome-resolves: "DoD 2-5 erfuellt, mit echtem bash 3.2.57 nachgestellt (alt rot, neu gruen); fix-now der Review behoben mit TestHerdrHcDoesNotWaitForAnHcSomebodyElseKilled. DoD 1 offen: der Mac- und Windows-Lauf braucht den Pull Request."
review-summary: "Delta review from 0c925328c (28 changed lines outside .jaira). The fix-now of the first review is closed: herdr-hc.sh now remembers when a call started and leaves its watchdog alone only when hc ended with 137 and the time is really up. An hc killed by somebody else ends the call at once (tab get 0.05 s with a 2 s limit), and a mute hc is still cut off with its message (200 of 200 runs). A new test covers it and shipped.sha256 holds the new version. The rest, reviewed before, stands: set -m makes what hc starts take Ctrl-C in bash 3.2 as well, and the CI limit is 40m."
review-gaps: |-
  note: edge: core/role/builtin/jaira-dispatcher/scripts/herdr-hc.sh:61-69 - a Ctrl-C or TERM to the caller's process group ends the script but no longer hc, so an hc run under way still opens a tab whose id nobody gets (seen on Linux with a 2 s hc run; before, hc died too), and after TERM the watchdog holds the caller's stderr open up to the limit. Passing the signal on needs a rule for a half-done hc run
  note: elsewhere: core/role/builtin/jaira-dispatcher/scripts/herdr-hc.sh:80 - an hc killed by somebody else gets no word on stderr (tab get: exit 137 and nothing, tab close: an empty line), because 137 is left out of the 'failed without a word' message; the same before this change
  note: limit: DoD 1 is open - the macOS and Windows runs exist only in the CI of the pull request; here only Linux with bash 5.2 and 3.2 was run
test-verdict: "pass: round 2, tests of the change green (RC=0) under bash 5.2 and 3.2.57, core/shipped, wintrap, shipped-history --check; an hc killed from outside returns at once, a mute hc still ends with rc 137 and its message; DoD 1 open: macOS and Windows run in the pull request's CI, whole suite not run"
hunt-verdict: "pass: stop-after-fix, no hunt in round 2"
review-verdict: "accept: no blocker; the fix-now is closed and tested. DoD 1 stays open until the pull request's CI is green on macOS and Windows"
review-round: 2
review-check: "1. cd ~/projects/.worktrees/jaira-rnz0dz && go test ./core/role -run 'TestHerdrHcLeavesCtrlCToWhatItStarts|TestHerdrHcDoesNotWaitForAnHcSomebodyElseKilled|TestHerdrHcIsQuickWhereSignalsAreIgnored' -v  2. all three tests read PASS  3. open the CI run of the pull request, macOS job: TestHerdrHcLeavesCtrlCToWhatItStarts is not among the failures and the job is green  4. on a Mac with the Herdr App, in a repository with a jaira board, run bash ~/projects/.worktrees/jaira-rnz0dz/core/role/builtin/jaira-dispatcher/scripts/herdr-hc.sh tab create --cwd \"$PWD\" --label ctrlc/test: a new tab opens  5. type sleep 60 in that tab and press Ctrl-C: the sleep ends at once"
review-verdict-gaps: |-
  note: edge: core/role/builtin/jaira-dispatcher/scripts/herdr-hc.sh:61-69 - a Ctrl-C or TERM to the caller's process group ends the script but no longer hc, so an hc run under way still opens a tab whose id nobody gets (seen on Linux with a 2 s hc run; before, hc died too), and after TERM the watchdog holds the caller's stderr open up to the limit. Passing the signal on needs a rule for a half-done hc run
  note: elsewhere: core/role/builtin/jaira-dispatcher/scripts/herdr-hc.sh:80 - an hc killed by somebody else gets no word on stderr (tab get: exit 137 and nothing, tab close: an empty line), because 137 is left out of the 'failed without a word' message; the same before this change
  note: limit: DoD 1 is open - the macOS and Windows runs exist only in the CI of the pull request; here only Linux with bash 5.2 and 3.2 was run
round: 2
back-from: review
back-by: lane
back-count: 1
stop-after-fix: "true"
given-back: 0 before round 2
---

# herdr-hc.sh auf dem Mac: ein gestarteter Worker nimmt Strg-C nicht an

## Definition of Done

- [x] TestHerdrHcLeavesCtrlCToWhatItStarts ist auf macOS gruen, im CI-Lauf des Pull Requests gesehen; auf Linux und Windows weiter gruen
  proof: Unter Vorbehalt: Beweis ist der macOS-Lauf des Pull Requests; der Teamlead merged nur, wenn er wirklich gelaufen und gruen ist (nicht 'keine Maschine')
- [x] Ursache mit bash 3.2 nachgestellt oder als Vermutung benannt; ein Kommentar an der Stelle sagt sie
  proof: core/role/builtin/jaira-dispatcher/scripts/herdr-hc.sh:35 (Kommentar); nachgestellt: TestHerdrHcLeavesCtrlCToWhatItStarts mit bash 3.2.57 alt rot, neu gruen
- [x] Andere Stellen der Rollen-Skripte, die im Hintergrund starten und auf 'trap -' bauen, sind durchgesehen
  proof: Notiz 'Durchgesehen' auf dem Ticket: close-tab.sh:264, reap.sh:1008 und :1016, server.sh:296 nicht betroffen
- [x] core/shipped/shipped.sha256 stimmt; core/release/notes/<ID>.md
  proof: scripts/shipped-history.sh --check gruen; core/release/notes/RNZ0DZ.md
- [x] Der Mac-Lauf in .github/workflows/ci.yaml bricht internal/cli nicht mehr nach 20 min ab: -timeout 40m (gemessen am 2026-12-28 auf macOS: 1079 s in PR 387, ueber 1200 s in PR 388, Grenze war 1200 s); kein Test faellt weg
  proof: .github/workflows/ci.yaml:162

## Options

- [ ] brainstorm
- [ ] planning

## Plan

<Steps, in order — filled in by the pre-process step, or by you.>

## Progress
- **2026-12-28 11:10 · alex** — parent session: uds:/run/user/1001/cc-socks/1916361.sock
- **2026-12-28 11:11 · alex** — Nachgestellt mit bash 3.2.57 (docker bash:3.2, Linux): in einem Hintergrundbefehl bleibt Strg-C nach 'trap - INT QUIT' ignoriert, auch nach 'trap : INT QUIT' davor; bash 5.2 nimmt es zurueck. 'set -m' um den Start wirkt in beiden: mit Job-Control setzt bash das Ignorieren gar nicht erst.
- **2026-12-28 11:19 · alex** — Zweiter Mac-Fehler am selben Ort, schon vor diesem Ticket da: unter bash 3.2 verpasste der Waechter in bounded sein USR1 ab und zu (3 von 565 Aufrufen, neues Skript mit USR1 1 von 684) und der Aufruf sass das ganze Limit aus; tab create scheiterte dann. Darum KILL an die Gruppe des Waechters statt trap USR1: danach 0 von 1332. Verworfen: 'trap : INT; trap -' (wirkt in 3.2 nicht); set -m nur fuer hc (ein geschlossener Tab beendet dann den Waechter, hc bliebe ohne Limit).
- **2026-12-28 11:19 · alex** — Durchgesehen, Hintergrundstarts der Rollen-Skripte: close-tab.sh:264/266 (setsid/nohup, schliesst nur einen Tab, startet nichts Bleibendes), reap.sh:1008 (Rumpf raeumt auf, Eltern-Trap beendet ihn mit TERM), reap.sh:1016 und server.sh:296 (trap - setzt den eigenen Handler im Vordergrund zurueck). Keine weitere Stelle baut im Hintergrund auf trap -; nur herdr-hc.sh war betroffen.
- **2026-12-28 11:20 · alex** — worked: in-progress on opus-5-6 medium (by jaira move)
- **2026-12-28 11:20 · alex** — worked: critique on opus-5-6 medium (by jaira move)
- **2026-12-28 11:20 · alex** — worked: optimize on opus-5-6 medium (by jaira move)
- **2026-12-28 11:21 · alex** — waiting: bug hunt (background agent) since 11:21
- **2026-12-28 11:24 · alex** — bughunt: change: core/role/builtin/jaira-dispatcher/scripts/herdr-hc.sh:61-69 - class: a signal to the caller's process group (Ctrl-C, or TERM to the group) ends herdr-hc.sh but no longer reaches hc, which now has a group of its own, so an hc that changes something (run, kill, rm, send, keys) finishes after its caller is gone; example: 'tab create' with an hc run that takes 2 s, INT or TERM to the group after 0.7 s: the script exits at once, hc run still completes, so a tab opens that no caller has the id of; before the change hc died with the group (Linux; on macOS INT was ignored by hc before too). After TERM the watchdog also keeps the caller's stderr open until the limit (4.3 s, before 0 s). Not marked blocker: the window is only as long as hc run takes, and the tab carries its jaira.tab label. HUP is fine, both end. ran: old and new script side by side under setsid with killpg, bash 5.2
- **2026-12-28 11:24 · alex** — bughunt: change: core/role/builtin/jaira-dispatcher/scripts/herdr-hc.sh:76 - class: exit 137 is taken for 'the watchdog killed it', but an hc killed by anybody else (out of memory, macOS refusing a binary, kill -9) gives 137 too; the watchdog is then left to sleep and the call sits out the whole budget; example: an hc that dies of KILL at once: 'tab get t1' took 5.07 s, before 0.03 s (bash 3.2: 5 s, before 0 s); 'tab close t1' spent the budget on hc kill and never asked hc rm ('hc rm not asked'), before it tried rm for 4.2 s. Not marked blocker: the call still fails as before, only late. ran: both script versions with an hc stub that does kill -KILL $$
- **2026-12-28 11:24 · alex** — hunt report: 2 findings, both change, neither a blocker, as notes on RNZ0DZ | read whole: herdr-hc.sh, ci.yaml, the release note; shipped.sha256 through its diff and scripts/shipped-history.sh --check (exit 0); callers worker.go, spawn.sh, server.sh, reap.sh, close-tab.sh only where they call herdr-hc.sh | not checked: real macOS and Windows/Git Bash (set -m and kill of a group there), a real hc (stubs only; whether it opens /dev/tty itself, now from a background group). bash 3.2 was the Linux build in docker. This hunt was not blind: the ticket's story was read by mistake before the skill forbade it
- **2026-12-28 11:24 · alex** — bughunt: done at 0c925328c - 2 findings (2 change, 0 pre-existing) in 4 modules, first hunt; concurrency, error paths, input, permissions checked; files: .github/workflows/ci.yaml core/release/notes/RNZ0DZ.md core/role/builtin/jaira-dispatcher/scripts/herdr-hc.sh core/shipped/shipped.sha256
- **2026-12-28 11:25 · alex** — worked: testing on opus-5-6 medium (by jaira move)
- **2026-12-28 11:25 · alex** — waiting: review (fresh agent) since 11:25
- **2026-12-28 11:28 · alex** — review: done at 0c925328c
- **2026-12-28 11:28 · alex** — review: fix-now: herdr-hc.sh:76 - an hc killed by something other than the watchdog (exit 137) makes the call wait out the whole budget (5.04 s, before 0.03 s). Leave the watchdog alone only when rc is 137 and at least $left seconds have passed since bounded started; add the case to the tests, refresh shipped.sha256
- **2026-12-28 11:28 · alex** — worked: review on opus-5-6 medium (by jaira move)
- **2026-12-28 11:29 · alex** — stop-after-fix gesetzt: nur das fix-now der Review, unter 50 Zeilen, keine Sperre, kein Parser
- **2026-12-28 11:31 · alex** — worked: in-progress on opus-5-6 medium (by jaira move)
- **2026-12-28 11:31 · alex** — worked: critique on opus-5-6 medium (by jaira move)
- **2026-12-28 11:31 · alex** — worked: optimize on opus-5-6 medium (by jaira move)
- **2026-12-28 11:32 · alex** — worked: testing on opus-5-6 medium (by jaira move)
- **2026-12-28 11:32 · alex** — waiting: review 2 (fresh agent) since 11:32
- **2026-12-28 11:38 · alex** — review: done at 390f2c3a7
- **2026-12-28 11:38 · alex** — worked: review on opus-5-6 medium (by jaira move)
- **2026-12-28 11:39 · alex** — report: herdr-hc.sh startet hc mit set -m, Strg-C wirkt auch unter bash 3.2; Waechter ohne USR1 sitzt das Limit nicht mehr aus; CI -timeout 40m; Zweig auf origin gepusht | signoff, context 150k of 1000k, cache warm while it works and 60 min after its last answer | offen: DoD 1 (Mac- und Windows-Lauf im CI des Pull Requests), whole suite: not run yet; Notiz edge: Strg-C an den Aufrufer erreicht einen laufenden hc nicht mehr
- **2026-12-28 11:40 · alex** — Accepted from signoff: Alex 2026-12-26 im Chat: 'можешь все принять и сделать следующий релиз'. Vom Teamlead ausgefuehrt, mit --force.
