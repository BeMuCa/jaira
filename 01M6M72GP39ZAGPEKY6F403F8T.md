---
id: 01M6M72GP39ZAGPEKY6F403F8T
title: "Schwarm-Board: mehrere Agenten entwickeln Ideen parallel, ein Overseer blockt verbotene Themen"
status: backlog
ready: true
creator: berkc
assignee: Berk
goal: "Ein eigener Board-Typ, in dem mehrere Agenten verschiedener Modelle und Anbieter Ideen zu einem Thema entwickeln, waehrend ein Overseer verbotene Themen stoppt."
context: |-
  Idee von berkc am 04.11.2026: 'Eine Debatte waere eine funny Idee fuer unser Ideen Board ... eine Schwarm-Debatte, man darf entscheiden wieviele Paare parallel brainstormen. Noch besser waere wenn man deren Temp aendern koennte, dann koennte man mehrere Levels abdecken.'
  Verwandt: ATDG74 (eine Lane von mehreren Agenten gleichzeitig, Schwarm) und ENCFVZ (Lane-Arten, die einen Skill starten).
  Offen: Claude Code setzt fuer Subagenten keine Temperatur - pruefen, ob das nur ueber die API (claude-api) oder ueber Modell/Effort als Ersatz geht.
  Offen: ob es eine Lane auf einem Ideen-Board ist oder ein Skill (/jaira-role-debate).
tags: []
blocked-by: []
related:
  - 01M67K72RDJY2N2R2KQGATDG74
commits: []
created-at: 2026-11-04T21:22:37Z
updated-at: 2026-12-28T01:16:42Z
updated-by: Berk
question: ""
round: 2
back-from: human
back-by: person
back-count: 1
---

# Schwarm-Debatte im Ideen-Board: mehrere Paare debattieren eine Idee parallel, mit einstellbarer Zahl und Temperatur

## Definition of Done

- [ ] Ein Board-Typ fuer den Schwarm ist mit 'jaira boards create --type' anlegbar; Test
- [ ] Je Agent der Schwarm-Lane sind Level, Modell und Anbieter einstellbar (haengt am Milestone fuer andere Anbieter)
- [ ] Jeder Agent meldet eine Idee dem Overseer, bevor er sie ausarbeitet; die Meldungen stehen nachlesbar am Ticket
- [ ] Der Overseer bekommt gesperrte Themen am Ticket oder Board und bricht einen Agenten ab, der eines verfolgt; ein Probelauf mit einem gesperrten Thema zeigt es
- [ ] Doppelte Ideen werden am Ende zusammen genannt, nicht abgebrochen
- [ ] Am Ende steht EINE Zusammenfassung am Ticket: Ideen, staerkste Argumente dafuer und dagegen, was gestoppt wurde und warum
- [ ] Release-Notiz unter core/release/notes/

## Options

- [ ] brainstorm
- [ ] planning

## Plan

<Steps, in order — filled in by the pre-process step, or by you.>

## Progress
- **2026-11-30 01:57 · Berk** — Brainstorm (Teamlead, 2026-11-30). Was der Code zeigt: es gibt kein Ideen-Board, nur die Lane ideas auf dem Board default, und die hat keinen Agentenschritt. jaira startet keine Agenten; eine Debatte kann also nur ein Skill sein, den eine Session ausfuehrt. Eine Rolle fuer rohe Ideen gibt es schon (core/role/builtin/jaira-role-brainstorm), sie arbeitet mit einem Agenten und ohne Gegenrede. ENCFVZ (signoff, nicht gemergt) bringt 'skill: <name>' in der Lane-Datei: eine Lane, die nur einen Skill startet. FSPJP9 (human) bringt agents: N.
Temperatur: das Agent-Werkzeug von Claude Code nimmt je Subagent nur Modell und Effort, keine Temperatur (am Schema des Werkzeugs in dieser Session gelesen). Eine echte Temperatur ginge nur ueber die API mit eigenem Schluessel und eigenem Aufruf-Code - das waere eine Laufzeit-Abhaengigkeit und ein Runner, beides schliesst das Projekt aus. Nicht geprueft: ob 'claude -p' einen Temperatur-Schalter hat.
Wege: A) nur ein Skill jaira-role-debate <ticket> [--pairs N]: je Paar ein Pro- und ein Contra-Agent, 2 Runden, die Paare unterscheiden sich durch Modell und Effort statt Temperatur (z.B. cheap/low, cheap/high, strong/high), Speicherregel wie bei FSPJP9 (free -h, unter 2 GiB nacheinander, nie mehr als 4 zugleich), EINE Zusammenfassung als Notiz am Ticket: staerkstes Pro, staerkstes Contra, was offen bleibt. Kostet: eine SKILL.md plus shipped.sha256, kein Binary-Code; je Lauf 2xN Agenten mal 2 Runden an Tokens. B) wie A, dazu eine mitgelieferte Lane 'debate' zwischen ideas und backlog mit skill: jaira-role-debate. Kostet zusaetzlich eine Lane-Datei, haengt an ENCFVZ (muss erst gemergt sein) und aendert die Lane-Reihenfolge fuer alle Boards. C) nicht bauen: jaira-role-brainstorm um einen Gegenredner erweitern (ein Absatz), kein Schwarm. Am kleinsten, aber nicht das, was am 04.11. gewuenscht war. D) echte Temperatur ueber die API: bricht 'keine Laufzeit-Abhaengigkeit' - nicht empfohlen.
Empfehlung: A. Der Skill laesst sich spaeter mit einer Zeile in eine Lane haengen (B), sobald ENCFVZ da ist. Gemessen am Projekt ('kleiner als paca') ist das eine Spielerei; dass sie gebaut wird und dass Modell/Effort die Temperatur ersetzt, ist Berks Entscheidung - deshalb human. Die DoD ist noch der Platzhalter und wird nach der Antwort geschrieben.
- **2026-12-28 01:11 · Berk** — Berk 28.12.2026, Antwort: kein reiner Skill, sondern ein eigenes Board. (1) Mehrere Agenten entwickeln Ideen zu einem Thema; je Agent sind Level, Modell und Anbieter waehlbar. (2) Ein Overseer/Watchdog schaut zu: die Agenten melden ihm jede Idee, er kennt gesperrte Themen und bricht einen Agenten ab, der eines verfolgt. Er meldet auch, wenn zwei dieselbe Idee verfolgen; ob das stoert, laesst Berk offen. Einschaetzung der Session dazu: der Overseer muss GLEICHZEITIG mit dem Schwarm laufen. Eine Lane danach kann niemanden mehr abbrechen, und zwei Lanes zugleich kann ein Board heute nicht (W5DJ0A). Vorschlag: der Overseer gehoert als eigener Agent zur Schwarm-Lane, nicht als Lane dahinter.
- **2026-12-28 01:16 · Berk** — 28.12.2026: je Agent eigenes Modell und Anbieter kommt mit 8RDZBQ (Milestone andere-ki-anbieter).
