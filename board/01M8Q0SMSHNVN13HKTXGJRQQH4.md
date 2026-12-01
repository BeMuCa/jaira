---
id: 01M8Q0SMSHNVN13HKTXGJRQQH4
title: Ein Umweg ueber blocked umgeht die output-produces-Pruefung
status: backlog
ready: false
creator: Berk
goal: "A move out of the blocked lane is refused while the lane the ticket parked from still owes its output-produces fields, exactly as a direct forward move out of that lane is."
context: |-
  What is wrong: the gate's output-produces check (core/gate/gate.go, the block that calls OutputOwed) only fires when to > from. blocked is drawn last, so every move out of it counts as backward and the check never runs.
  Example (bughunt 2026-11-30 on ENCFVZ): in-progress -> review is refused for empty outcome-what/why/resolves (exit 3); in-progress -> blocked --reason x -> review lands with all three empty (exit 0).
  Pre-existing: blame 610e33a41a and 29a6fbb83, before ENCFVZ.
  ENCFVZ closed the same detour for receipts: move.Move now writes parked-from on entry into a parking lane, and the gate judges the exit against that lane's receipt. The same field gives the lane to run OutputOwed against.
  Mind design invariant 7: moving INTO a parking lane stays exempt from the leaving lane's contract; only the move OUT of it past the parked-from lane is checked.
definition-of-done: |-
  A move out of a parking lane to a lane past parked-from is refused with missing_produces while parked-from still owes output; moving back to parked-from or earlier stays open; gate test + CLI test covering both.
  Moving into blocked with owed output stays allowed (TestParkingIsExemptFromTheLeavingLanesContract still green).
  Release note line in core/release/notes/<ID>.md.
tags:
  - gates
blocked-by: []
related: []
follows: 01M67K7GEZF694985EHTENCFVZ
commits: []
created-at: 2026-11-30T20:02:02Z
updated-at: 2026-11-30T20:02:02Z
---

# Ein Umweg ueber blocked umgeht die output-produces-Pruefung

## Definition of Done

- [ ] A move out of a parking lane to a lane past parked-from is refused with missing_produces while parked-from still owes output; moving back to parked-from or earlier stays open; gate test + CLI test covering both.
Moving into blocked with owed output stays allowed (TestParkingIsExemptFromTheLeavingLanesContract still green).
Release note line in core/release/notes/<ID>.md.

## Options

- [ ] brainstorm
- [ ] planning

## Plan

<Steps, in order — filled in by the pre-process step, or by you.>

## Progress

