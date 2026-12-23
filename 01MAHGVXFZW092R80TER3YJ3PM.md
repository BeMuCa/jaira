---
id: 01MAHGVXFZW092R80TER3YJ3PM
title: "Nach dem Release 0.6.15 im echten Betrieb ansehen: Haiku-Vermerk im Cockpit und der erste Worker auf dem Server"
status: backlog
ready: true
creator: Sascha
assignee: Sascha
goal: "Was nur eine Person am installierten Release sehen kann, ist gesehen, und was dabei nicht stimmt, steht als Ticket da."
context: |-
  Was fehlt: zwei Dinge aus 0.6.15 sind nur mit Tests geprueft und brauchen einen Blick auf die installierte Fassung.
  1. Der Vermerk, dass Haiku einen Bericht zurueckgehalten hat (aus 0E2HAS, ZZG7V8 und DY4JXP weitergereicht).
  2. Der erste echte Start eines Workers auf einer anderen Maschine (20VJQ3): bisher nur mit einem nachgestellten hc.
  Ein offener Schritt nach done sperrt die Ablage und damit den Pull Request des Tickets; deshalb stehen beide hier zusammen.
definition-of-done: "seen by a person: im Fenster Reports oder bei 'Held back:' steht am zurueckgehaltenen Bericht, dass Haiku es war"
tags:
  - cockpit
blocked-by: []
related: []
commits: []
created-at: 2026-12-23T13:18:50Z
updated-at: 2026-12-23T22:31:48Z
updated-by: Sascha
---

# Nach dem Release 0.6.15 im echten Betrieb ansehen: Haiku-Vermerk im Cockpit und der erste Worker auf dem Server

## Definition of Done

- [ ] seen by a person: im Fenster Reports oder bei 'Held back:' steht am zurueckgehaltenen Bericht, dass Haiku es war
- [ ] seen by a person: ein echter Start auf der Maschine: der Tab steht in der Herdr App beim Projekt, ebenso Review- und Bughunt-Tabs; eine Frage kommt an, die Antwort zurueck; Accept und Give back gehen; reap.sh raeumt nach dem Merge auf

## Options

- [ ] brainstorm
- [ ] planning

## Plan

<Steps, in order — filled in by the pre-process step, or by you.>

## Progress
- **2026-12-23 16:23 · Sascha** — Vorab gesehen am 2026-12-23 (Person, Herdr App): ein von Hand mit --label herdr.space gestarteter Tab auf dem Server steht nach 3 s unter der Maschine und in Agents, benannt nach seinem Ordner, nicht nach --name. Unter dem Teamlead haengt er nicht: hc nimmt ein Terminal aus WSL nicht als parent fuer eine andere Maschine. 'Trust this folder?' kommt je Ordner; ist dort einmal ~/projects bestaetigt, sollten die Worktrees darunter nicht mehr fragen (hier lokal so, auf dem Server noch nicht geprueft). Noch offen: Start ueber spawn.sh --on, Frage und Antwort, Accept, Give back, reap.
- **2026-12-23 22:31 · Sascha** — answer: От вас нужен ответ: слить в master PR для 2QX7EW, затем RWTD9G, а также K58ZK7, когда пройдут Linux и Windows, не дожидаясь macOS? -> довести все PR до маин
