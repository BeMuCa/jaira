---
id: 01MB55D77QD2FBAYWJ7PJM3GTA
title: Lieferungs-Testlauf an drei echten Lieferungen messen
status: in-progress
ready: true
creator: Sascha
assignee: Sascha
goal: "Zahlen belegen, ob ein voller Testlauf je Lieferung Laeufe und Wartezeit spart."
context: |-
  3777YG hat 'jaira ship test' gebaut; gemessen ist nichts.
  Es gab noch keine echte Lieferung damit, darum wurde DoD 5 dort hierher verschoben (Teamlead 2026-12-31).
  Zu tun: .jaira/ship-tests auf der Basis einschalten, drei echte Lieferungen fahren, volle Laeufe und Wartezeit vorher (ohne) und nachher (mit) in eine Notiz schreiben.
definition-of-done: "Gemessen an drei echten Lieferungen: volle Laeufe und Wartezeit vorher und nachher, Zahlen in der Notiz"
tags:
  - core
blocked-by: []
related: []
follows: 01MAYY68ZR4F3NQ86CWV3777YG
commits: []
created-at: 2026-12-31T04:23:23Z
updated-at: 2027-01-01T21:43:49Z
updated-by: Alex
---

# Lieferungs-Testlauf an drei echten Lieferungen messen

## Definition of Done

- [ ] Gemessen an drei echten Lieferungen: volle Laeufe und Wartezeit vorher und nachher, Zahlen in der Notiz

## Options

- [ ] brainstorm
- [ ] planning

## Plan

<Steps, in order — filled in by the pre-process step, or by you.>

## Progress
- **2027-01-01 21:43 · Alex** — 2027-01-01 teamlead: collecting started, from real work only, no extra runs. Baseline seen in another project of the same person: 2-3 full runs per shipment, longest part of one run 2.5-3 min warm, about 8 min cold; the shared run ('ship test') is not on there yet. Raw numbers stay on this computer (public board).
- **2027-01-01 21:43 · Alex** — Baseline in this repo, hand-built batches (PR 421-431, 30-31.12): one full CI run per batch takes 30-40 min (batch 2,6,7,8: one run each, merged 36-41 min after opening); batches 3-5 needed 2-3 runs (batch 3: 3 red runs, 2h26m open; batch 4: 4h43m open, 1 run). CI runs include pull request CI only, not worker runs.
