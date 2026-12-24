---
id: 01MAKTQMNCM7YWKPDT0JFSMPVV
title: "TestServerWatch... schlaegt auf einer ausgelasteten Maschine fehl: quiet() laesst watch nur eine feste Zeit"
status: backlog
ready: false
creator: Sascha
goal: "Die server.sh-Tests sagen auch unter Last nur dann rot, wenn server.sh falsch ist."
context: |-
  core/role: TestServerWatchLeavesTheTicketFileWhereItIsNotInTheWay ist auf dem Server (4 Kerne, Last 25) in allen sechs Untertests rot: 'what was said before is still remembered' (watchForget in core/role/server_test.go).
  Auch auf master c3ea457ff rot, also nicht von DPRT1V; dort am 2026-12-24 gefunden.
  Vermutung, nicht geprueft: quiet() laesst server.sh watch nur eine feste Zeit laufen und beendet es dann. Unter Last kommt watch in der Zeit nicht zu seiner ersten Runde, die server-seen/<ID> loeschen wuerde. Auf einer freien Maschine wurde es nicht nachgestellt.
definition-of-done: watchForget wartet auf das Verschwinden der Datei statt auf eine feste Zeit; der Test ist auf einer ausgelasteten Maschine und auf master gruen
tags:
  - tests
blocked-by: []
related: []
follows: 01MAKPMBPGZG0MQ15F96DPRT1V
commits: []
created-at: 2026-12-24T10:49:45Z
updated-at: 2026-12-24T10:49:45Z
---

# TestServerWatch... schlaegt auf einer ausgelasteten Maschine fehl: quiet() laesst watch nur eine feste Zeit

## Definition of Done

- [ ] watchForget wartet auf das Verschwinden der Datei statt auf eine feste Zeit; der Test ist auf einer ausgelasteten Maschine und auf master gruen

## Options

- [ ] brainstorm
- [ ] planning

## Plan

<Steps, in order — filled in by the pre-process step, or by you.>

## Progress

