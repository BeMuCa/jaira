---
id: 01M96YGBHG4YY3Q6EPJRVCFNHX
title: "Notizklassen vereinfachen: nur blocker und edge bleiben, limit und elsewhere entfallen - Vorschlag an den Autor von GY8T52"
status: ideas
ready: false
creator: Berk
goal: "Mit dem Teamkollegen, der GY8T52 (Notizklassen) und TWRAP8 (Signoff-Rolle) gebaut hat, entscheiden, ob die Klassen limit und elsewhere wegfallen koennen."
context: |-
  Heute schreibt die Review-Lane jede Notiz mit einer von vier Klassen: blocker, note: edge (Luecke in ~10 min schliessbar), note: limit (bewusste Grenze, keine Arbeit), note: elsewhere (echter Fehler ausserhalb dieses Tickets, soll anderswo behoben werden). Definiert in core/lane/builtin/40-review.md:56-83, gelesen im Cockpit (core/mod/builtin/jaira-cockpit/hooks/board.ts:945-994) und in der Signoff-Rolle.
  Sicht berkc 07.12: fuer die Entscheidung zaehlen nur blocker und edge. limit ist reine Info. elsewhere ist unklar: es ist ein Fehler, der NICHT in diesem Ticket behoben wird - entweder wird er an ein anderes Ticket uebergeben (dann ist es Arbeit, keine Info) oder er ist nur Info (dann unnoetig).
  Fable-Urteil 01.12: Klassen behalten, weil sie einen belegten Farbfehler beheben; schwach ist, dass eine Notiz ohne Klasse stillschweigend als edge zaehlt (board.ts:994).
  Moegliche Loesung: elsewhere erzeugt automatisch ein Folge-Ticket oder verweist auf eins und verschwindet aus der Abnahme; limit wird nur als Zahl eingeklappt gezeigt.
  Zeitpunkt: wenn Chat und Benachrichtigungen (WQNRQN/VX6N7V) fertig sind, per jaira msg an den Teamkollegen schicken; daher blocked-by VX6N7V.
definition-of-done: Der Teamkollege hat den Vorschlag bekommen (jaira msg) und entschieden; Entscheidung als Note
tags:
  - gates
blocked-by:
  - 01M8MATJVWTNTWS8075FVX6N7V
related: []
commits: []
created-at: 2026-12-07T00:29:51Z
updated-at: 2026-12-07T00:29:51Z
---

# Notizklassen vereinfachen: nur blocker und edge bleiben, limit und elsewhere entfallen - Vorschlag an den Autor von GY8T52

## Definition of Done

- [ ] Der Teamkollege hat den Vorschlag bekommen (jaira msg) und entschieden; Entscheidung als Note
- [ ] Bei Ja: Folge-Ticket fuer die Umsetzung (Lane-Text, Cockpit, Signoff-Rolle, Tests) angelegt

## Options

- [ ] brainstorm
- [ ] planning

## Plan

<Steps, in order — filled in by the pre-process step, or by you.>

## Progress

