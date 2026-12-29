---
id: "0081"
title: Workers on another computer are steered by five signed commands over git refs
status: accepted
date: 27.12.2026
deciders: [Alex]
affects: core/remote, core/inbox/control.go, core/gitref, internal/cli/workers_remote.go
---

# 0081 — Workers on another computer are steered by five signed commands over git refs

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
3. **Five commands**: start, stop, status, answer, continue. Fields are checked strictly; an unknown command or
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

11. **The ticket names the computer that works it** (`worker-on`: key fingerprint and time), where the
   person has more than one. It is written on the ticket's ref only while that is as it was read, so of
   two computers that want the ticket at one moment one loses, and starts nothing. This is what keeps
   a ticket at one worker; a list of running workers is always older than the question.
   It stays after the worker ended: taking it off would change the ticket under a start that is on its
   way, and a list of workers covers one clone, not the computer. `--here` takes such a ticket over.
   It names a computer, not a clone. Before a start or a continue jaira therefore looks at the workers of
   the person's other clones on this computer too (`~/.jaira/workers/repos`) and refuses, naming the clone.
   Two clones that start at the same time are kept apart by a lock beside that file, and a stop that
   comes from another computer ends the worker in whichever clone it runs.
   A clone of the same board is one whose remote has the same host and path; a fork or a mirror is
   another board and is left alone. Where a remote is missing it cannot be told: a worker there is
   never stopped, and the sender is told so. The same holds for a worker started with `--no-worktree`
   in the main checkout: a continue or a stop from another computer leaves it alone.
   A new worker starts in the worktree of the last one, on whatever is checked out there, and the last
   one is ended only after `spawn.sh --check` found nothing that refuses the new one. Every refusal is
   in one function (`mayContinue`), asked before the claim and before any stop, here or elsewhere. It
   does not guess: a last worker whose worktree is gone, or that ran in the main checkout, is refused
   with the `jaira worker start` line. One from before the ticket ran on another computer
   (`jaira/elsewhere/<ID>` in the git directory) does not count; the pushed branch does.
12. **Continue** carries the ticket and its stand - a hash of lane, round and `worker-on` - and no text.
   A note written after the give-back does not change the stand, a move or a take-over does. The target
   says `taken` before it starts anything, so the sender knows within two minutes whether somebody is
   there.
   "Goes on" is said only after `continued`. The same continue sent twice is one: the target keeps
   which stand its own claim replaced. A third computer that lists a worker of the ticket, or one that
   runs at the sender's, keeps `--on` from being sent.
13. **Taking over** (`continue --here`) writes the ticket's `worker-on` first and then sends a stop. A
   stop counts however late it comes when the ticket names another computer by then.
   A stop names the claim it is for (a hash of `worker-on`), so a computer that has the ticket back by
   then keeps its later worker. An answer is refused by a computer the ticket does not name any more,
   and one that starts a worker claims the ticket first, as every other start does.

## Known limits

- A computer whose worker runs while its listener does not cannot be told to stop. After a take-over
  that worker goes on until the listener runs again, or it reads the ticket.
- What the silent computer did not push is not there after a take-over; jaira says so.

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
