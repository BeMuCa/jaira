---
id: 01MAZ18HEJ6T00CSAXSKNDA9F2
title: "Einen zweiten Computer einrichten: ein Befehl auf jeder Seite, keine Skripte"
status: backlog
ready: true
creator: Sascha
assignee: Sascha
goal: "Wer Worker auf einem zweiten eigenen Computer laufen lassen will, gibt dort einen Befehl ein und beantwortet hoechstens zwei Fragen."
context: |-
  Wunsch von Alex am 2026-12-28: 'надо это легче сделать через jaira без скриптов' (einfacher, ueber jaira, ohne Skripte).
  An dem Tag waren es sieben Befehle und ein Python-Skript, rund 40 Minuten: whoami --set --join, inbox, people trust --own (auf beiden Seiten), worker allow, max-workers von Hand in ~/.jaira/settings.json, worker listen.
  Woran es hing: das Board war mit dem falschen Remote verbunden und der Schluessel kam nicht an; die Zeile 'Sascha' galt nicht als eigene; ein Befehl lief im Fenster des Servers; max-workers fehlte und liess sich nur in der Datei setzen.
  Was bleibt: nur ein Mensch am Terminal darf einem Computer erlauben, hier Agenten zu starten.
definition-of-done: "'jaira worker setup' auf dem neuen Computer fuehrt durch alles: Name, Remote, Schluessel, Erlaubnis, Zahl der Worker; es macht selbst, was es kann, fragt nur das Offene und startet am Ende listen; Test"
tags:
  - cli
blocked-by: []
related:
  - 01MAZ0W76FQQP7KTD9BZY1ZRXJ
commits: []
created-at: 2026-12-28T19:15:29Z
updated-at: 2026-12-28T19:15:29Z
---

# Einen zweiten Computer einrichten: ein Befehl auf jeder Seite, keine Skripte

## Definition of Done

- [ ] 'jaira worker setup' auf dem neuen Computer fuehrt durch alles: Name, Remote, Schluessel, Erlaubnis, Zahl der Worker; es macht selbst, was es kann, fragt nur das Offene und startet am Ende listen; Test
- [ ] Beide Seiten zeigen denselben kurzen Code; die Person vergleicht ihn und bestaetigt auf jeder Seite einmal; ohne diese Bestaetigung wird nichts erlaubt; Test
- [ ] Nur am Terminal: ein Agent, eine Pipe oder ein anderer Computer bekommt eine Absage; Test
- [ ] Die Zahl der Worker laesst sich mit einem Befehl und auf der Settings-Seite setzen; Vorschlag nach Kernen und freiem Speicher; Test
- [ ] Jeder Schritt sagt, auf welchem Computer man ist; auf dem falschen sagt er es, statt Erfolg zu melden; Test
- [ ] Ein zweiter Lauf macht dort weiter, wo der erste stehen blieb, und aendert Fertiges nicht; Test
- [ ] 'jaira worker setup --check' sagt je Punkt, was fehlt, mit dem naechsten Befehl; Test
- [ ] Auf Wunsch laeuft listen nach dem Anmelden von selbst (systemd --user, sonst sagt es, dass es nicht geht)
- [ ] docs/COMMANDS.md und core/release/notes/<ID>.md

## Options

- [ ] brainstorm
- [ ] planning

## Plan

<Steps, in order — filled in by the pre-process step, or by you.>

## Progress

