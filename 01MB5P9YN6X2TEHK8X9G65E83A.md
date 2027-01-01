---
id: 01MB5P9YN6X2TEHK8X9G65E83A
title: "worker setup: Autostart auf echtem Linux von Hand prüfen"
status: backlog
ready: true
creator: Sascha
assignee: Sascha
goal: "Nach Neuanmeldung läuft 'jaira worker listen' von selbst"
context: "Aus FXNEPE DoD 4: nur mit Tests geprüft. Die Person hat FXNEPE angenommen (2026-12-31) und testet nach dem Release."
definition-of-done: "Auf einer echten Linux-Box nach dem Update: jaira worker setup, Dienst neu starten, neu anmelden: listen läuft"
tags: []
blocked-by: []
related: []
follows: 01MB3S6NBWHDVH97S053FXNEPE
commits: []
created-at: 2026-12-31T09:18:42Z
updated-at: 2027-01-01T21:38:11Z
updated-by: Alex
question: "Läuft jaira-listen nach Ab- und Anmelden von selbst? (systemctl --user list-units 'jaira*')"
---

# worker setup: Autostart auf echtem Linux von Hand prüfen

## Definition of Done

- [ ] Auf einer echten Linux-Box nach dem Update: jaira worker setup, Dienst neu starten, neu anmelden: listen läuft

## Options

- [ ] brainstorm
- [ ] planning

## Plan

<Steps, in order — filled in by the pre-process step, or by you.>

## Progress
- **2027-01-01 21:38 · Alex** — 2027-01-01: setup --autostart done, service jaira-listen-03dffbf9 running; the check after logging in again is still open, result from the person tomorrow.
