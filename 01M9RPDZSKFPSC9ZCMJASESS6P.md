---
id: 01M9RPDZSKFPSC9ZCMJASESS6P
title: "Lane- und Board-Benchmark neu ueberlegen, bevor einer gebaut wird"
status: backlog
ready: true
creator: Berk
assignee: Berk
goal: "Entschieden, wie jaira Lane- und Board-Aenderungen misst, bevor TGZQRJ, C2EADB, VB4JGA oder AE2DSP gebaut werden."
context: |-
  Am 09.12. hat ein Teamlead-Agent die Idee TGZQRJ in vier Tickets geformt: TGZQRJ (Messgeraet: zwei Arme mit verschiedenen Lane-Dateien, bestanden ueber zurueckgehaltene Tests, Kosten pro bestandenem Ticket), C2EADB (XKS048 messen, 60 Laeufe), VB4JGA (fester Bench mit Basislinie nach Modellwechsel), AE2DSP (Bench mit jaira ausliefern, je Board-Thema).
  Berk am 13.12.: das muessen wir nochmal ueberdenken; alle vier warten auf dieses Ticket.
  Berks neue Idee: eine alte Session nehmen und nachspielen, und schauen, wie sich das Ergebnis mit geaenderten Lanes aendert. Claude-Code-Sessions liegen als JSONL unter ~/.claude/projects/<projekt>/<session>.jsonl.
  Bekannt: der heutige lane-eval (docs/LANE-EVAL.md, .claude/workflows/lane-eval.js) hat feste Arme und sein worker-Arm liest 'context: fresh' nicht, sieht XKS048 also gar nicht.
  Offen aus dem Entwurf vom 09.12.: Budget fuer 60 Laeufe, Schwelle 'hoechstens 25 % teurer', 10 oder 20-30 Tickets, welcher Treiber, welche Modelle. Bericht: /home/berk/jaira-reports/2026-12-09/bench.md (nur auf Berks Rechner).
definition-of-done: "Notiz: Nachspielen alter Sessions gegen Wiederholen alter Tickets verglichen (was misst jedes, was kostet es, was kann schiefgehen), mit Empfehlung"
tags:
  - lanes
blocked-by: []
related:
  - 01M9816FXTEQRH5NQT0DTGZQRJ
  - 01M9DDKTRV0RWQZPXS07C2EADB
  - 01M9DDKYDRX4GEBNNARDVB4JGA
  - 01M9DDMJD4HNF3AW89WYAE2DSP
commits: []
created-at: 2026-12-13T21:55:05Z
updated-at: 2026-12-13T21:55:05Z
---

# Lane- und Board-Benchmark neu ueberlegen, bevor einer gebaut wird

## Definition of Done

- [ ] Notiz: Nachspielen alter Sessions gegen Wiederholen alter Tickets verglichen (was misst jedes, was kostet es, was kann schiefgehen), mit Empfehlung
- [ ] Notiz: was 'besser' fuer eine Lane-Aenderung heisst und woran es gemessen wird
- [ ] TGZQRJ, C2EADB, VB4JGA und AE2DSP sind an die Entscheidung angepasst, zusammengelegt oder mit Begruendung abgelehnt
- [ ] Berk hat den Entwurf in der human-Lane freigegeben

## Options

- [ ] brainstorm
- [ ] planning

## Plan

<Steps, in order — filled in by the pre-process step, or by you.>

## Progress

