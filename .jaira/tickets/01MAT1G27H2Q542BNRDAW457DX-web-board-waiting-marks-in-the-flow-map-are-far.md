---
id: 01MAT1G27H2Q542BNRDAW457DX
title: "Web board: waiting marks in the flow map are far too big"
status: in-progress
ready: true
creator: Kinan
assignee: Kinan
goal: "A 'waits for a person' mark in the flow map is 7px like every other mark"
context: "In the web board's flow map, Human Review shows orange diamonds about 34px wide over the lane name. Cause: .pip.wait in Flow.svelte also matches the global .wait rule (padding 12px) for the /waiting page in app/styles.css, added by merge 4d16d2316."
definition-of-done: "offsetWidth of .pip.wait is 7, checked by an e2e test"
tags: []
blocked-by: []
related: []
commits: []
created-at: 2026-12-26T20:43:23Z
updated-at: 2026-12-26T21:07:41.001Z
updated-by: Kinan
claimed-by: DZQ75T-4122179
claimed-at: 2026-12-26T20:43:31Z
outcome-what: Renamed the global .wait class of the /waiting page to .wait-page
outcome-why: "The flow map's .pip.wait also matched .wait and got its 12px padding"
outcome-resolves: The mark is 7px again; e2e test asserts it
---

# Web board: waiting marks in the flow map are far too big

## Definition of Done

- [x] offsetWidth of .pip.wait is 7, checked by an e2e test
  proof: core/web/ui/e2e/move.e2e.ts test 'an open question asks in a work lane too'
- [x] /waiting page looks as before
  proof: screenshots of /waiting at 390px before and after identical; core/web/ui/src/app/styles.css .wait-page

## Options

- [ ] brainstorm
- [ ] planning

## Plan

<Steps, in order — filled in by the pre-process step, or by you.>

## Progress

