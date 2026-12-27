---
id: "0079"
title: jaira writes the facts into a private journal, the teamlead keeps a short summary beside it
status: accepted
date: 26.12.2026
deciders: [Alex]
affects: core/journal, internal/cli/journal.go, core/role/builtin/jaira-teamlead
---

# 0079 — jaira writes the facts into a private journal, the teamlead keeps a short summary beside it

## Context

After hours away the person asks "what did you do, where are you?". Nothing held the answer.

## What we moved away from, and why

- **The teamlead gathers everything anew** from board, git and pull requests after each pause:
  slow, expensive, and a different answer every time.
- **The state lives only in the chat**: gone when the session is compacted or ends.
- **The cockpit's Overview shows raw lists**, and only while a cockpit session runs to fill them.

## Decision

1. **A journal per repository**, one line per event, only ever added to. jaira writes the facts
   without a model: lane changes, merged pull requests, releases. The teamlead adds `done`,
   `decided`, `stuck`, `now` and `next`.
2. **A summary beside it** that the teamlead rewrites, from the old summary and the lines since,
   and only when there are any. jaira sets its form and refuses more than 120 words or 5 results:
   a word on the state and one sentence, done, needed from you, next with "if yes / if no".
3. **On this machine only**, under `~/.jaira`, shared by all worktrees. Without a home directory
   the command refuses rather than write into the repository.
4. **Lane changes are read off the ticket refs.** A ref is a chain of the states a ticket was sent
   in, each with its time and author, so other machines' changes arrive the same way as our own
   and nothing is written twice. Only a board without a remote records the write itself.

## Alternatives considered, all rejected

- **Automatic lines only**: complete, but hard to read.
- **Everything written by the model**: costs tokens, and it can forget facts.
- **In git or on `refs/jaira`**: a board can be public, the journal is private.
- **Merges read from git history**: a squashed or rebased pull request leaves no sure trace; gh and
  glab, which `jaira pr` uses already, know it.

## Where the form comes from

Read in the source on 26.12.2026:

- [BLUF](https://en.wikipedia.org/wiki/BLUF_(communication)), U.S. military writing: the most
  important information and the required action come first.
- I-PASS, handing over patients between shifts. The
  [AHRQ summary](https://psnet.ahrq.gov/issue/changes-medical-errors-after-implementation-handoff-program)
  of Starmer et al., NEJM 2014, reports 23% fewer preventable adverse events with it. The parts
  taken over (a word on the state, "if X, then Y") come from a search result for
  [NBK613742](https://www.ncbi.nlm.nih.gov/books/NBK613742/), which could not be opened to check.
- [Google SRE, Managing Incidents](https://sre.google/sre-book/incident-response/): a living
  document, the most important information at the top, kept up to date.
- [Keep a Changelog](https://keepachangelog.com/en/2.0.0/): for humans, not machines; a generated
  one is raw material at best.
- [Anthropic, long-running agents](https://anthropic.com/engineering/effective-harnesses-for-long-running-agents):
  a progress file that a new session reads at its start.

## Consequences

- Known limits: changes a ticket made while offline arrive as one, from the first lane to the last;
  a ref removed before this machine fetched its last states leaves only the line that the ticket went
  off the board; two clones of one repository have a journal each.
- Merges and releases need gh or glab, signed in. Where they cannot be read, the journal says so.
- That a summary has no technical words is a rule of the role; no command can check it.

Ticket: V8EH26.
