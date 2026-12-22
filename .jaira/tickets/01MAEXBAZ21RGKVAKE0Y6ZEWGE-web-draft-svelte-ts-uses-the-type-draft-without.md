---
id: 01MAEXBAZ21RGKVAKE0Y6ZEWGE
title: "Web: draft.svelte.ts uses the type Draft without importing it"
status: critique
ready: true
creator: Kinan
assignee: Kinan
goal: A type check of the web code reports no unknown name in draft.svelte.ts.
context: |-
  core/web/ui/src/features/create-ticket/model/draft.svelte.ts uses the type Draft but never imports it.
  tsc says TS2304. Nothing breaks when the page runs: types are stripped before that, and no check of this repository runs tsc.
  Found while working T6WC9A. Older than that branch: the same line is at 3f4b63a9.
  Likely fix: import type { Draft } from the file that defines it.
definition-of-done: tsc reports no TS2304 for core/web/ui/src/features/create-ticket/model/draft.svelte.ts; npm test green
tags:
  - web
blocked-by: []
related: []
follows: 01MAEAH58VPDAJEHSXT6T6WC9A
commits: []
created-at: 2026-12-22T12:59:15Z
updated-at: 2026-12-22T15:28:31Z
updated-by: Kinan
claimed-by: DZQ75T-199544
claimed-at: 2026-12-22T14:42:15Z
outcome-what: draft.svelte.ts imports the type Draft from ./draft.
outcome-why: tsc reported TS2304 for the unknown name.
outcome-resolves: "tsc names draft.svelte.ts no more, npm test 478/478, dist unchanged. No release note: nothing a user can see. The vite.config.ts TS2307 (node:url, no @types/node) stays, as planned."
---

# Web: draft.svelte.ts uses the type Draft without importing it

## Definition of Done

- [x] tsc reports no TS2304 for core/web/ui/src/features/create-ticket/model/draft.svelte.ts; npm test green
  proof: npx tsc --noEmit -p . names draft.svelte.ts no more (before: TS2304 at 15,17 and 18,19); npm test 478/478; draft.svelte.ts import from './draft'

## Options

- [ ] brainstorm
- [x] planning

## Plan

<Steps, in order — filled in by the pre-process step, or by you.>

- [x] core/web/ui/src/features/create-ticket/model/draft.svelte.ts, the import from './draft': add type Draft to the list (it is exported there, line 17). Nothing else.
- [x] Check in core/web/ui: 'npx tsc --noEmit -p .' names draft.svelte.ts no more (before: TS2304 at 15,17 and 18,19); npm test green; npm run build leaves dist unchanged (types are stripped). No release note: a user cannot see this. No new check in CI: not asked.

## Progress
- **2026-12-22 14:49 · Kinan** — Planned. Ran 'npx tsc --noEmit -p .' in core/web/ui on bd43c45c: three errors. Two are this ticket. The third is vite.config.ts(1,36) TS2307, node:url, because @types/node is not installed; it is not a TS2304 and stays, a new dependency for it was not asked.
tsc does not look into .svelte files and the tsconfig leaves *.test.ts out, so unknown names there would not show. That is why no test is added.
