---
id: 01MAYSJNDJHMS5HAG2HNEKYD10
title: "jaira web: ein Bild in einer Notiz ruft keinen fremden Server auf"
status: backlog
ready: true
creator: alex
assignee: alex
goal: "Wer eine Notiz oeffnet, meldet sich dadurch bei niemandem."
context: |-
  core/web/ui/src/shared/lib/markdown.ts laesst Bilder mit fremder Adresse durch: DOMPurify entfernt Skripte, aber kein <img src=https://...>. Beim Oeffnen einer Notiz fragt der Browser dann diesen Server.
  Gefunden beim Vergleich mit PR 392 (kinan9011, 2026-12-28), auf master im Code nachgelesen, nicht nachgestellt; der PR filtert es dort in derselben Datei.
definition-of-done: Ein Bild mit fremder Adresse erscheint als Link und wird nicht geladen; Test
tags:
  - web
blocked-by: []
related: []
commits: []
created-at: 2026-12-28T17:01:12Z
updated-at: 2026-12-28T17:34:57Z
updated-by: Sascha
---

# jaira web: ein Bild in einer Notiz ruft keinen fremden Server auf

## Definition of Done

- [ ] Ein Bild mit fremder Adresse erscheint als Link und wird nicht geladen; Test
- [ ] Gilt fuer alles, was die Seite an fremdem Text zeigt; dist neu gebaut; core/release/notes/<ID>.md

## Options

- [ ] brainstorm
- [ ] planning

## Plan

<Steps, in order — filled in by the pre-process step, or by you.>

## Progress
- **2026-12-28 17:32 · Sascha** — Alex 2026-12-28: was sich aus PR 392 direkt uebernehmen laesst, jetzt uebernehmen. Weg: 'git cherry-pick -n -x <sha>' in dieser Reihenfolge (Ref refs/scratch/pr392 liegt lokal), .jaira/, core/web/ui/dist und die Notizen des PRs weglassen, Konflikte auf master aufloesen, dann mit dem urspruenglichen Autor committen (git commit --author), im Betreff die ID dieses Tickets, im Text 'cherry picked from <sha>, PR 392'. Erst lesen, dann uebernehmen: was nicht zu master passt, bleibt weg, mit Grund in einer Notiz. Commits: 23beed8b7 und davor 9f14cf66c 2c8641fde nur fuer markdown.ts; der Rest dieser Commits ist das neue Aussehen und bleibt weg.
- **2026-12-28 17:34 · Sascha** — Teamlead 2026-12-28: doch KEIN Cherry-pick. Die genannten Commits gehoeren zur neuen Oberflaeche des PRs, deren Herkunft mit dem Autor noch geklaert wird. Den Bildfilter hier selbst bauen, den Code des PRs dafuer nicht ansehen.
