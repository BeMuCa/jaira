---
id: "0078"
title: Rules first, then one Haiku request, decide whether a worker's message wakes the teamlead
status: accepted
date: 22.12.2026
deciders: [Sascha]
affects: core/mod/builtin/jaira-cockpit (filter), core/role/builtin/jaira-worker
---

# 0078 — Rules first, then one Haiku request, decide whether a worker's message wakes the teamlead

## Context

Every message from a worker starts a turn of the teamlead, the session with the largest and
most expensive context. Most of them are interim reports. Shortening them did not help: it
still woke the teamlead, and once it cut a question off, so a worker waited about 40 minutes.

## Decision

The cockpit decides, in this order, and in doubt it wakes:

1. **The ticket.** An open question, or a ticket in a person's lane, always wakes.
2. **The text.** `needs you:`, a question or an error wakes. A worker must write `needs you:`
   whenever a person has to act; `waiting:` is only for what goes on by itself.
3. **Fixed rules** hold back a clear interim report.
4. **Haiku** reads only what is still unclear: one request without session, tools or history,
   under 3000 tokens, always the newest version. Unsure, failed or too slow wakes.

What is held back stays readable in the cockpit. A timer without a model reports a worker that
stands still and a question that never arrived. A press in the cockpit wakes the teamlead only
where it leaves something to do.

## Why

Measured on 1634 old messages of six projects, labelled by Opus:

- The rules of W4KK5T alone (note on that ticket): 0 of 320 questions held back, but only 120
  of 886 interim reports. Safe, and too little saved.
- Earlier, looser rules, with Haiku checking what they held back
  (MB7WNH, `docs/WORKER-MESSAGE-EVAL.md`): 691 to 696 of 886 interim reports held back, but
  4 to 6 of 320 questions missed. A `needs you:` line would have caught 5 of those 6. That is
  why it is a duty.

## Alternatives considered, all rejected

- **A foreman**, a session on a small model between worker and teamlead: 11 of 1634 messages
  suited it, all disputed. It would need a tab, a journal and a warm cache of its own.
- **laya**, a local classifier: beside the earlier rules it missed 10 messages where work
  waits, Haiku 14 to 18, but it woke for nothing 325 times instead of 190 to 195, and needs
  7.5 GB of disk.
- **A Claude Code session per message**: it brings tools, project instructions and a history
  that sorting one message does not need, and starting it costs more time than the answer.
- **Longer word lists**: each bug hunt invented one more sentence that got past them.

## Consequences

- Bad news in unusual words can be held back. That is a known limit, not a defect.
- Open on 22.12.2026: steps 1 to 3, the display of held messages, the timer and the rule for
  presses (all W4KK5T) are written but not accepted. Step 4 (DWWQMQ) is not built, and this
  exact order is not measured yet. It is switched on only after that measurement, when a
  person has agreed to the numbers.
- A new proposal for a foreman or laya needs new measurements, not a new discussion.

Tickets: W4KK5T, DWWQMQ, HN9YXE, MB7WNH, XT42NY (rejected).
