---
id: 01MAZN7BB5AGJK131NKVH52JTE
title: Der Bughunt uebersieht Code aus geloesten Merge-Konflikten und einen offenen Blocker am Tor
status: backlog
ready: true
creator: Sascha
assignee: Sascha
goal: "Was nach der letzten Jagd entstand oder offen blieb, haelt das Tor vor signoff auf."
context: |-
  Vier Raender aus dem Review von ESGK5H, die ersten zwei sind nachgestellt:
  1. core/gitrepo/hunt.go HuntPlan (rev-list --no-merges): Code, der erst beim Loesen eines Merge-Konflikts entstand, gilt als gelesen.
  2. core/gate/gate.go huntAgainstMove: findet die Abschlussjagd einen Blocker und niemand behebt ihn, laesst das Tor nach signoff durch. Nur hunt-verdict und die Rollen halten ihn auf.
  3. hunt.go readHunts: stirbt ein Jaeger zwischen Blocker-Notiz und Schlusszeile, zaehlt der behobene Blocker fuer die naechste saubere Jagd.
  4. hunt.go decisionByAgent: Agenten werden an einer Namensliste erkannt; 'jaira-role-lane' oder 'testing' heben die Grenze auf.
  Dazu aus PX0WQ0: ein Pfad mit Leerzeichen in der Schlusszeile gilt als zwei unbekannte Dateien.
definition-of-done: "Merges des Tickets, deren Datei von beiden Eltern abweicht, zaehlen fuer die Jagd und fuer das Tor; Test"
tags:
  - core
blocked-by: []
related: []
follows: 01MAY9HGH2NHQPDDJY8PESGK5H
commits: []
created-at: 2026-12-29T01:04:21Z
updated-at: 2026-12-29T01:04:21Z
---

# Der Bughunt uebersieht Code aus geloesten Merge-Konflikten und einen offenen Blocker am Tor

## Definition of Done

- [ ] Merges des Tickets, deren Datei von beiden Eltern abweicht, zaehlen fuer die Jagd und fuer das Tor; Test
- [ ] Ein offener Blocker der letzten Jagd verweigert signoff; Test
- [ ] Eine Blocker-Notiz ohne Schlusszeile faerbt die naechste saubere Jagd nicht; Test
- [ ] Nur Teamlead oder Person hebt die Grenze auf, ohne Liste von Agentennamen; Test
- [ ] Pfade mit Leerzeichen ueberstehen die Schlusszeile; Test
- [ ] core/release/notes/<ID>.md

## Options

- [ ] brainstorm
- [ ] planning

## Plan

<Steps, in order — filled in by the pre-process step, or by you.>

## Progress

