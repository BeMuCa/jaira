---
id: 01MAWXY73RWAJD8WH1M33RYR2E
title: "jaira web: Notifications und Chat wie im Terminal, mit den Fragen aus dem Cockpit"
status: backlog
ready: true
creator: alex
assignee: alex
goal: Am Handy oder im Browser sieht man dieselben Notifications wie im Terminal und schreibt mit den Leuten des Projekts.
context: |-
  Alex am 2026-12-27: Berks Chat und Notifications aus dem Terminal samt unseren Fragen aus dem Cockpit auch ins Web.
  Im Terminal: Taste i, zwei Reiter, Notification und Chat; Daten aus core/inbox (Derive, Rows, Box.Chats), Senden wie 'jaira msg'.
  Im Web gibt es heute Waiting und Overview mit den Fragen des Cockpits (POST /api/asks, /api/asks/answers), aber weder Notifications noch Chat.
  @ in einer Nachricht zeigt auf ein Ticket oder einen Milestone (inbox.Mentions), nicht auf eine Person.
  Nachrichten sind verschluesselt (SA3BER); der Schluessel liegt auf dem Rechner, auf dem 'jaira web' laeuft. Wer die Seite ueber --allow-host oeffnet, darf darum erst nach dem Entsperren lesen und schreiben.
  PB664F (Berk) beantwortet Ticket-Fragen im Browser fuer Leute ohne registriertes Geraet; das bleibt dort.
definition-of-done: "Eine Seite 'Messages' hat die Reiter Notifications und Chat; die Notifications zeigen dieselben Eintraege in derselben Reihenfolge wie Comms, dazu die offenen Fragen des Cockpits; ein Eintrag oeffnet sein Ticket oder seine Frage, und er laesst sich erledigen; Test"
tags:
  - web
blocked-by:
  - 01MAWXMRRZ61XRW6A7V5R20N86
related:
  - 01M8MATJVWTNTWS8075FVX6N7V
  - 01MAS4JM1N0HVYHB4WJKSA3BER
  - 01M6H737KDSDZK78K4KRPB664F
commits: []
created-at: 2026-12-27T23:38:56Z
updated-at: 2026-12-27T23:38:56Z
---

# jaira web: Notifications und Chat wie im Terminal, mit den Fragen aus dem Cockpit

## Definition of Done

- [ ] Eine Seite 'Messages' hat die Reiter Notifications und Chat; die Notifications zeigen dieselben Eintraege in derselben Reihenfolge wie Comms, dazu die offenen Fragen des Cockpits; ein Eintrag oeffnet sein Ticket oder seine Frage, und er laesst sich erledigen; Test
- [ ] Der Chat zeigt Personen mit Zahl ungelesener Nachrichten und den Verlauf; Senden geht denselben Weg wie 'jaira msg'; hat jemand keinen Schluessel, sagt die Seite, was diese Person tun muss; Test
- [ ] Ein Entwurf bleibt bei seiner Unterhaltung, auch nach Neuladen, und geht nie an jemand anderen; Test
- [ ] Ueber --allow-host kommt kein Text einer Nachricht oder Frage ohne entsperrtes Geraet aus der API, und Senden ist unterschrieben wie Execute; Test
- [ ] @Ticket und @Milestone in einer Nachricht sind anklickbar; Text wird nie als HTML ausgefuehrt; Test
- [ ] An einem Handy und am Rechner mit Bildschirmfotos geprueft; die Zahl des Ungelesenen steht an der Leiste
- [ ] core/release/notes/<ID>.md und 'jaira web --help'

## Options

- [ ] brainstorm
- [ ] planning

## Plan

<Steps, in order — filled in by the pre-process step, or by you.>

## Progress

