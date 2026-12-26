---
id: 01M9DDXBZQK4W0C3JZADXW8KMC
title: "Wer jaira schon nutzt, wird einmal nach seinem jaira-Namen gefragt und kann ihn selbst setzen"
status: backlog
ready: true
creator: Berk
assignee: Berk
goal: "Jeder Mensch auf einem Board waehlt seinen jaira-Namen selbst, einmal, ohne die people-Liste von Hand zu pflegen."
context: |-
  Heute fragt jaira niemanden nach seinem Namen. Der Name ist git user.name, ausser jemand hat dich mit 'jaira people alias' eingetragen.
  Folgt auf DVPAPE (abgelegt 23.11., Release 0.6.6). Es hat nur die people-Liste auf refs/jaira/people geliefert, dazu 'jaira people alias/rename' und 'jaira whoami' (core/identity/identity.go Current).
  Drei DoD-Punkte von DVPAPE wurden fallengelassen: Abfrage beim ersten Start, lokale nicht eingecheckte Einstellung, Abfrage in jaira web.
  Auf diesem Board hat Sascha am 24.11. mit seinen Befehlen 'Berk: BeMuCa, berkc' angelegt (Commits 244a87c1b bis f35141c1b). Berk selbst hat das nie gewaehlt.
  Berk am 09.12.: 'wir sollten das umsetzen damit das ticket fertig ist'.
  Agenten laufen ohne Terminal: sie duerfen nie gefragt werden und nie haengen bleiben.
definition-of-done: "Startet ein Mensch jaira interaktiv (TUI, Terminal) und steht seine git-Identitaet in keinem people-Eintrag, fragt jaira einmal nach dem Namen, mit dem git-Namen als Vorschlag"
tags:
  - cli
blocked-by: []
related: []
commits: []
created-at: 2026-12-09T12:54:33Z
updated-at: 2026-12-26T16:55:05Z
updated-by: Berk
claimed-by: XW8KMC-worker
claimed-at: 2026-12-26T16:55:05Z
---

# Wer jaira schon nutzt, wird einmal nach seinem jaira-Namen gefragt und kann ihn selbst setzen

## Definition of Done

- [ ] Startet ein Mensch jaira interaktiv (TUI, Terminal) und steht seine git-Identitaet in keinem people-Eintrag, fragt jaira einmal nach dem Namen, mit dem git-Namen als Vorschlag
- [ ] Ohne Terminal, mit --json oder mit JAIRA_SESSION_ID fragt jaira nie und wartet nie auf Eingabe
- [ ] Die Antwort landet als Alias in refs/jaira/people; eine lokale, nicht eingecheckte Einstellung merkt sich, dass gefragt wurde, auch bei Ablehnung
- [ ] Ein Befehl setzt den eigenen Namen ohne Kenntnis der git-Identitaet (z. B. 'jaira whoami --set <name>')
- [ ] jaira web fragt einen Nutzer ohne Namen dasselbe
- [ ] Entschieden und notiert: alte Tickets werden umgeschrieben oder nur ueber den Alias unter dem neuen Namen gelesen
- [ ] Release-Notiz in core/release/notes/<HANDLE>.md
- [ ] Der Name gilt pro PC: er steht einmal in der globalen jaira-Ablage (~/.jaira) und gilt in jedem Repo auf diesem Rechner; ein zweites Repo fragt nicht noch einmal; Test
- [ ] Auch die Einrichtung im Terminal (jaira init und was dort zum Einrichten gehoert) fragt nach dem Namen, nach denselben Regeln: nur mit Terminal, git-Name als Vorschlag, hoechstens einmal pro PC; Test
- [ ] Der gewaehlte Name ist der, unter dem die Person im jaira-Chat und in jaira people steht; Test

## Options

- [ ] brainstorm
- [ ] planning

## Plan

<Steps, in order — filled in by the pre-process step, or by you.>

## Progress
- **2026-12-26 16:52 · Berk** — Entscheidung der Person 2026-12-26: Name pro PC in der globalen jaira-Ablage; Abfrage beim ersten Start UND beim Einrichten im Terminal; derselbe Name steht im Chat. Soll in den naechsten Sammel-PR (Basis: chore/merge-done-2026-12-26b).
