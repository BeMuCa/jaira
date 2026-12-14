---
id: 01M9DDMJD4HNF3AW89WYAE2DSP
title: "Nutzer benchmarken ihr eigenes Board: goldene Tickets je Board-Thema, ausgeliefert mit jaira"
status: ideas
ready: true
creator: Berk
assignee: Berk
goal: "Entschieden und aufgeschrieben, ob und wie jaira einen Bench ausliefert, mit dem ein Nutzer sein eigenes Board gegen goldene Tickets seines Themas misst - samt Folgetickets fuer den Bau."
context: |-
  Was falsch ist: Wer sich mit jaira ein eigenes Board baut (andere Lanes, anderes Thema), kann nicht pruefen, ob es gut und guenstig arbeitet. Der Lane-Benchmark gehoert nur diesem Repo: docs/LANE-EVAL.md sagt woertlich 'a developer tool for this repository, not a jaira feature. It is not in the binary.'
  Ausloeser: Berk 09.12. (Wunsch 7.2): 'mit jaira ausliefern, damit Nutzer ihre selbstgebauten Boards benchmarken koennen. Die Benchmarks muessen je nach Board thematisch sein - ein Code-Board braucht andere goldene Tickets als z. B. ein Requirements-Board.'
  Das ist noch eine Idee, kein Bauauftrag. Vier Dinge sind offen und muessen in brainstorm entschieden werden:
  - Wo lebt der Bench? Im Binary (jaira bench), als ausgelieferte Rolle/Skill wie jaira-role-*, oder im Erweiterungs-Katalog (Meilenstein extension-marketplace). Gegenhalten: CLAUDE.md verlangt 'ist das kleiner als paca?', und der heutige Benchmark ist ein Claude-Code-Workflow - jaira muss aber mit jedem bash-faehigen Agenten gehen.
  - Was ist 'bestanden' ohne Tests? Ein Code-Board hat zurueckgehaltene Tests. Ein Requirements-Board hat keine. Moeglich: Pruefliste pro goldenem Ticket, Referenzergebnis plus blinder Judge. Ungeklaert, wie verlaesslich das ist.
  - Woher kommen goldene Tickets eines fremden Boards? Aus dessen eigenem Logbuch (angenommene Tickets), aus mitgelieferten Beispielsaetzen pro Thema, oder beides.
  - Wer misst die Kosten? Heute liest metrics.sh Claude-Code-Transkripte. Fuer andere Agenten gibt es das nicht.
  Voraussetzung: der feste Bench fuer dieses Repo (Folgeticket von TGZQRJ, 'Fester Board-Bench') laeuft; erst dann ist klar, was sich verallgemeinern laesst.
  Verwandt: Meilenstein jaira-board-fan-out (mehrere Boards pro Repo mit eigenen Lanes).
definition-of-done: "Notiz: wo der Bench lebt (Binary, ausgelieferte Rolle oder Katalog), mit Begruendung gegen 'kleiner als paca' und 'jeder bash-faehige Agent'"
tags:
  - lanes
blocked-by:
  - 01M9RPDZSKFPSC9ZCMJASESS6P
related:
  - 01M9DDKYDRX4GEBNNARDVB4JGA
follows: 01M9816FXTEQRH5NQT0DTGZQRJ
commits: []
created-at: 2026-12-09T12:49:44Z
updated-at: 2026-12-13T21:55:26Z
updated-by: Berk
---

# Nutzer benchmarken ihr eigenes Board: goldene Tickets je Board-Thema, ausgeliefert mit jaira

## Definition of Done

- [ ] Notiz: wo der Bench lebt (Binary, ausgelieferte Rolle oder Katalog), mit Begruendung gegen 'kleiner als paca' und 'jeder bash-faehige Agent'
- [ ] Notiz: was ein goldenes Ticket auf einem Board ohne Tests ist und wie 'bestanden' dort gemessen wird, an einem Requirements-Beispiel durchgespielt
- [ ] Notiz: Format und Ort, an dem ein Board seinen goldenen Satz ablegt, und woher ein neues Board seinen ersten Satz bekommt
- [ ] Notiz: wie Kosten gemessen werden, wenn der Agent nicht Claude Code ist - oder die Entscheidung, das nicht zu unterstuetzen
- [ ] Die Folgetickets fuer den Bau sind angelegt und hier verlinkt, oder das Ticket ist mit Begruendung zur Ablehnung in die human-Lane gegeben

## Options

- [ ] brainstorm
- [ ] planning

## Plan

<Steps, in order — filled in by the pre-process step, or by you.>

## Progress

