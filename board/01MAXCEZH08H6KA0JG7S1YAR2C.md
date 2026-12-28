---
id: 01MAXCEZH08H6KA0JG7S1YAR2C
title: "herdr-hc.sh: pane get, tab get, tab close und send haengen ohne Zeitlimit, wenn hc nicht antwortet"
status: backlog
ready: false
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
updated-at: 2026-12-28T03:52:45Z
---

# herdr-hc.sh: pane get, tab get, tab close und send haengen ohne Zeitlimit, wenn hc nicht antwortet

## Definition of Done

- [ ] Alle hc-Aufrufe in herdr-hc.sh enden innerhalb von JAIRA_HC_TIMEOUT (+1 s) mit Meldung und Exit ungleich 0; ein Test je Befehl, der ohne die Aenderung rot ist
- [ ] Ein abgebrochenes hc run oder hc send wird nicht von selbst wiederholt

## Options

- [ ] brainstorm
- [ ] planning

## Plan

<Steps, in order — filled in by the pre-process step, or by you.>

## Progress

