---
id: 01MASY0S6YW4FB0T0XN7B51DWZ
title: "jaira edit <id> oeffnet ein Ticket im Editor und schreibt es auf den Ref zurueck"
status: backlog
ready: false
creator: Sascha
goal: "Ein Mensch kann ein Ticket weiter als Text bearbeiten, obwohl die Datei im Repo nur noch ein Abzug ist."
context: |-
  Sobald Schreibbefehle keine Datei mehr anlegen (J1ZPNG), gibt es fuer ein offenes Ticket nichts mehr, was man im Editor oeffnen koennte.
  Zu bauen: 'jaira edit <id>' legt den Stand des Refs in eine temporaere Datei, oeffnet $VISUAL oder $EDITOR und schreibt das Ergebnis auf den Ref.
  Rahmen (Entscheidung Alex 2026-12-26, Weg B, Ticket AMJB8G): geschrieben wird ein Ticket nur auf seinem Ref, einer git-Referenz unter refs/jaira/. Die Datei unter .jaira/tickets/ ist nur noch ein Abzug davon.
  Zwei Refs je Ticket: refs/jaira/tickets/<ID> ist der vom Remote bestaetigte Stand, refs/jaira-local/tickets/<ID> der sofortige (kommt mit MHERA9).
  Aendert jemand das Ticket, waehrend der Editor offen ist, gilt der Stand vom Oeffnen als Ausgangspunkt: zusammenfuehren, nicht ueberschreiben.
  Der Text eines Menschen darf nie weg sein: bei ungueltigem Frontmatter oder einem Konflikt bleibt die temporaere Datei, und jaira nennt ihren Pfad.
  Offen: ob das als Ersatz fuer das Bearbeiten der Datei reicht, hat Berk noch nicht beantwortet (F3 auf AMJB8G).
definition-of-done: "'jaira edit <id>' oeffnet das Ticket im Editor; nach dem Speichern steht die Aenderung auf dem Ref; ohne Aenderung wird nichts geschrieben; Test"
tags:
  - concurrency
  - cli
blocked-by:
  - 01MASY0ABFWQ2FWCFGXXJ1ZPNG
related: []
follows: 01M5GFB0CEC5NVDXHQWSAMJB8G
commits: []
created-at: 2026-12-26T19:42:37Z
updated-at: 2026-12-26T19:42:37Z
---

# jaira edit <id> oeffnet ein Ticket im Editor und schreibt es auf den Ref zurueck

## Definition of Done

- [ ] 'jaira edit <id>' oeffnet das Ticket im Editor; nach dem Speichern steht die Aenderung auf dem Ref; ohne Aenderung wird nichts geschrieben; Test
- [ ] Eine Aenderung von anderer Seite bei offenem Editor geht nicht verloren; Test
- [ ] Bei ungueltigem Frontmatter, Konflikt oder Abbruch des Editors bleibt der Ref unveraendert, und bei geaendertem Text nennt jaira die erhaltene Datei; Test
- [ ] Ohne VISUAL und EDITOR kommt eine klare Meldung; Test
- [ ] go test fuer die beruehrten Pakete gruen, mit -race; Release-Notiz unter core/release/notes/<ID>.md

## Options

- [ ] brainstorm
- [ ] planning

## Plan

<Steps, in order — filled in by the pre-process step, or by you.>

## Progress

