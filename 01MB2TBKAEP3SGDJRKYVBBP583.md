---
id: 01MB2TBKAEP3SGDJRKYVBBP583
title: "Auf der Web-Seite laesst sich bestaetigen, dass ein Eintrag der Personenliste man selbst ist"
status: backlog
ready: true
creator: Berk
assignee: Berk
goal: "Wer jaira nur im Browser benutzt, kann dort selbst klaeren, welcher Eintrag der Personenliste zu ihm gehoert, und danach Nachrichten schreiben, ohne ein Terminal zu oeffnen."
context: |-
  Seit 2E5HTK verbindet ein Ja auf der Seite von jaira web nichts mehr, wenn der Schluessel des Rechners auf einem Eintrag steht, der nicht sicher der eigene ist; die Seite nennt nur den Terminal-Befehl.
  Grund: das Ja sagt nicht, welchen Eintrag die Seite gezeigt hat. Aendert sich die Liste vor dem Klick, landete der Schluessel bei einer fremden Person.
  Weg: die Seite schickt den gezeigten Eintrag mit, jaira lehnt jeden anderen ab. Braucht core/web.
definition-of-done: "Das Ja nennt den gezeigten Eintrag; hat er sich seitdem geaendert, wird nichts verbunden und die Seite fragt neu; Test"
tags:
  - web
blocked-by: []
related: []
follows: 01MB2MR1D8QZE3WXSP352E5HTK
commits: []
created-at: 2026-12-30T06:31:47Z
updated-at: 2026-12-30T06:41:53Z
updated-by: Berk
---

# Auf der Web-Seite laesst sich bestaetigen, dass ein Eintrag der Personenliste man selbst ist

## Definition of Done

- [ ] Das Ja nennt den gezeigten Eintrag; hat er sich seitdem geaendert, wird nichts verbunden und die Seite fragt neu; Test
- [ ] Nach dem Ja lassen sich Nachrichten auf der Seite senden; Test
- [ ] Release-Notiz in core/release/notes/<HANDLE>.md
- [ ] Auch 'jaira whoami --join' im Terminal und durch Agenten nennt den gezeigten Eintrag eindeutig, nicht nur den Namen; hat inzwischen jemand anders diesen Namen, wird nichts verbunden; Test

## Options

- [ ] brainstorm
- [ ] planning

## Plan

<Steps, in order — filled in by the pre-process step, or by you.>

## Progress

