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
   standard library). The secret part stays in `~/.jaira/private`, mode 0600. The public parts travel as
   one word in the person's line of the people list. The word contains no colon and no comma, so
   an older jaira reads it as one more alias and keeps it when it rewrites the list.
2. **Message.** Text, kind, subject (ticket or branch) and language are encrypted with
   `filippo.io/age` to all confirmed machines of the recipient and of the sender. The signature
   covers the ciphertext, the time, the sender and the recipient, so a message cannot be changed
   or moved to another inbox. The signer is named inside the ciphertext as well, so nobody can
   sign somebody else's ciphertext as their own.
3. **Trust.** A machine remembers the first keys it sees for a person, and they count. It says
   so once in the inbox, with the fingerprint, and whether the name was on the list before without
   a key or is a new one; what a clone finds on the list at first is one entry. On the user's own
   line only this computer's key counts by itself, and what it has signed: any other is named in
   the inbox and waits, the first one too, or whoever writes one there early would read what the
   user writes. So two computers of one person are confirmed once on each, with `--own`: without
   it no key is taken as one of the user's computers' or signed. Which line is the user's own is
   decided by the names the computer holds itself (the chosen name, git's, the alias file): the
   line has to be called one of them. Its other names and the user id on it (`id=`) make no line
   the user's. Where the list has the user under a name the computer does not hold, the inbox and
   each send say so, with the command that tells it; messages arrive all the same. `jaira people distrust <fingerprint>`
   takes a key out of the user's computers' again, whatever signed it. A later key of the same
   person gives a warning, and nothing is encrypted to it until somebody confirms it with
   `jaira people trust <name> <fingerprint>`. One exception: a key that an already known key of
   the same person has signed counts at once. Confirming your own second computer on the first
   one makes that signature. Each clone keeps, per name, the keys
   that count for it. A key counts for a line of the people list only when every name on the
   line that has keys has this one, so no edit of names hands anybody's messages on.
   The inbox names every name a key begins to count for, the aliases too, also when a line gets one
   later. Once a person confirms a key, the names on that line keep only the keys that are on it.
   A name with characters that may not show makes its line wait for a person's word, wherever on
   the line it stands. An alias that has a line of its own says nothing. `core/inbox/trustmodel_test.go` checks these
   rules on every short story of edits, fetches and confirmations.
4. **No key, no message.** Without a key of the recipient, nothing is sent and the command says
   what the recipient has to do. Since ZX93X2 a key on a person's line is their mailbox, and only
   they create it: `jaira init` asks, the Chat tab offers it, `jaira mailbox on` does it. A machine
   publishes its key by itself only for a person who has a mailbox already, from another machine, or
   whose yes could not be carried out then: before the board's refs are shared, or offline; a mailbox
   switched off since stays off. Someone
   who may push and puts a key on a line can bring that person's machine to add its public key too;
   it is told, as for any new key. `jaira mailbox off` leaves the keys and writes the token
   `mailbox=off` on the line: without the keys, messages the person sent and nobody fetched yet would
   be shown as forged. jaira 0.8 does not know the token and still sends; the message can be read.
5. **Bad messages.** A line with a wrong signature or a changed ciphertext is shown
   as forged, without its content. Comms opens no chat from it.
6. **Cleaning up.** Every write of an inbox ref is a commit without a parent, so the ref carries
   no history. The recipient's jaira removes a message 7 days after it was acknowledged (`x` in
   Comms, `jaira inbox --ack`); either side removes any message after 28 days. An empty ref is
   deleted. A line that is not sealed goes by the same rule; its row stands for it when it is
   acknowledged.
7. **Local copy.** Every message sent or received is kept in `~/.jaira/private`, mode 0600, without
   limit. Only a person deletes there. The chat reads this copy, so it outlives the ref.
   `~/.jaira` can be a shared board's own `.jaira/`: when the repository is the home directory, or
   when `JAIRA_HOME` names it. So `private`, and the directory of the inbox entries, each carry a
   `.gitignore` with `*`.
8. **Limits.** At most 4000 characters a message and 100 messages waiting in one inbox ref. A
   text that looks like a password, a token or a private key is refused, with no way around it.

## Known limits

- Who writes to whom, and when, stays visible.
- Whoever steals a secret key reads every message encrypted to it that was kept anywhere.
- An old message can be pushed again into another repository in which the same two people write
  to each other. It is still a message its sender wrote.
- jaira 0.7.2 and 0.7.3 have `jaira msg` in plain text. A line they wrote is shown as unproven: the entry
  has no text and names the ticket, and the text goes into the local copy with a mark. The line
  stays on the ref like any other, so it is readable there that long. The copy takes at most 4 MB
  of unproven text, since anybody who may push can write it; a line that is too long (128 KB) or
  does not fit is not kept, and the entry says how to read it on the ref. They show a sealed
  line as a fixed note to update, from two unsigned fields that the new code never reads.
- The local copy keeps a message once per repository, and `--rm` deletes it in all of them for
  good. A repository is known by its remote's URL. So two clones that spell it differently each
  keep the text, and once a clone's URL is changed only messages still on the ref are listed.
- The 28 days are counted by each clone from its own fetches, at most seven days per fetch, so
  that no wrong clock deletes an unread message. A message may therefore stay longer.
- jaira lists a computer's git name with its key by itself. Only that computer takes the key to
  another line (`people.List.Claim`, for `jaira whoami --set`, `--join` and `--here`), as a key on a
  person's line reads what is written to them, and only when the person says who they are: a fetch
  moves none (`people.List.Unsaid`); the others must then confirm the key once. Keys of
  other computers stay on the line. What was sent under the old line and nobody fetched yet is shown
  as forged once the key has left it.
- A key stays on the list until somebody takes it off: `jaira people distrust` on the user's own
  line, by hand on another. Their own is one under their name with this computer's
  user id, or with its key and no id at all (`Box.decides`, also asked before a mailbox is switched
  on or off): two people can share a git name.
- Whoever may push can delete messages, and can put a key in the list before anybody has seen
  that person's first one.
- An inbox ref is named by a slug, and a second name with the same slug can be made. While the
  list has two people for one slug, no message in that inbox counts as proven and Comms sends
  nothing there. So whoever may push can block a person's messages, but not write as them.
- A message is shown under the jaira name of the person whose key signed it, whatever name it
  carries. A jaira name with anything but letters, digits, ASCII signs and the marks of its own
  script, or any name with the slug of a known one, counts only after `jaira people trust`. jaira
  does not compare what names look like: one in look-alike letters (a Cyrillic "o") or another
  spelling of the same text (Korean single letters, CJK compatibility characters) is a new
  person, and only the entry about their first key tells.
- `jaira handover --message` is a note on the ticket, not a message: it stays readable.

## Alternatives considered

- **SSH keys** (idea in ZQS9X7): passphrases and agents stand in the way.
- **Relying on deletion alone**: see the context.
- **age's hybrid post-quantum keys**: about 2000 characters a key in a list people edit by hand.
