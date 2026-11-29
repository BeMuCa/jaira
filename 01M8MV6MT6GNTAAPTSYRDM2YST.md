---
id: 01M8MV6MT6GNTAAPTSYRDM2YST
title: "MVP-Testlauf 1: Installieren, Upgrade und jaira update auf Boards mit eigenen Lanes"
status: backlog
ready: false
creator: Berk
goal: "Wir wissen, welche Fehler ein Nutzer beim Installieren und Aktualisieren trifft, inklusive eigener Boards und Lanes."
context: |-
  Anlass: berkc 30.11 - jaira soll MVP-Niveau erreichen; dafuer einmal jede Funktion so benutzen, wie ein neuer Nutzer es taete, und jeden Fehler als Ticket festhalten.
  Ablauf: in einem Wegwerf-Repo unter ~/jaira-mvp-test/ (nicht im jaira-Repo, nicht unter /tmp: der Scratchpad wird beim Neustart geleert), mit dem installierten Binary (jaira --version notieren). Jeder Fund wird ein eigenes Ticket mit --follows auf dieses, mit Schritten zum Nachstellen. Kein Fix in diesem Ticket.
  Bekannt haengende Tests (nicht Teil dieses Tickets): TestUnreachableRemoteIsOfflineNotARace, TestAnOfflineWriteArrivesWhenTheNetworkIsBack, TestWebPushReportsAQueuedDrop.
  Bereich: Installieren und aktualisieren: install.sh frisch, jaira init, share, self upgrade --check, self upgrade von einer aelteren Version (z.B. 0.6.8) auf die neueste, jaira update --roles --lanes mit unveraenderten, editierten und neu angelegten Lanes und einem zweiten Board, Release-Notes-Anzeige (w im Launcher).
definition-of-done: "Jeder Schritt der Liste unten ist ausgefuehrt; pro Schritt steht in einer Note: ok oder Ticket-ID des Funds"
tags:
  - acceptance
blocked-by: []
related: []
commits: []
created-at: 2026-11-29T23:45:47Z
updated-at: 2026-11-29T23:45:47Z
---

# MVP-Testlauf 1: Installieren, Upgrade und jaira update auf Boards mit eigenen Lanes

## Definition of Done

- [ ] Jeder Schritt der Liste unten ist ausgefuehrt; pro Schritt steht in einer Note: ok oder Ticket-ID des Funds
- [ ] Jeder Fund ist ein Ticket mit --follows auf dieses, mit Schritten zum Nachstellen und erwartetem/tatsaechlichem Ergebnis

## Options

- [ ] brainstorm
- [ ] planning

## Plan

<Steps, in order — filled in by the pre-process step, or by you.>

## Progress

