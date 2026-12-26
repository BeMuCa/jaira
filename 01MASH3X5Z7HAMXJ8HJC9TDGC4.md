---
id: 01MASH3X5Z7HAMXJ8HJC9TDGC4
title: "Freiheitsgrad der Agenten als Einstellung: Fragen, Kritisches, Pirate"
status: backlog
ready: false
creator: Berk
goal: "Unter Settings (S) waehlt man, wie frei Agenten in diesem Repo arbeiten: 'alles fragen', 'nur Kritisches fragen' oder 'Pirate' (alles erlaubt). Pro Stufe ist einstellbar, was erlaubt ist; eine mitgelieferte Gefahrenliste laesst sich mit einem Haken auch im Pirate-Modus verbieten."
context: |-
  Ausloeser: ZE9WZC fragt, ob .claude/settings.json git push und gh pr create verbietet oder nachfragt (heute: beides deny, dadurch kann auch /jaira-role-pr nicht pushen).
  Berk am 26.12.: statt einer festen Antwort eine Einstellung mit drei Stufen.
  - Stufe 1 'alles fragen', Stufe 2 'nur das Kritischste fragen', Stufe 3 'Pirate': jaira gibt dem Agenten Erlaubnis fuer alles.
  - Je Stufe einstellbar, was im Hintergrund wirklich erlaubt ist.
  - Mitgelieferte Gefahrenliste, als ein Block zuschaltbar, damit niemand selbst daran denken muss: rm -rf/-fr, git reset --hard, git filter-branch, gh pr merge, tmux kill-server. Auch im Pirate-Modus abwaehlbar (deny).
  - Die Harness-Erlaubnis (Claude Code permissions) steht ueber der jaira-Einstellung: erlaubt jaira etwas, das der Harness verbietet, fragt der Agent nach und folgt sonst dem Harness. Im Chat darf er anbieten, die Harness-Einstellung an die jaira-Stufe anzugleichen.
  - Der Agent darf die Einstellung nur auf ausdruecklichen Befehl der Person aendern, nie von sich aus, und meldet danach strukturiert, was sich geaendert hat.
  Offen: wie die Stufen in .claude/settings.json (allow/ask/deny) uebersetzt werden und wo jaira die Auswahl speichert (~/.jaira/settings.json oder Board).
definition-of-done: Settings (S) zeigt die drei Stufen und die aktive ist waehlbar
tags: []
blocked-by: []
related: []
follows: 01M5MNWG4WFAPP5YE4T0ZE9WZC
commits: []
created-at: 2026-12-26T15:57:08Z
updated-at: 2026-12-26T15:57:08Z
---

# Freiheitsgrad der Agenten als Einstellung: Fragen, Kritisches, Pirate

## Definition of Done

- [ ] Settings (S) zeigt die drei Stufen und die aktive ist waehlbar
- [ ] Pro Stufe laesst sich einsehen und aendern, welche Befehle erlaubt, nachgefragt oder verboten sind
- [ ] Die Gefahrenliste ist als ein Block zuschaltbar und wirkt auch im Pirate-Modus als deny
- [ ] Eine Agenten-Rolle aendert die Einstellung nur auf Befehl der Person und gibt danach die Aenderungen strukturiert aus
- [ ] Weicht die Harness-Erlaubnis ab, fragt der Agent nach und folgt sonst dem Harness

## Options

- [ ] brainstorm
- [ ] planning

## Plan

<Steps, in order — filled in by the pre-process step, or by you.>

## Progress

