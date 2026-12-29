---
id: 01MAMHKH6VT77GNAJA6XDMGV6E
title: Eine Release-Adresse mit Benutzerteil gilt faelschlich als lokal und wird ueber http angenommen
status: backlog
ready: true
creator: Sascha
assignee: ""
goal: "http ist fuer JAIRA_RELEASE_API und JAIRA_RELEASE_DOWNLOADS nur erlaubt, wenn der wirkliche Host der eigene Rechner ist."
context: |-
  JAIRA_RELEASE_API=http://localhost:80@evil.example/x wird angenommen, obwohl der Host evil.example ist, unverschluesselt.
  Ursache: OverrideOf in core/selfupdate/selfupdate.go schneidet den Host am ersten Doppelpunkt ab, statt die Adresse zu parsen.
  Folge: checksums.txt kommt von derselben Adresse wie das Archiv, und am Ende wird die laufende Binary ersetzt.
  Umgekehrt wird http://[::1]:8080 abgelehnt, obwohl es lokal ist.
  Voraussetzung: jemand muss die Umgebungsvariable setzen koennen. Gefunden vom Bughunt zu XP80GG am 2026-12-24, war schon vorher da.
  Weg: url.Parse und Hostname(), Benutzerteil ablehnen.
definition-of-done: "Ein Test ueber die Adressklassen: Benutzerteil abgelehnt, fremder Host ueber http abgelehnt, localhost, 127.0.0.1 und [::1] mit und ohne Port angenommen, https wie bisher"
tags:
  - release
blocked-by: []
related: []
follows: 01MAKXYTGRBH51XAH0DYXP80GG
commits: []
created-at: 2026-12-24T17:29:28Z
updated-at: 2026-12-29T09:29:21Z
rejected-kind: obsolete
rejected-why: "Schon erledigt mit FVD0FM. Alex am 2026-12-29 im Chat: 'Тикеты можешь реджектен'."
rejected-by: Sascha
rejected-at: "2026-12-29T09:29:21Z"
updated-by: Sascha
---

# Eine Release-Adresse mit Benutzerteil gilt faelschlich als lokal und wird ueber http angenommen

## Definition of Done

- [ ] Ein Test ueber die Adressklassen: Benutzerteil abgelehnt, fremder Host ueber http abgelehnt, localhost, 127.0.0.1 und [::1] mit und ohne Port angenommen, https wie bisher

## Options

- [ ] brainstorm
- [ ] planning

## Plan

<Steps, in order — filled in by the pre-process step, or by you.>

## Progress

