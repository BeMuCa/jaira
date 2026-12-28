---
id: 01MAYB1XFT451D13PP5V8TNTDK
title: jaira people alias loescht bei zwei gleichnamigen Zeilen auch die falsche
status: backlog
ready: true
creator: alex
assignee: alex
goal: "Ein people-Befehl entfernt nie Namen, Computer-ids oder Schluessel einer Zeile, die er nicht zusammenfuehrt."
context: |-
  Stehen in der Personenliste zwei Zeilen mit demselben Namen, loescht 'jaira people alias' beide. Aliase, Computer-id und Schluessel der zweiten sind weg, ohne Meldung.
  Nachgestellt am 2026-12-28 mit einem Scratch-Test im Paket core/people: Zeilen 'alice: al', 'bob: <Schluessel>' und 'bob: robert, id=abc123', dann Alias(alice, bob). Ergebnis ohne Fehler: nur alice bleibt, robert und id=abc123 fehlen.
  Ursache: core/people/people.go Zeile 559, join loescht nach Namen (slices.DeleteFunc auf x.Name) statt nach der Stelle in der Liste.
  Selten: jaira schreibt selbst keine zwei gleichnamigen Zeilen. Es braucht eine Bearbeitung von Hand oder einen fremden Push.
  Gefunden von einem Bughunt-Agenten bei der Probe zu ESGK5H.
definition-of-done: join entfernt genau die zusammengefuehrte Zeile; Test mit zwei gleichnamigen Zeilen in beiden Reihenfolgen
tags:
  - cli
blocked-by: []
related: []
commits: []
created-at: 2026-12-28T12:47:23Z
updated-at: 2026-12-28T12:47:23Z
---

# jaira people alias loescht bei zwei gleichnamigen Zeilen auch die falsche

## Definition of Done

- [ ] join entfernt genau die zusammengefuehrte Zeile; Test mit zwei gleichnamigen Zeilen in beiden Reihenfolgen
- [ ] Alle anderen Stellen in core/people, die eine Zeile nach Namen loeschen, sind geprueft und im Ticket genannt
- [ ] Release Note in core/release/notes/<ID>.md

## Options

- [ ] brainstorm
- [ ] planning

## Plan

<Steps, in order — filled in by the pre-process step, or by you.>

## Progress

