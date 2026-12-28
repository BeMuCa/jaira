---
id: 01MAZ2QC6916BDCT6F2BJ27MD3
title: "Die Forge-Erkennung liest den Host, und glab-Fehler nennen ihren Grund"
status: backlog
ready: false
creator: Sascha
goal: "jaira erkennt GitHub oder GitLab am Host von origin, und eine Fehlermeldung von glab nennt den Grund"
context: |-
  jaira haelt manche GitLab-Repos fuer GitHub und umgekehrt.
  core/pr/forge.go namedBy sucht 'github.com' und 'gitlab' in der ganzen Adresse von origin, auch im Pfad und im Benutzernamen.
  Beispiel: https://gitlab.com/mirror/github.com-tools.git gilt als github, https://gitlab-bot:x@bitbucket.org/o/r.git als gitlab.
  Folge: gh wird nach einem GitLab-Projekt gefragt; mit .jaira/tests ci gilt still 'affected'. Umweg heute: git config jaira.forge gitlab.
  Zweitens: core/pr/pr.go classify behaelt nur die erste Zeile von stderr. glab 1.114 beginnt jeden Fehler mit der Zeile 'ERROR', also steht nur 'glab: ERROR' da statt '404 Not Found'.
  Beides gab es vor 8TC0RA; gefunden bei der Fehlersuche dort am 2026-12-28.
definition-of-done: "namedBy entscheidet nach dem Host, nicht nach Pfad oder Benutzername; Test mit den Adressen aus dem Kontext"
tags:
  - cli
  - ci
blocked-by: []
related: []
follows: 01MAY96P52Z13MG9ZBH18TC0RA
commits: []
created-at: 2026-12-28T19:41:04Z
updated-at: 2026-12-28T19:41:12Z
updated-by: Sascha
---

# Die Forge-Erkennung liest den Host, und glab-Fehler nennen ihren Grund

## Definition of Done

- [ ] namedBy entscheidet nach dem Host, nicht nach Pfad oder Benutzername; Test mit den Adressen aus dem Kontext
- [ ] Ein Fehler von glab, der mit der Zeile 'ERROR' beginnt, nennt den Grund (z. B. 404 Not Found); Test

## Options

- [ ] brainstorm
- [ ] planning

## Plan

<Steps, in order — filled in by the pre-process step, or by you.>

## Progress

