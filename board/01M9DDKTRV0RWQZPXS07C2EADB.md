---
id: 01M9DDKTRV0RWQZPXS07C2EADB
title: "XKS048 messen: critique und optimize im frischen Agenten gegen denselben Agenten, auf 10 goldenen Tickets"
status: backlog
ready: true
creator: Berk
assignee: Berk
goal: "Berk kann XKS048 annehmen oder zurueckgeben, gestuetzt auf einen Lauf mit vorher festgelegter Regel: Bestehensquote, Kosten pro bestandenem Ticket, Judge-Urteil und review-Luecken fuer beide Arme."
context: |-
  Was falsch ist: XKS048 liegt in signoff und wartet auf eine Zahl. Es gibt critique und optimize je einem frischen Agenten statt dem Agenten, der gebaut hat. Das kostet zwei Agentenstarts mehr pro Ticket; ob dafuer bessere Arbeit herauskommt, ist nicht gemessen.
  Ausloeser: Berk 09.12.: erst messen, dann annehmen.
  Voraussetzung: TGZQRJ ist fertig (Arme aus Lane-Dateien, bestanden ueber zurueckgehaltene Tests, Auswertung, Pilot). Dieses Ticket baut nichts; es waehlt Tickets, faehrt den Lauf und schreibt das Ergebnis auf.
  Arm A: Lane-Dateien von master (critique/optimize ohne context). Arm B: Lane-Dateien vom Branch feat/XKS048-fresh-critique (context: fresh in critique, optimize, review). Alles andere gleich: Treiber, Modelle, Basis-Commit, Ticket-Text.
  Goldene Tickets: aus .jaira/logbook/ (227 Dateien am 09.12.). Nur Tickets, deren Aenderung Code ist, deren Kontext ohne das damalige Gespraech verstaendlich ist und deren Tests die Vorpruefung aus TGZQRJ bestehen. Nach Groesse des angenommenen Diffs in klein, mittel, gross schichten.
  Wichtig fuer genau diese Frage: der Anlass von XKS048 (Experiment 3CBCN6) waren eine veraltete Hilfezeile und ein falscher Kommentar. Solche Luecken faengt kein Test. Darum zaehlen hier drei Masse: bestanden (Tests), blinder Judge mit X/Y-Tausch, und die Zahl der Luecken, die die review-Lane danach noch findet (review-gaps).
  Vorschlag fuer die Entscheidungsregel (vor dem Lauf als Notiz festschreiben, Berk kann sie aendern): B gilt als besser, wenn (1) B nicht weniger Tickets besteht als A, (2) B beim Judge mehr Siege als Niederlagen hat (split zaehlt nicht) oder im Mittel weniger review-gaps hinterlaesst, und (3) die Kosten pro bestandenem Ticket in B hoechstens 25 % ueber A liegen. Trifft (1) nicht zu: schlechter. Sonst: nicht entscheidbar - dann sagt die Notiz, wie viele Tickets mehr noetig waeren.
  Umfang: 10 Tickets, n=3, 2 Arme = 60 Laeufe. Der Pilot in TGZQRJ nennt die Kosten pro Lauf. Liegt die Hochrechnung ueber dem, was Berk freigegeben hat, geht das Ticket mit dieser Zahl als Frage in die human-Lane, bevor der Lauf startet.
  Grenze: hoechstens 4 Agenten gleichzeitig auf diesem Rechner.
definition-of-done: "Die Liste der goldenen Tickets (mindestens 10, je Groessenklasse mindestens 3, jedes mit bestandener Test-Vorpruefung) steht als Notiz auf dem Ticket, geschrieben vor dem Lauf"
tags:
  - lanes
blocked-by:
  - 01M9816FXTEQRH5NQT0DTGZQRJ
  - 01M9RPDZSKFPSC9ZCMJASESS6P
related:
  - 01M67RWZDWBS8E44Z3KGXKS048
  - 01M67K7JAF6R9N2VSPEW3CBCN6
follows: 01M9816FXTEQRH5NQT0DTGZQRJ
commits: []
created-at: 2026-12-09T12:49:20Z
updated-at: 2026-12-13T21:55:17Z
updated-by: Berk
---

# XKS048 messen: critique und optimize im frischen Agenten gegen denselben Agenten, auf 10 goldenen Tickets

## Definition of Done

- [ ] Die Liste der goldenen Tickets (mindestens 10, je Groessenklasse mindestens 3, jedes mit bestandener Test-Vorpruefung) steht als Notiz auf dem Ticket, geschrieben vor dem Lauf
- [ ] Die Entscheidungsregel steht als Notiz auf dem Ticket, geschrieben vor dem Lauf
- [ ] Der Lauf mit n=3 pro Ticket und Arm ist durch; die Notiz nennt den Ergebnisordner und die Modell-IDs
- [ ] Eine Ergebnis-Notiz zeigt pro Arm Bestehensquote, Kosten pro bestandenem Ticket, Judge-Siege/-Niederlagen/-splits und review-gaps pro Lauf, die gepaarte Differenz mit 95%-Konfidenzintervall und einen Satz: nach der Regel besser, schlechter oder nicht entscheidbar
- [ ] Das Ticket liegt mit der Frage 'XKS048 annehmen oder zurueckgeben?' und dem Ergebnis in der human-Lane

## Options

- [ ] brainstorm
- [ ] planning

## Plan

<Steps, in order — filled in by the pre-process step, or by you.>

## Progress

