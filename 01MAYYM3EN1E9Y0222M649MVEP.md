---
id: 01MAYYM3EN1E9Y0222M649MVEP
title: Ein Claim mit Datum in der Zukunft laeuft nie ab
status: backlog
ready: false
creator: Sascha
goal: Ein Zeitstempel in der Zukunft sperrt nichts laenger als die normale Frist.
context: |-
  Ein Rechner mit vorgehender Uhr schreibt einen Claim mit Datum 2030: 'jaira claim' einer anderen Session wird bis 2030 mit Exit 3 abgelehnt ('moments ago'), ausser mit --steal.
  Ursache: das Alter aus time.Since wird nur nach oben verglichen, ein negatives Alter gilt als frisch.
  Stellen: internal/cli/claim.go:26 und :51, core/session/session.go Stale (Session bleibt lebendig), core/bgrun/bgrun.go:119 (Hintergrundjob wird bis dahin nicht faellig).
  Gefunden vom Bughunt zu NP4YQC am 2026-12-28; das Claim-Beispiel wurde nachgestellt, session.go und bgrun.go nur gelesen.
  Vorlage: core/selfupdate/cache.go Stale nimmt den Betrag des Alters (.Abs()).
definition-of-done: "Je Stelle (claim, session, bgrun) ein Test mit Datum in der Zukunft, der vorher rot ist"
tags:
  - core
blocked-by: []
related: []
follows: 01MAYSJ6Z7QWBFFHHW58NP4YQC
commits: []
created-at: 2026-12-28T18:29:22Z
updated-at: 2026-12-28T18:29:56Z
updated-by: Sascha
---

# Ein Claim mit Datum in der Zukunft laeuft nie ab

## Definition of Done

- [ ] Je Stelle (claim, session, bgrun) ein Test mit Datum in der Zukunft, der vorher rot ist

## Options

- [ ] brainstorm
- [ ] planning

## Plan

<Steps, in order — filled in by the pre-process step, or by you.>

## Progress
- **2026-12-28 18:29 · Sascha** — core/bgrun gehoert schon zu EFVG49 (Stempel aus der Zukunft): hier nur claim.go und session.go, bgrun dort.
