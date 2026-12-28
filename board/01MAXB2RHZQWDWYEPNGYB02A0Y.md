---
id: 01MAXB2RHZQWDWYEPNGYB02A0Y
title: "A message key can land on another person's line of the people list"
status: backlog
ready: false
creator: alex
goal: "This computer's message key is only ever written to its own person's line, however late the people list arrived."
context: |-
  Two people with one name share a line, and one of them gets the other's messages.
  Example: this computer is called Zoe. Another Zoe registered on the remote since our last fetch. 'jaira msg', or Chat in 'jaira web', then puts our key on her line, and the message goes out as her.
  Cause: who has the name is checked on the local list. Box.Send (core/inbox/box.go) then fetches, and publishKey (core/inbox/trust.go) with List.AddKey (core/people/people.go) takes whoever has that name on the fetched list. The user id on the line is not looked at.
  Only afterwards does jaira ask whether that person is them ('taken').
  Seen by the bug hunt of 3RYR2E on 2026-12-28 with two clones, once through 'jaira msg' and once through the page. Older than the page: 'jaira msg', 'jaira inbox' and 'jaira board' go the same way.
  The window is the time since the last fetch, about a minute online.
  Also there: 'jaira msg' with no jaira name set publishes the key under a guessed name; the page refuses that since 3RYR2E.
definition-of-done: "publishKey refuses a line that carries another person's user id, checked on the list it is about to write; test with two clones for 'jaira msg' and for the page"
tags:
  - core
blocked-by: []
related: []
follows: 01MAWXY73RWAJD8WH1M33RYR2E
commits: []
created-at: 2026-12-28T03:28:36Z
updated-at: 2026-12-28T03:28:36Z
---

# A message key can land on another person's line of the people list

## Definition of Done

- [ ] publishKey refuses a line that carries another person's user id, checked on the list it is about to write; test with two clones for 'jaira msg' and for the page
- [ ] The refusal says that somebody else has the name and what to run
- [ ] core/release/notes/<ticket>.md

## Options

- [ ] brainstorm
- [ ] planning

## Plan

<Steps, in order — filled in by the pre-process step, or by you.>

## Progress

