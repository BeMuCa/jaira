---
id: 01M8MV6PVXDV1AKFYMF8JB9TA1
title: "MVP-Testlauf 2: Teamarbeit mit zwei Klonen - Sync, Konflikte, offline"
status: backlog
ready: false
creator: Berk
goal: "Wir wissen, welche Fehler auftreten, wenn zwei Personen dasselbe Board gleichzeitig benutzen."
context: |-
  Anlass: berkc 30.11 - jaira soll MVP-Niveau erreichen; dafuer einmal jede Funktion so benutzen, wie ein neuer Nutzer es taete, und jeden Fehler als Ticket festhalten.
  Ablauf: in einem Wegwerf-Repo unter ~/jaira-mvp-test/ (nicht im jaira-Repo, nicht unter /tmp: der Scratchpad wird beim Neustart geleert), mit dem installierten Binary (jaira --version notieren). Jeder Fund wird ein eigenes Ticket mit --follows auf dieses, mit Schritten zum Nachstellen. Kein Fix in diesem Ticket.
  Bekannt haengende Tests (nicht Teil dieses Tickets): TestUnreachableRemoteIsOfflineNotARace, TestAnOfflineWriteArrivesWhenTheNetworkIsBack, TestWebPushReportsAQueuedDrop.
  Bereich: Zwei Klone desselben Repos (zwei Nutzer, zwei JAIRA_HOME): create, claim, move, note, fetch, gleichzeitige Aenderung am selben Ticket, offline schreiben und spaeter pushen, milestone/epic/road anlegen und umbenennen, logbook und restore, reject.
definition-of-done: "Jeder Schritt der Liste unten ist ausgefuehrt; pro Schritt steht in einer Note: ok oder Ticket-ID des Funds"
tags:
  - acceptance
blocked-by: []
related: []
commits: []
created-at: 2026-11-29T23:45:49Z
updated-at: 2026-11-29T23:45:49Z
---

# MVP-Testlauf 2: Teamarbeit mit zwei Klonen - Sync, Konflikte, offline

## Definition of Done

- [ ] Jeder Schritt der Liste unten ist ausgefuehrt; pro Schritt steht in einer Note: ok oder Ticket-ID des Funds
- [ ] Jeder Fund ist ein Ticket mit --follows auf dieses, mit Schritten zum Nachstellen und erwartetem/tatsaechlichem Ergebnis

## Options

- [ ] brainstorm
- [ ] planning

## Plan

<Steps, in order — filled in by the pre-process step, or by you.>

## Progress

