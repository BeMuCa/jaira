---
id: 01MAZ89ZH7FMTFNV1AVFVQQMT1
title: "Checkliste: Reste aus 5AVTFV bei Ueberschriften ohne Leerzeichen und zitierten Ueberschriften"
status: in-progress
ready: true
creator: Sascha
assignee: Sascha
goal: "Es gibt eine klare Regel, welche #-Zeile unter Options und After done einen Abschnitt beginnt, und die Liste wird ueberall gleich gelesen."
context: |-
  Reste aus Review und Fehlersuche von 5AVTFV (2026-12-28); keiner blockiert, es sind seltene, von Hand geschriebene Texte.
  Stelle: core/ticket/sections.go:117 und :124. Es braucht zuerst eine Regel, sonst zieht jede Korrektur die naechste nach sich (5AVTFV brauchte sechs Runden).
definition-of-done: "Regel entschieden und als Kommentar bei sections.go: wann oeffnet '##Plan:' oder '#Plan' unter Options einen Plan, wann ist es Text wie '#12 see the plan'"
tags:
  - core
blocked-by: []
related: []
follows: 01MAYSJ2YDZT2GK7RWE45AVTFV
commits: []
created-at: 2026-12-28T21:18:36Z
updated-at: 2026-12-30T05:41:16Z
updated-by: Sascha
claimed-by: NVV6MG-3815
claimed-at: 2026-12-30T05:39:44Z
---

# Checkliste: Reste aus 5AVTFV bei Ueberschriften ohne Leerzeichen und zitierten Ueberschriften

## Definition of Done

- [ ] Regel entschieden und als Kommentar bei sections.go: wann oeffnet '##Plan:' oder '#Plan' unter Options einen Plan, wann ist es Text wie '#12 see the plan'
- [ ] Eine zitierte Zeile mit 'plan' unter Options nimmt keine angehakten Optionen mit; Test
- [ ] Ein '##Definition of Done' in einem Codeblock unter After done: move und logbook urteilen gleich; Test
- [ ] internal/cli/tickets.go:946 und resume.go:254 zaehlen nur echte Notizen, nicht jede Zeile mit '- '; Test
- [ ] core/release/notes/<ID>.md

## Options

- [ ] brainstorm
- [ ] planning

## Plan

<Steps, in order — filled in by the pre-process step, or by you.>

## Progress
- **2026-12-30 05:39 · Sascha** — Teamlead 2026-12-30 (Alex away, limit short): subagents on sonnet/haiku; blockers only, edges as notes; touched tests through 'heavy'; push to origin, no PR.
- **2026-12-30 05:41 · Sascha** — parent session: uds:/run/user/1001/cc-socks/2189739.sock
- **2026-12-30 05:41 · Sascha** — decision (worker 2026-12-30): a section name counts bare, with or without a colon ('#Plan', '##Plan:'); a plan name among other words ('#12 see the plan', '## Plan the rollout') is text where it was quoted or glued; Definition of Done and After done names keep counting as before. Quoted '## ...' exception now holds below After done as well as below Options, so move and logbook see the same boxes. Real notes = ticket.Notes' dated entries.
