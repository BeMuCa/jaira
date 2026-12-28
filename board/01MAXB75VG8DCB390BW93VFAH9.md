---
id: 01MAXB75VG8DCB390BW93VFAH9
title: "Reste an der Ticket-Sperre: fremde Sperre geloescht, zurueckgestellte Uhr, Restore ohne Sperre"
status: backlog
ready: true
creator: alex
assignee: alex
goal: "Eine Sperre schuetzt auch nach langem Einfrieren, nach einem Uhrsprung und beim Zurueckholen eines Tickets."
context: |-
  Funde des Bughunts von TJS93Y am 2026-12-28, alle aelter als TJS93Y, alle in core/ticket/store.go:
  - Freigeben loescht die Sperrdatei nach Namen, ohne zu pruefen, ob es noch die eigene ist. War ein Prozess ueber 30 s eingefroren (Laptop zu), trifft es die Sperre des naechsten; seit TJS93Y trifft auch das Auffrischen (holdLock) sie.
  - Das Alter einer Sperre haengt an der Uhr: wird sie zurueckgestellt, gilt eine tote Sperre so lange als frisch.
  - Restore/RestoreFrom nimmt die Ticket-Sperre nicht. (Archive, Delete und Logbook nehmen sie seit J1ZPNG.)
  - Mutate nahm die ID aus dem Dateinamen, auch wenn die Datei nur ueber die ID im Kopf gefunden wurde; nach J1ZPNG neu pruefen.
definition-of-done: "Jeder der vier Punkte ist am heutigen Code geprueft; was nicht mehr stimmt, steht als Notiz am Ticket"
tags:
  - concurrency
blocked-by: []
related:
  - 01MAX302MYZ6T24CN2C2TJS93Y
  - 01MASY0ABFWQ2FWCFGXXJ1ZPNG
commits: []
created-at: 2026-12-28T03:31:01Z
updated-at: 2026-12-28T03:31:01Z
---

# Reste an der Ticket-Sperre: fremde Sperre geloescht, zurueckgestellte Uhr, Restore ohne Sperre

## Definition of Done

- [ ] Jeder der vier Punkte ist am heutigen Code geprueft; was nicht mehr stimmt, steht als Notiz am Ticket
- [ ] Freigeben und Auffrischen treffen nur die eigene Sperrdatei; Test
- [ ] Eine tote Sperre mit einer Zeit in der Zukunft wird erkannt; Test
- [ ] Restore laeuft unter der Ticket-Sperre; Test
- [ ] core/release/notes/<ID>.md, falls Benutzer es merken

## Options

- [ ] brainstorm
- [ ] planning

## Plan

<Steps, in order — filled in by the pre-process step, or by you.>

## Progress

