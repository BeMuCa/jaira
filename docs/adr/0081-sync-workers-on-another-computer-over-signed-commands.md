---
id: "0081"
title: Workers on another computer are steered by four signed commands over git refs
status: accepted
date: 27.12.2026
deciders: [Alex]
affects: core/remote, core/inbox/control.go, core/gitref, internal/cli/workers_remote.go
---

# 0081 — Workers on another computer are steered by four signed commands over git refs

## Context

A person on the laptop wants a ticket worked on the server. So far that needed ssh through Herdr
(`spawn.sh --on`). The two computers share the board's remote, and since ADR 0080 each has a key.
A command that arrives over the remote starts an agent with the rights of the person who owns the
server, so who may send one, and what it may say, is the whole question.

## What we moved away from, and why

- **Commands as `jaira msg` messages.** Messages are for people and may come from teammates. A
  reader that acts on some of them turns every hole in the chat into a way to start agents.
- **A free command line.** Anything that runs text is a remote shell for whoever gets a key.
- **A server or a push service.** jaira has none by construction. The listener asks the remote.

## Decision

1. **Refs of their own.** `refs/jaira/control/<recipient>/<sender>`, named by key fingerprint, one
   writer each. Lines are encrypted to the recipient and signed, under a signature domain of their
   own: a chat message is never a command, and a command to one computer is none to another.
2. **Two hand-made decisions on the target.** The sender's key must be confirmed as the same
   person's (`jaira people trust --own`), and allowed for this clone (`jaira worker allow`, at a terminal
   only). Both are read again for each command, also for one that waited.
3. **Four commands**: start, stop, status, answer. Fields are checked strictly; an unknown command or
   field is refused. No field reaches a shell. An answer goes onto the ticket as a note, and into the
   worker's tab goes a fixed line that names the ticket, because a tab whose claude has just ended
   is a shell.
4. **A start names what the person saw**: the ticket's blob on its ref and the tip of its branch.
   If either differs on the target, nothing starts and the sender is told. An answer names the
   question it is for.
5. **Once.** A command counts for one hour, with ten minutes of clock difference allowed, asked
   right before it is carried out. A start that waits for room may be older: rule 4 guards it, and a stop
   takes it out however late it comes. Of a start and a stop from two computers read at once, the stop
   wins: their clocks do not say which was first. Its id is
   written down before it is carried out, for all clones of the computer, and no clock decides when it
   is forgotten. A listener that ends in between says that it does not know, and does not start again.
6. **One listener per repository on a computer.** Clones share the refs, and a command does not say
   which clone it is for. Stop, status and answer reach the workers of the clone that listens.
   When it moves to another clone, what waited is not carried out and the senders are told.
7. **Room.** The listener needs `max-workers`. At the limit, or with less than 1 GB free, a start
   waits in a queue and the sender is told its place. It also waits while the remote does not answer.
8. **News** goes back over the reverse ref by itself: started, lane, question, dialog, done, gone. It
   lands in the inbox; `jaira worker watch` ends on it, which is what wakes an agent.
9. **When in doubt, no start.** A command that was wrongly not carried out is reported and can be sent
   again. One wrongly carried out cannot be taken back.
10. **A tab whose claude is not up yet counts as running** for three minutes, so a second start does not
   put two agents into one worktree.

## Known limits

- Whoever may push to the remote can delete or hold back commands and news. They cannot write them.
- They can also change the code, and the CLAUDE.md, that the worker reads. The tip pins the
  ticket's branch, not the default branch a new one is made from.
- A ticket changed after the start is read by the worker as it is then.
- Whoever holds an allowed computer, or steals its key, can start workers on the target until
  `jaira worker allow --rm` there. They work any ticket on the board, in the person's permission mode.
- Which computer writes to which, and when, is visible to everybody with the repository.
- Trusting a folder and a permission dialog stay with a person at the target.
- Two clones that name one remote by different host names (an ssh alias) count as two repositories:
  both can listen, and the one that looks first takes a command. It is carried out once.
- The listener runs only while somebody leaves it running. Without it a command expires unheard, and
  only `jaira worker ls --on` says that nobody answered.
- A claude that needs more than three minutes to come up can get a second one beside it.
