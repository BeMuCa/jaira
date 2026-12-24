---
id: 01MAKNP806DQ2JN12FHRP2KEE6
title: Ein Handy wird einmal registriert und entscheidet in allen Projekten von jaira web
status: backlog
ready: true
creator: Sascha
assignee: Sascha
goal: Eine Person registriert ihr Handy einmal und entsperrt mit einem Face ID alle Projekte desselben Rechners.
context: |-
  Heute gehoert ein registriertes Handy zu einem Repo: die Ablage liegt unter dem Zustand des Repos (phonesOf in internal/cli/web_phone.go). Zeigt jaira web mehrere Projekte (Ticket davor), muesste man sich je Projekt neu registrieren und entsperren.
  Entschieden von Alex am 2026-12-24: ein Face ID fuer alle Projekte; eigenes Ticket, weil es die Sicherheit betrifft.
  Regeln aus KZ1CGZ bleiben: Einmalcode nur am Terminal, Sitzung 12 Stunden, jede Entscheidung unterschrieben, gilt einmal und nur fuer das Ticket wie angezeigt, das Cockpit prueft noch einmal. Siehe core/phone und docs/PHONE.md.
  Falle: gilt eine Unterschrift in allen Projekten, muss das Projekt mit unterschrieben sein, sonst liesse sich eine Entscheidung in ein anderes Projekt tragen.
  Auf dem Server ist schon ein iPhone fuer ein Projekt registriert: es soll ohne neue Registrierung weiter gehen.
definition-of-done: "Ein Code, eine Registrierung, eine Entsperrung: danach lassen sich Entscheidungen und Bitten in jedem Projekt desselben jaira web unterschreiben; Test mit zwei Projekten"
tags:
  - web
blocked-by: []
related: []
follows: 01MAKNP3FGBRC45JF4BTP0HR0G
commits: []
created-at: 2026-12-24T09:21:36Z
updated-at: 2026-12-24T09:21:36Z
---

# Ein Handy wird einmal registriert und entscheidet in allen Projekten von jaira web

## Definition of Done

- [ ] Ein Code, eine Registrierung, eine Entsperrung: danach lassen sich Entscheidungen und Bitten in jedem Projekt desselben jaira web unterschreiben; Test mit zwei Projekten
- [ ] Die Unterschrift nennt das Projekt; eine Entscheidung oder Bitte aus Projekt A wird in Projekt B abgelehnt, auch bei gleicher Ticket-Id; Test
- [ ] Ein vorher je Projekt registriertes Handy geht nach dem Update weiter, ohne neue Registrierung; Test
- [ ] 'jaira web phone ls|rm' gelten fuer alle Projekte; ein entferntes Handy entscheidet nirgends mehr, offene Entscheidungen in jedem Projekt werden abgelehnt; Test
- [ ] 'Sperren' und Ablauf nach 12 Stunden gelten fuer alle Projekte zugleich; Test
- [ ] docs/PHONE.md und core/release/notes/<ID>.md sagen, dass ein Handy jetzt alle Projekte dieses Rechners entscheidet

## Options

- [ ] brainstorm
- [ ] planning

## Plan

<Steps, in order — filled in by the pre-process step, or by you.>

## Progress

