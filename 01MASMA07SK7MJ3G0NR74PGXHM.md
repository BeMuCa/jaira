---
id: 01MASMA07SK7MJ3G0NR74PGXHM
title: Der Chat im Board zeigt alle aktiven Personen des Repos und man kann jeder direkt schreiben
status: backlog
ready: true
creator: Berk
assignee: Berk
goal: "Unter i > Chat stehen ohne Vorarbeit alle aktiven Personen des Repos mit ihrem jaira-Namen; man waehlt eine, sieht den Verlauf und schreibt ihr."
context: |-
  Heute listet der Chat nur Personen, mit denen es schon Nachrichten gibt (inbox.Partners in core/inbox/chat.go). Ohne Nachricht steht dort 'No messages yet.', und die erste Nachricht geht nur ueber den Befehl 'jaira msg'.
  Verlauf lesen und antworten geht im Board schon, sobald es eine Unterhaltung gibt.
  'jaira people' kennt die aktiven Personen (zugewiesen, angelegt oder committet in den letzten 30 Tagen). Dort steht auch 'github-actions', ein Bot.
  Ausloeser: Wunsch der Person am 26.12.2026. Wartet auf XW8KMC, damit jeder unter seinem selbst gewaehlten Namen erscheint.
  Bekannt: SA3BER (Kollege, in testing) verschluesselt Nachrichten und aendert dieselben Dateien; danach kann man nur Personen schreiben, deren Schluessel bekannt ist.
definition-of-done: "Der Chat listet alle aktiven Personen des Repos unter ihrem people-Namen, auch ohne Nachricht, dazu jeden, mit dem es schon Nachrichten gibt; jede Person einmal, trotz mehrerer Aliase; Test"
tags:
  - tui
blocked-by:
  - 01M9DDXBZQK4W0C3JZADXW8KMC
related: []
follows: 01M8MATJVWTNTWS8075FVX6N7V
commits: []
created-at: 2026-12-26T16:52:53Z
updated-at: 2026-12-26T17:46:29Z
updated-by: Berk
---

# Der Chat im Board zeigt alle aktiven Personen des Repos und man kann jeder direkt schreiben

## Definition of Done

- [ ] Der Chat listet alle aktiven Personen des Repos unter ihrem people-Namen, auch ohne Nachricht, dazu jeden, mit dem es schon Nachrichten gibt; jede Person einmal, trotz mehrerer Aliase; Test
- [ ] Man selbst und Bots wie github-actions stehen nicht in der Liste; Test
- [ ] Eine Person ohne Verlauf laesst sich waehlen und anschreiben, die erste Nachricht kommt bei ihr an; Test
- [ ] Wer ungelesene Nachrichten geschickt hat, ist in der Liste mit Anzahl erkennbar; Test
- [ ] Release-Notiz in core/release/notes/<HANDLE>.md; Hilfe (?) stimmt
- [ ] seen by a person: im Chat eine Person ohne Verlauf waehlen, schreiben, senden

## Options

- [ ] brainstorm
- [ ] planning

## Plan

<Steps, in order — filled in by the pre-process step, or by you.>

## Progress

