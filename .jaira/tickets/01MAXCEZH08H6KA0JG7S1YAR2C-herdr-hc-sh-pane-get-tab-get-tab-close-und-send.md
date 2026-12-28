---
id: 01MAXCEZH08H6KA0JG7S1YAR2C
title: "herdr-hc.sh: pane get, tab get, tab close und send haengen ohne Zeitlimit, wenn hc nicht antwortet"
status: critique
ready: true
creator: alex
goal: "Kein Aufruf von herdr-hc.sh haengt endlos, wenn ein Terminal in Herdr App nicht antwortet."
context: |-
  Antwortet ein Terminal nicht, haengt 'herdr-hc.sh pane get t1' ohne Ende, auch mit JAIRA_HC_TIMEOUT=1.
  Folge: reap.sh (hget) und close-tab.sh (ask) rufen es ohne eigenes Limit auf und haengen mit. core/worker/worker.go bricht erst nach 45 s ab.
  Ursache: nur 'tab list', 'pane read' und die Label-Abfrage in 'tab create' laufen durch bounded(). Direkt rufen hc auf: tab get, tab close, pane get, pane send-text/run, pane send-keys und 'hc run' in tab create.
  Datei: core/role/builtin/jaira-dispatcher/scripts/herdr-hc.sh.
  Nachgestellt am 2026-12-28 bei der Fehlersuche zu QM2BFC: ein hc, das 25 s schlaeft, und 'timeout 6 bash herdr-hc.sh pane get t1' endet mit 124.
  Achtung: ein abgebrochenes 'hc run' oder 'hc send' kann schon gewirkt haben; ein zweiter Versuch waere dann ein doppelter Tab oder doppelter Text.
definition-of-done: "Alle hc-Aufrufe in herdr-hc.sh enden innerhalb von JAIRA_HC_TIMEOUT (+1 s) mit Meldung und Exit ungleich 0; ein Test je Befehl, der ohne die Aenderung rot ist"
tags:
  - roles
blocked-by: []
related: []
follows: 01MAX9P81P159JBG61QDQM2BFC
commits: []
created-at: 2026-12-28T03:52:45Z
updated-at: 2026-12-28T05:18:10Z
assignee: alex
assigned-by: alex
updated-by: alex
claimed-by: NVV6MG-2007010
claimed-at: 2026-12-28T04:59:40Z
executed-by: opus-5-6 medium
outcome-what: "herdr-hc.sh calls hc only through bounded(): tab get, tab close, pane get, send, keys and hc run now end within JAIRA_HC_TIMEOUT (+1 s) with a message and a non-zero exit. once() marks a cut-off run/send/keys as 'may have worked' and nothing repeats it. bash's own 'Killed' line is gone from stderr."
outcome-why: "A terminal that did not answer hung these calls without end, and reap.sh and close-tab.sh with them."
outcome-resolves: "DoD 1: TestHerdrHcCutsOffAnHcThatDoesNotAnswer, one case per command, red on the old script. DoD 2: its once cases count the hc calls. Checked: concurrency (nothing shared), error paths (last refusal of tab close kept, not_found passes on), unusual input (mute own terminal, name_taken then hang), permissions (Ctrl-C not inherited as ignored)."
---

# herdr-hc.sh: pane get, tab get, tab close und send haengen ohne Zeitlimit, wenn hc nicht antwortet

## Definition of Done

- [x] Alle hc-Aufrufe in herdr-hc.sh enden innerhalb von JAIRA_HC_TIMEOUT (+1 s) mit Meldung und Exit ungleich 0; ein Test je Befehl, der ohne die Aenderung rot ist
  proof: core/role/role_test.go:1162 TestHerdrHcCutsOffAnHcThatDoesNotAnswer (one case per command, all red on the old script); core/role/builtin/jaira-dispatcher/scripts/herdr-hc.sh bounded() is the only hc call (line 57)
- [x] Ein abgebrochenes hc run oder hc send wird nicht von selbst wiederholt
  proof: core/role/builtin/jaira-dispatcher/scripts/herdr-hc.sh once() and the 137 check in tab create; the 'once' cases of TestHerdrHcCutsOffAnHcThatDoesNotAnswer count the hc calls, 'name taken' included

## Options

- [ ] brainstorm
- [ ] planning

## Plan

<Steps, in order — filled in by the pre-process step, or by you.>

## Progress
- **2026-12-28 04:59 · alex** — parent session: uds:/run/user/1001/cc-socks/1916361.sock
- **2026-12-28 05:17 · alex** — Decided: in 'tab create' a mute own terminal (hc get for herdr.space) gets at most half the budget and does not fail the call; the tab opens without its space and stderr says so, as before minus the silence. Failing there would mean no worker because of a label.
- **2026-12-28 05:17 · alex** — Found out: hc send waits for a person's unfinished draft. With the 5 s limit such a send is now cut off after 5 s instead of the cockpit's own 15 s. Give back (register.tsx typeInto -> 'gone') then takes an idle worker as unreachable, closes its tab and starts a new one - the same path a 15 s hang took before, only earlier. Not changed here. Callers repeat no send or run themselves: checked spawn.sh, server.sh, run-lane.sh, worker.go, register.tsx.
- **2026-12-28 05:17 · alex** — Found out: a plain 'hc ... &' in bash starts hc with SIGINT ignored, and a worker tab would inherit it; hence ( trap - INT QUIT; exec ) in bounded(). Real hc round trip (create, run, get, read, close) worked, SigIgn 0 in the new tab. tab close on a terminal already gone still takes 5 s, as before.
- **2026-12-28 05:18 · alex** — worked: in-progress on opus-5-6 medium (by jaira move)
