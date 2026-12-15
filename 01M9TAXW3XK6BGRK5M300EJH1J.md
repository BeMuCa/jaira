---
id: 01M9TAXW3XK6BGRK5M300EJH1J
title: "Taste A öffnet 'Active Agents': Agenten mit Ticket, Session-ID, Board und Hierarchie"
status: backlog
ready: true
creator: Berk
assignee: Berk
goal: "Die Agentenliste verschwindet vom Board und öffnet sich mit A als Fenster: je Agent Ticket, Session-ID, Board, Rolle in einer Hierarchie (Teamlead > Worker > Subagent) und ein farbiger Ball für aktiv, wartend, fertig"
context: |-
  Was heute ist: Die Board-Ansicht zeigt unten die Sessions-Liste (internal/tui/view.go renderSessions, seit 8081e7da vom 11.08.2026). Boards mit arbeitendem Agent sind markiert seit 60816cf1e (13.08.2026). Beides immer sichtbar und nimmt Platz.
  Berk will (14.12.2026): die Liste hinter Taste A ('A Active Agents') verstecken und dort mehr sehen.
  Pro Zeile: Ticket-Handle, Session-ID (zum Referenzieren in Nachrichten), Board, Modell.
  Hierarchie: Teamlead oben, darunter seine Worker, darunter deren Subagenten.
  Ball-Farbe: grün = aktiv, gelb = wartet (z.B. auf Person oder Frage), grau = fertig/veraltet. Farbe zusätzlich zu einem Zeichen, damit es ohne Farbe lesbar bleibt.
  Bekannte Lücke: core/session/session.go Session hat nur id, ticket_id, focus, reasoning, model, host, pid, updated_at. Es gibt KEIN Feld für Eltern-Session oder Rolle. Für die Hierarchie braucht es ein neues Feld (z.B. parent und role), das jaira claim / die Skills setzen. Das ist ein Formatwechsel: alte Session-Dateien ohne Feld müssen weiter lesbar sein (als Wurzel ohne Rolle).
  Offen vor dem Bau: woran 'wartet' erkannt wird (Ticket in human/signoff? Session-Fokus?).
  Auf feat/wfhpzt liegt 3ADC5S (Worker aller Worktrees eines Repos) - darauf aufbauen.
  Taste A ist auf origin/master im TUI nicht belegt (git grep '"A"' internal/tui, 14.12.).
definition-of-done: "Board zeigt die Sessions-Liste nicht mehr dauerhaft; A öffnet und esc schließt das Fenster 'Active Agents' (Test)"
tags:
  - tui
blocked-by: []
related: []
commits: []
created-at: 2026-12-14T13:12:31Z
updated-at: 2026-12-15T11:17:12Z
updated-by: Berk
claimed-by: fix-0EJH1J
claimed-at: 2026-12-15T11:17:12Z
---

# Taste A öffnet 'Active Agents': Agenten mit Ticket, Session-ID, Board und Hierarchie

## Definition of Done

- [ ] Board zeigt die Sessions-Liste nicht mehr dauerhaft; A öffnet und esc schließt das Fenster 'Active Agents' (Test)
- [ ] Jede Zeile zeigt Ticket-Handle, Session-ID, Board und Modell (Test)
- [ ] Hierarchie Teamlead > Worker > Subagent per neuem Session-Feld; alte Session-Dateien ohne Feld erscheinen als Wurzel (Test)
- [ ] Ball grün/gelb/grau für aktiv/wartet/fertig plus Zeichen, lesbar ohne Farbe (Test)
- [ ] Hinweiszeile und ?-Hilfe nennen A; Release-Note in core/release/notes/<ID>.md
- [ ] seen by a person: Berk hat das Fenster mit mehreren Agenten angesehen

## Options

- [ ] brainstorm
- [ ] planning

## Plan

<Steps, in order — filled in by the pre-process step, or by you.>

## Progress
- **2026-12-15 11:15 · Berk** — Berk 15.12.2026: 'The hierarchy is independent of the ticket. Only the Agents are in a hierarchy. Then the tickets dont need anything right?' - Ja: das neue Feld (Eltern-Session, Rolle) gehoert an die Session-Datei, nicht an das Ticket. Tickets aendern sich nicht. Berk: der Teamlead treibt das Ticket bis in die Human-Review-Lane.
