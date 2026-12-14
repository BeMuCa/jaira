---
id: 01M566R38Q7ZZPW3SP5G57TDND
title: "In den Einstellungen waehlt man, welche Boards der Teamlead fuer neue Tickets nehmen darf"
status: human
ready: true
creator: berkc
assignee: Berk
goal: "Der Mensch schaltet in den Einstellungen Boards fuer den Teamlead an oder aus; der Teamlead ordnet neue Tickets nur aktiven Boards zu, nach Name und Beschreibung."
context: |-
  Berk am 18.10.: 'Der Teamlead soll entscheiden, welches Board fuer welche Aufgabe genommen wird. Die Boards brauchen eine Beschreibung, die dem Agenten sagt, ob ein Ticket dorthin gehoert. Und der User kann in den Einstellungen auswaehlen, welche Boards fuer den Teamlead aktiv sind. Wir koennen z.B. zwei Boards fuer UI-Tickets haben, dann waehlt man eins davon aus.'
  Was es schon gibt (seit 0.5.3, S0EG0M/8NHD8Q done): jedes Board hat eine Datei 'description' in seinem Lanes-Ordner; 'jaira boards' listet Name, offene Tickets und Beschreibung; core/role/builtin/jaira-teamlead/SKILL.md (ab Zeile ~107) liest 'jaira boards' und legt ein Ticket auf das Board, dessen Beschreibung passt - passen zwei oder fehlt eine Beschreibung, fragt er den Menschen.
  Was fehlt: es gibt keinen Schalter 'aktiv fuer den Teamlead'. Zwei passende Boards fuehren heute immer zur Rueckfrage.
  Offen fuer brainstorm: wo der Schalter liegt - im Repo und geteilt (das Team sieht dieselbe Auswahl) oder pro Person in ~/.jaira/settings.json; was 'jaira boards' und 'jaira create' fuer ein inaktives Board tun (nur der Teamlead filtert, oder alle); Anzeige im Settings-Screen (S) der TUI.
  Verwandt: Y2C9QN (Boards anlegen aus Typen, dort muss eine Beschreibung Pflicht werden).
definition-of-done: "Im Settings-Screen (S) gibt es eine Liste der Boards mit Name, Beschreibung und einem Schalter aktiv/inaktiv"
tags:
  - tui
blocked-by: []
related: []
commits: []
created-at: 2026-10-18T00:31:52Z
updated-at: 2026-12-14T00:01:06Z
updated-by: Berk
question: "57TDND ablehnen? Der Schalter aktiv/inaktiv ist mit KVMG0K gebaut (.jaira/active-boards, b-Fenster). Der Rest steht jetzt in 1Z6MRY: Liste in den Settings, 'jaira boards' zeigt aktiv, Teamlead nimmt nur aktive Boards. A) ablehnen als ersetzt: 'jaira reject 57TDND --why \"ersetzt durch KVMG0K und 1Z6MRY\" --force' (kostet nichts). B) offen lassen und nach 1Z6MRY schliessen (doppelte Buchfuehrung). Empfehlung: A."
rejected-kind: obsolete
rejected-why: "Berk 14.12.2026 im Chat (accept all): ersetzt durch KVMG0K (Schalter aktiv/inaktiv, .jaira/active-boards, b-Fenster) und 1Z6MRY (Liste in den Settings). Claude hat den Befehl auf sein Wort ausgefuehrt."
rejected-by: Berk
rejected-at: "2026-12-14T00:01:06Z"
---

# In den Einstellungen waehlt man, welche Boards der Teamlead fuer neue Tickets nehmen darf

## Definition of Done

- [ ] Im Settings-Screen (S) gibt es eine Liste der Boards mit Name, Beschreibung und einem Schalter aktiv/inaktiv
- [ ] 'jaira boards' zeigt den Schalter und '--json' gibt ihn aus
- [ ] jaira-teamlead nimmt nur aktive Boards in Betracht; ein Test oder Skill-Text pinnt das
- [ ] Tests; Release-Note

## Options

- [ ] brainstorm
- [ ] planning

## Plan

<Steps, in order — filled in by the pre-process step, or by you.>

## Progress
- **2026-11-30 02:39 · Berk** — Teamlead 2026-11-30: Stand am Code. KVMG0K (signoff, origin/feat/KVMG0K-board-switch) hat den Schalter gebaut: .jaira/active-boards im Repo (geteilt), Leertaste im b-Fenster. Damit ist die offene Frage 'Repo oder pro Person' entschieden und DoD 1 fast da. KVMG0K fasst 'jaira boards' (internal/cli/boards.go) und den Teamlead-Skill nicht an - DoD 2 und 3 fehlen noch. Die Liste in den Settings ist 1Z6MRY. Vorschlag: DoD 2 und 3 wandern als zwei Punkte nach 1Z6MRY (dort eingetragen), dieses Ticket wird abgelehnt als ersetzt. Ablehnen ist Berks Sache - deshalb human.
