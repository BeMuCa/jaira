---
id: 01MAN25WHVJCZ4YSHPZQSDCS87
title: "A phone's name in Cyrillic is refused from about 21 letters on"
status: backlog
ready: false
creator: Sascha
goal: "A phone gets the name its owner types, up to 40 characters in any script"
context: |-
  'jaira web phone add <name>' refuses a name that is short enough.
  Example: 'Телефон Александра Сахарова' has 27 characters and is refused with 'a phone needs a name of at most 40 characters' (exit 3).
  Cause: core/phone/registry.go:239 compares len(name), which counts bytes; a Cyrillic letter takes two.
  Found by the bug hunt of RQ4TKC on 2026-12-24; the line is older (d260a0a76, P2KEE6).
  Fix: count with utf8.RuneCountInString.
definition-of-done: "a name of 40 Cyrillic letters is taken, one of 41 is refused; test"
tags: []
blocked-by: []
related: []
follows: 01MAMHS19TA0PY979EXJRQ4TKC
commits: []
created-at: 2026-12-24T22:19:06Z
updated-at: 2026-12-24T22:19:06Z
---

# A phone's name in Cyrillic is refused from about 21 letters on

## Definition of Done

- [ ] a name of 40 Cyrillic letters is taken, one of 41 is refused; test
- [ ] core/release/notes/<ID>.md

## Options

- [ ] brainstorm
- [ ] planning

## Plan

<Steps, in order — filled in by the pre-process step, or by you.>

## Progress

