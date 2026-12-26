---
id: "0080"
title: Messages are encrypted with age, signed with ed25519, and leave the ref again
status: proposed
date: 26.12.2026
deciders: []
affects: core/inbox, core/people, core/gitref, core/refsync, internal/cli (msg, inbox, people), internal/tui (Comms)
---

# 0080 — Messages are encrypted with age, signed with ed25519, and leave the ref again

## Context

`jaira msg` (WQNRQN) writes plain text to `refs/jaira/inbox/<to>/<from>`. On a public repository
everybody reads it, and nothing ever deletes it. Deleting is not enough: a forge keeps an
overwritten commit reachable by its SHA, and clones and forks keep it too. So the text must
never reach a ref unencrypted.

Does age prove who sent a message? No. Its author writes that age is "in the business of
integrity and confidentiality, not authentication"
(words.filippo.io/dispatches/age-authentication). Whoever has a public key can encrypt to it.
A signature of our own is needed.

## Decision

1. **Keys.** Each machine makes one key pair for age (X25519) and one for signing (ed25519, Go
   standard library). The secret part stays in `~/.jaira`, mode 0600. The public parts travel as
   one word in the person's line of the people list. The word contains no colon and no comma, so
   an older jaira reads it as one more alias and keeps it when it rewrites the list.
2. **Message.** Text, kind, subject (ticket or branch) and language are encrypted with
   `filippo.io/age` to all confirmed machines of the recipient and of the sender. The signature
   covers the ciphertext, the time, the sender and the recipient, so a message cannot be changed
   or moved to another inbox. The signer is named inside the ciphertext as well, so nobody can
   sign somebody else's ciphertext as their own.
3. **Trust.** A machine remembers the first keys it sees for a person. A later key of the same
   person gives a warning. OPEN, question 2: what happens until somebody confirms it.
4. **No key, no message.** Without a key of the recipient, nothing is sent and the command says
   what the recipient has to do. OPEN, question 1: when a machine publishes its key.
5. **Bad messages.** A line with a wrong signature, a changed ciphertext or plain text is shown
   as forged, without its content. Comms opens no chat from it.
6. **Cleaning up.** Every write of an inbox ref is a commit without a parent, so the ref carries
   no history. The recipient's jaira removes a message 7 days after it was acknowledged (`x` in
   Comms, `jaira inbox --ack`); either side removes any message after 28 days. An empty ref is
   deleted.
7. **Local copy.** Every message sent or received is kept under `~/.jaira`, mode 0600, without
   limit. Only a person deletes there. The chat reads this copy, so it outlives the ref.
8. **Limits.** At most 4000 characters a message and 100 messages waiting in one inbox ref. A
   text that looks like a password, a token or a private key is refused, with no way around it.

## Known limits

- Who writes to whom, and when, stays visible.
- Whoever steals a secret key reads every message encrypted to it that was kept anywhere.
- Whoever may push can delete messages, and can put a key in the list before anybody has seen
  that person's first one.
- `jaira handover --message` is a note on the ticket, not a message: it stays readable.

## Alternatives considered

- **SSH keys** (idea in ZQS9X7): passphrases and agents stand in the way.
- **Relying on deletion alone**: see the context.
- **age's hybrid post-quantum keys**: about 2000 characters a key in a list people edit by hand.
