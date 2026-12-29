---
id: "0083"
title: A teamlead may answer a colleague's question, and nothing else a message asks for
status: proposed
date: 29.12.2026
deciders: []
affects: core/inbox/answering.go, internal/cli/answering.go, core/mod/builtin/jaira-cockpit, core/role/builtin/jaira-teamlead
---

# 0083 — A teamlead may answer a colleague's question, and nothing else a message asks for

## Context

A `jaira msg` waits until its person looks. Alex wants the other side's teamlead to answer by
itself. Whoever may push can write a message, so an agent that reads one reads the text of a
stranger; until now no message reached an agent for that reason (B2GKN7).

## Decision

1. **Off by default.** `jaira answering on`, by a person at a terminal, for one project on one
   computer. What is in the inbox then stays the person's.
2. **What is handed over**: signed messages of the kinds question and answer. Requests and news
   wait in the inbox.
3. **One session.** Only one where the jaira-teamlead skill was started, with the cockpit. jaira
   gives a message out under a lock and notes to whom. It comes again only when that session ended,
   started anew or was never reached before it read the message.
4. **The wake line names a key, never the text.** A prompt attaches the file behind an `@path`,
   so a message could pull a private file into the answer. The session reads the text with
   `jaira answering show`: everything the sender chose, name and subject too, on quoted lines, the rules below.
5. **One reply per question**, to the one who asked, of the kind answer. An answer has no reply.
   The reply says that an agent wrote it. It is in English; each teamlead speaks its own user's language.
   Its text comes on stdin and never as an argument: an answer quotes what the asker chose, and a
   shell runs what stands in backticks or `$(...)`.
6. **A person ends every conversation.** After 10 messages of one sender, or 30 of all, that the user
   has not looked at, no more are handed over. Two teamleads that ask each other anew stop there.
7. **Nothing private.** The rules say to answer from the repository and its board alone. jaira refuses
   a reply with a path of a home directory (also as `~/` or `$HOME`) or another project, the value of an environment variable
   (from 12 characters), or what looks like a credential.
8. **No daemon.** The cockpit runs `jaira answering next` every 20 seconds. All sessions of a project
   together make one `git ls-remote` for the user's own inboxes in 15 seconds, and a fetch only when
   one moved. No model runs until there is a message.

## Known limits

- A teamlead without the cockpit is not woken; the messages wait in the inbox.
- What an agent may read it can put into its own words. Point 7 catches copies, not a retelling, a
  percent-encoded path, a space escaped for a shell, the home directory of another user or another spelling that shows a
  folder name. With a home or
  project like `/root` or `/src` it also refuses `cli/root.go` or `web/src/x`; the agent says it without the slash.
- That an agent only answers is an instruction to it. jaira gives the message no other way to act, but
  the session has its user's permissions.
- An agent that acknowledges messages itself takes the brake of point 6 away. Its rules forbid it.
- Two computers of one person with answering on both wake a session each. The first reply counts, unless
  both are sent in the same seconds.
- A teamlead that ended after it read a question and before it replied leaves it unanswered in the inbox.
- Two clones of one repository on one computer look at the remote each for itself.

## Alternatives considered

- **An agent that guards the inbox**: it costs tokens while nothing happens (decision Alex 26.12.2026).
- **`jaira web` as the watcher**: it does not run everywhere, and could not wake a session.
- **The usual fetch**: it runs every 10 minutes, and reads all refs.
