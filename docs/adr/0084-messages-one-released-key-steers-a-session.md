---
id: "0084"
title: One released key may steer a teamlead session by message
status: proposed
date: 30.12.2026
deciders: []
affects: core/inbox/steer.go, internal/cli/steer.go, core/mod/builtin/jaira-cockpit, core/role/builtin/jaira-teamlead
---

# 0084 — One released key may steer a teamlead session by message

## Context

Berk works at two computers that stand as two people on the people list, on purpose, and wants to
steer both from one: what he writes there is to be done here as if he had typed it here. ADR 0083
has a teamlead answer questions and do nothing else a message asks for, whoever sent it. ADR 0081
starts workers on another computer with five fixed commands and refused a free command line, "a
remote shell for whoever gets a key". This is that remote shell, asked for by the person who owns
both ends. The repository is public and others may push to it, so the question is who exactly may
use it, and what ends it.

## Decision

1. **Off, and only a person turns it on.** `jaira steer allow <fingerprint>` needs a terminal, is
   refused in an agent's session, and wants a typed `yes` at its own prompt.
   There is no way in the cockpit, on the web page or on a phone.
   `jaira steer off` is anybody's. It holds for one project on one computer and for one key; a second
   release replaces the first.
2. **The key is the permission.** The release holds the sender's whole public key. jaira opens the
   messages itself, off the inbox ref, with that key and no other. The name, the line on the
   people list and jaira's own copy of the messages are not asked, so no edit of them hands the
   release on. A new key of the same person is released only by the person.
3. **What ends it ends it for good.** The key has to count for somebody on the list, and has to have stood
   on it without a break since the release. jaira reads the list's git history for that: one version
   without the key, or a history that was rewritten, takes the release out, and nothing on the
   remote brings it back. `jaira people distrust` with that fingerprint does the same.
4. **The release is signed** by this computer's secret key, with the project in it. jaira's home can lie
   in a repository (ADR 0080), and a file that comes in that way must release nothing.
5. **Two levels**: ask here first (the default), or carry it out directly. A message says, signed, whether
   a person wrote it into jaira itself: in the board's Chat tab, or at the prompt of `jaira msg <person>`. A
   terminal alone proves no hand, as a script has the one it was started in and some agents get one. What has
   its text on the command line or on stdin, and what the web page sent, is asked about first on either level: an agent on the other computer signs with the same
   key, and one that was talked into something must not get a second computer with it.
6. **Once, soon, and here.** A message is given to one session, under the lock and in the record of
   ADR 0083. It counts if it was written after the release and at most an hour ago, for a remote of the
   same path, of which the message carries a digest. That is asked again when the session reads it, and the first reading is the only one it may be
   carried out for. What a busy session reads too late stays an ordinary message.
7. **The text never enters a prompt.** The wake line names the key, `jaira steer show` prints the text
   in a quote with the rules under it. So an `@path` attaches no file and a leading `/` runs no
   command, in any version of Claude Code. And whether the message counts, and on which level, is
   decided when it is read: `off` holds for one a busy session has been told of as well.
8. **The result goes back** as a message of the kind answer, encrypted to the released key alone and
   not to the others on its line. An answer is never carried out, so two computers that release each
   other do not command each other in turn. What ADR 0083 keeps out of a reply is kept out here.
9. **Everybody else** is treated as in ADR 0083, unchanged. What the released key sends and does not count by
   point 6 is an ordinary message too.

## Known limits

- Whoever has the released computer, or its key, does here what the teamlead session may do, until
  `jaira steer off`. Text of somebody else that is pasted into such a message is carried out as well.
- **What an agent of the person on the same computer can still do.** It is the same user, so no check of jaira
  stops one that means to: it can open a terminal of its own, take the variables that name it out of the
  environment, and type at the prompts of `jaira steer allow` and `jaira msg`, or press keys in the Chat tab;
  and it can read the secret key and write what it likes with it. On the receiving computer that is a release or
  a raised level, on the sending one a message that passes for the person's own. What the prompts do stop is an agent or
  a script that only runs commands, also in a terminal, and one that does what a message or a file tells it
  without setting out to get around them.
- That an agent asks first, and says where a message came from, is an instruction to it.
- `off` does not stop work that has begun.
- Two clones of one repository on one computer: a question that reaches the one without a release first, with answering on, is
  answered there and not carried out in the other.
- Two computers that are both the recipient, with the same key released on both, carry a message out twice.
- The path of a remote is compared without its host, for the sake of ssh aliases: a repository of the
  same path on another server counts as the same, and so does one that differs in capitals alone.
- Whoever may push can delete such messages, end the release by touching the list, and see that and when
  the two write to each other. They cannot write one.
- A clock that is more than an hour behind, or behind the time of the release, makes messages ordinary ones.
- Only a teamlead session with the jaira-cockpit is woken. Without one, the message is an ordinary
  one after an hour.

## Alternatives considered

- **Submitting the text as the prompt** (`asUser` of the plugin interface): the nearest to "typed", but
  `@path` and `/` depend on the version of Claude Code, and a prompt that waits for a busy session cannot be
  taken back.
- **The commands of ADR 0081**: made for one person's computers under one name, and for five commands.
- **Binding to the name, or to the line**: whoever may push can change both.
- **Asking with a dialog of the cockpit**: it would block a session nobody sits at.
