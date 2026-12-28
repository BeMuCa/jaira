---
id: 01MAX74VGC2HEWM5T54EQE6JH6
title: "Software-Fabrik: welche Boards mit welchen Lanes wir neben dem Bau-Board brauchen"
status: ideas
ready: false
creator: Berk
goal: "Entschieden ist, welche Boards jaira fuer eine Software-Fabrik bekommt, mit welchen Lanes und Menschen-Toren, und jedes gewaehlte Board hat ein eigenes Ticket."
context: |-
  Heute gibt es in diesem Repo ein Board (default) fuer alles. Offen ist, welche weiteren Boards eine Software-Fabrik braucht und mit welchen Lanes.
  Ausloeser: Berks Auftrag vom 22.12.2026, Claude-Software-Fabriken zu recherchieren und daraus jaira-Boards abzuleiten. Die Recherche ist fertig und steht unten in den Notizen - nicht wiederholen.

  Software-Fabrik in fuenf Zeilen:
  1. Arbeit laeuft durch feste Stationen statt durch eine lange Chat-Session.
  2. Jede Station hat einen Agenten mit einer Aufgabe und liefert ein festes Ergebnis ab (Spec, Plan, Code, Pruefbericht).
  3. Wer gebaut hat, prueft nicht.
  4. Der Mensch sagt, was gebaut wird, und nimmt an wenigen Toren ab.
  5. Der Stand liegt ausserhalb der Agenten; ein Absturz kostet nichts.

  Was Berk am 28.12.2026 dazu gesagt hat:
  - Idee und Bau gefallen ihm, beide duerfen erweitert werden. Bug, Fabrik-Verbesserung, Spec/Produkt und Release gefallen ihm auch.
  - Spec/Produkt ist die SDD-Idee: Architektur, Stories und schon Milestones festlegen, damit ein Plan vor Augen steht. Vorbilder: get-shit-done, superpowers, brainstorming, SDD-Skills. Gehoert zusammen mit E3MBCB und Epic sdd, sonst entstehen zwei Loesungen.
  - Abnahme-Checks vor dem Bauen schreiben und einfrieren: macht Sinn. Kritiker auf den Plan ist G61A93.
  - Schnellspur fuer kleine Aufgaben: ein eigenes kleines Board, der Teamlead entscheidet, was dorthin geht (eigenes Ticket).
  - converge (Ergebnis gegen die Spec pruefen): ueber die testing-Lane loesen, kein eigenes Board.
  - PR/MR-Status: QFWRXH ist eine Nur-Lese-Spalte NACH done. Berk denkt an eine Stufe VOR dem finalen done - offen.
  - Uebergabe zwischen Boards (DEGZ5T, CDGJV3) baut Berk in einer anderen Session.

  Vorgeschlagene Boards (Skizze, nicht entschieden):
  - Idee: ideas, sharpen, research, value, cut, signoff (CEYMK1)
  - Bau: das heutige default-Board
  - Bug: melden, nachstellen (roter Test), fix, Regression, signoff
  - Fabrik-Verbesserung: Befund, Ursache, Aenderung an Lane oder Prompt, messen
  - Spec/Produkt: Brief, UX, Architektur, Stories, signoff
  - Release: Umfang, go/no-go, schneiden, pruefen

  Vorher lesen: ein Benchmark laeuft seit 28.12.2026 und misst, welche Lanes und Modelle sich lohnen. Ein frueherer Vergleich (ein Lauf je Zelle) fand 6- bis 8-fache Tokens mit jaira; sechs volle Boards ohne Messung waeren teuer.
definition-of-done: "Fuer jedes der sechs vorgeschlagenen Boards steht fest: bauen, spaeter oder nicht, mit Grund"
tags:
  - lanes
blocked-by: []
related:
  - 01M4VGHEWTGXVX3W5JR63347W4
  - 01M86NG5EY79JY4ERRXPE3MBCB
  - 01M98503M9EATYSCVYG0G61A93
  - 01M6HZQPZZFAF3MXY3AWQFWRXH
  - 01M67C1CS0YSRBA5PY8KCEYMK1
  - 01M67K7DQFD2HWNW90PECDGJV3
  - 01M8N517284M0V6Z1YY8DEGZ5T
commits: []
created-at: 2026-12-28T02:19:51Z
updated-at: 2026-12-28T02:20:08Z
assignee: Berk
assigned-by: Berk
updated-by: Berk
---

# Software-Fabrik: welche Boards mit welchen Lanes wir neben dem Bau-Board brauchen

## Definition of Done

- [ ] Fuer jedes der sechs vorgeschlagenen Boards steht fest: bauen, spaeter oder nicht, mit Grund
- [ ] Jedes Board, das gebaut wird, hat ein eigenes Ticket mit Lanes und Menschen-Toren

## Options

- [ ] brainstorm
- [ ] planning

## Plan

<Steps, in order — filled in by the pre-process step, or by you.>

## Progress

