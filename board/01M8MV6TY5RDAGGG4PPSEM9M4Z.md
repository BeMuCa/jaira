---
id: 01M8MV6TY5RDAGGG4PPSEM9M4Z
title: "MVP-Testlauf 4: Ein Ticket komplett durch die Agenten-Pipeline, mit Abbruch und Fortsetzen"
status: backlog
ready: false
creator: Berk
goal: "Wir wissen, wo die Agenten-Pipeline haengt, Arbeit verliert oder falsch berichtet."
context: |-
  Anlass: berkc 30.11 - jaira soll MVP-Niveau erreichen; dafuer einmal jede Funktion so benutzen, wie ein neuer Nutzer es taete, und jeden Fehler als Ticket festhalten.
  Ablauf: in einem Wegwerf-Repo unter ~/jaira-mvp-test/ (nicht im jaira-Repo, nicht unter /tmp: der Scratchpad wird beim Neustart geleert), mit dem installierten Binary (jaira --version notieren). Jeder Fund wird ein eigenes Ticket mit --follows auf dieses, mit Schritten zum Nachstellen. Kein Fix in diesem Ticket.
  Bekannt haengende Tests (nicht Teil dieses Tickets): TestUnreachableRemoteIsOfflineNotARace, TestAnOfflineWriteArrivesWhenTheNetworkIsBack, TestWebPushReportsAQueuedDrop.
  Bereich: Agenten-Pipeline: ein kleines Ticket vom backlog bis signoff durch Teamlead/Worker auf dem Wegwerf-Repo, inklusive Rueckgabe aus critique, human-Frage, Abbruch mitten in einer Lane und jaira resume, Cockpit-Anzeige; Kosten in Tokens notieren.
definition-of-done: "Jeder Schritt der Liste unten ist ausgefuehrt; pro Schritt steht in einer Note: ok oder Ticket-ID des Funds"
tags:
  - acceptance
blocked-by: []
related: []
commits: []
created-at: 2026-11-29T23:45:54Z
updated-at: 2026-11-29T23:45:54Z
---

# MVP-Testlauf 4: Ein Ticket komplett durch die Agenten-Pipeline, mit Abbruch und Fortsetzen

## Definition of Done

- [ ] Jeder Schritt der Liste unten ist ausgefuehrt; pro Schritt steht in einer Note: ok oder Ticket-ID des Funds
- [ ] Jeder Fund ist ein Ticket mit --follows auf dieses, mit Schritten zum Nachstellen und erwartetem/tatsaechlichem Ergebnis

## Options

- [ ] brainstorm
- [ ] planning

## Plan

<Steps, in order — filled in by the pre-process step, or by you.>

## Progress

