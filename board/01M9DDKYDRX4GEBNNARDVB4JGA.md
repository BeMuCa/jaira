---
id: 01M9DDKYDRX4GEBNNARDVB4JGA
title: "Fester Board-Bench: ein eingefrorener Satz goldener Tickets mit Basislinie, den man nach einem Modellwechsel neu faehrt"
status: backlog
ready: true
creator: Berk
assignee: Berk
goal: "Nach einem Modellwechsel oder einer Lane-Aenderung sagt ein Lauf gegen eine gespeicherte Basislinie, ob dieses Board noch gleich viele Tickets besteht und was ein bestandenes Ticket kostet."
context: |-
  Was falsch ist: Wechselt der Anbieter ein Modell oder aendert es still, merkt niemand, ob das Board danach noch so gut und so guenstig arbeitet wie vorher. Der Lane-Benchmark (TGZQRJ) vergleicht zwei Arme in einem Lauf; er hat keinen festen Ticket-Satz und keine gespeicherte Basislinie.
  Ausloeser: Berk 09.12. (Wunsch 7.1): 'eine echte Bench bauen, damit wir bei Modellwechseln pruefen koennen, ob das Board noch effizient ist.'
  Was schon da ist, wenn TGZQRJ fertig ist: Arme aus Lane-Dateien, bestanden ueber zurueckgehaltene Tests, Kosten pro bestandenem Ticket, Modell-IDs im Ergebnis. Aus dem XKS048-Lauf (Folgeticket von TGZQRJ) gibt es eine erste gepruefte Liste goldener Tickets.
  Was fehlt: (1) der Ticket-Satz ist nirgends eingefroren - jeder Lauf waehlt neu, also sind zwei Laeufe nicht vergleichbar; (2) kein Ergebnis wird als Basislinie aufgehoben; (3) der Vergleich 'heute gegen Basislinie' ist Handarbeit.
  Zu beachten: ein Lauf gegen die Basislinie ist kein gepaarter Lauf im selben Zeitraum. Die Streuung zwischen zwei Laeufen mit demselben Modell muss einmal gemessen sein, sonst sieht jedes Rauschen wie ein Modellwechsel aus.
  Zu beachten: goldene Tickets altern. Ein Modell, das nach dem angenommenen Commit trainiert wurde, kann die Loesung kennen (das Repo ist oeffentlich). Der Satz braucht ein Datum pro Ticket und einen Weg, Tickets auszutauschen.
  Verwandt: HT600Q (welches Modell reicht pro Lane) und 3CBCN6 (pre-process mit starkem Modell) sind Fragen, die dieser Bench beantworten kann.
definition-of-done: "Der goldene Satz liegt als Datei im Repo: pro Ticket Handle, Basis-Commit, zurueckgehaltene Testdateien, Groessenklasse, Datum des angenommenen Commits"
tags:
  - lanes
blocked-by:
  - 01M9816FXTEQRH5NQT0DTGZQRJ
  - 01M9RPDZSKFPSC9ZCMJASESS6P
related:
  - 01M803BW9Q21K6F982HTHT600Q
  - 01M67K7JAF6R9N2VSPEW3CBCN6
follows: 01M9816FXTEQRH5NQT0DTGZQRJ
commits: []
created-at: 2026-12-09T12:49:24Z
updated-at: 2026-12-13T21:55:22Z
updated-by: Berk
---

# Fester Board-Bench: ein eingefrorener Satz goldener Tickets mit Basislinie, den man nach einem Modellwechsel neu faehrt

## Definition of Done

- [ ] Der goldene Satz liegt als Datei im Repo: pro Ticket Handle, Basis-Commit, zurueckgehaltene Testdateien, Groessenklasse, Datum des angenommenen Commits
- [ ] Eine Basislinie liegt im Repo: Ergebnis eines Laufs mit den Lanes von master, mit Datum, jaira-Version und Modell-IDs
- [ ] Ein Aufruf faehrt die aktuellen Lanes gegen den Satz und zeigt gegen die Basislinie: Bestehensquote, Kosten pro bestandenem Ticket, Differenz mit 95%-Konfidenzintervall
- [ ] Die Streuung zwischen zwei Laeufen mit gleichem Modell und gleichen Lanes ist einmal gemessen und steht in der Doku als Schwelle, unter der ein Unterschied nichts heisst
- [ ] Die Doku sagt, wann man den Bench faehrt, wie man ihn liest und wie man ein gealtertes goldenes Ticket austauscht

## Options

- [ ] brainstorm
- [ ] planning

## Plan

<Steps, in order — filled in by the pre-process step, or by you.>

## Progress

