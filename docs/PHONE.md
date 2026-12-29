# Deciding on a phone or another computer

The page `/waiting` of `jaira web` shows what waits for you, one project at a
time; the choice at the top names every project jaira knows and how much waits
in each, below it stand **Waiting**, **Overview** and **Messages**, and **Board**
leads to the board. A registered device, a phone or a computer, can also press Execute there:
ok, fix or ticket on each review note, a text, and the cockpit on your computer
carries it out as if you had pressed it there. It can also translate a ticket,
explain a note, answer the open questions of your chats, start Explain or Discuss
on a ticket, and show the cockpit's Overview; on the board it creates a ticket,
changes an assignee, and reads and writes messages.

## Set it up

You need a private proxy that gives this machine an HTTPS name; passkeys work
only there. With Tailscale:

1. `jaira web --no-open --port 7420 --allow-host <machine>.<tailnet>.ts.net`
2. `tailscale serve --bg 7420`
3. `jaira web device add iPhone`, typed by you at a terminal, in any folder. It
   prints a code, valid for 5 minutes and 5 tries.
4. On the device open `https://<machine>.<tailnet>.ts.net/waiting`, type the code,
   press **Check code**, then **Register this device**.
5. Press **Unlock to decide**.

Both times the device checks you, with what it has:

| Device | It asks for |
| --- | --- |
| iPhone, iPad | Face ID, Touch ID or the device's code |
| Mac | Touch ID or the password |
| Windows | Windows Hello: face, fingerprint or PIN |
| Android | fingerprint, face or the screen lock |
| FIDO2 security key | the key's PIN or fingerprint, and a touch |

Register as many devices as you like, each with a code of its own and its own
name. The computer `jaira web` runs on is one as well: open the same
`https://` address there, not `localhost`.

**"Not confirmed"** means that nobody was checked: you cancelled, the time ran
out, the device is not registered, or a security key has no PIN. Set the PIN in
Windows under Settings > Accounts > Sign-in options > Security key, in Chrome
under `chrome://settings/securityKeys`, then press again. A key that cannot
check a PIN or a fingerprint (U2F only) cannot decide.

`jaira web phone` is the older name of `jaira web device` and does the same;
what was registered with it stays registered.

That is once for this computer: the device decides in every project of that
choice, also in one that joins it later. A device registered for a single
project by an older jaira goes on without a new registration, and from the update
on decides in all of them too. If you do not want that, remove it:
`jaira web device rm <name>`.

Keep a Claude Code session with the jaira cockpit open in each such project: it
carries out what you decide there, and nothing of another project.
Two boards in one git repository show the same tickets, epics and counts, as
`jaira list` does; what you sign for one board is still refused in the other.

## Use it

- Through the proxy every repository jaira knows is reachable to read, the board
  page and its settings included; writing stays refused, but for what a
  registered device signs.
- **Change an assignee:** open the ticket under **Board**, tap **Unlock to
  change it**, type the name and press **Save**. `jaira web` writes it
  itself, no cockpit needed, also on a ticket that is only on its ref. It is the
  one field of an existing ticket a device changes. If the ticket got somebody else
  since you opened it, nothing is written and the box shows who has it now. A
  board that is a linked git worktree takes the change under its main checkout.
- **Create a ticket:** open the board under **Board**, tap **Create ticket** at
  the top, then **Unlock to create**, fill in the form and press
  **Create ticket**. It is the same form as on the computer, under the same rules,
  and `jaira web` writes it itself, no cockpit needed; the creator is you, the
  person `jaira web` runs as. Epic and milestone are created on the computer only.
  - What you typed stays in the browser, per repository, until the ticket is
    created or you empty every field. **Lock** does not remove it: whoever uses
    the same browser later can read it.
  - No answer? Press **Create ticket** again, also after a reload: it is made
    once, and the ticket opens. If you changed the text meanwhile, the page says
    that the ticket is there already, opens it and keeps your text.
  - If the page says that nobody knows how it ended, look at the board before you
    press again.
- One unlock opens every project, for 12 hours or until you press **Lock** in
  any of them; both end it in all.
- The project stands in the address: a bookmark or a shared link opens the same
  one. Without it, `/waiting` opens the project `jaira web` was started in, or
  the one used last.
- The line above Execute says what will happen, in the cockpit's words.
- Every button says at once that your press arrived, and then what is going on:
  sending, waiting for the cockpit, or what the cockpit is doing.
- After Execute the page says that the ticket moved as soon as it did. What the
  cockpit does after that - notes, the next worker, the pull request - goes on by
  itself; what came of it replaces that line. Without a running cockpit the
  decision waits, until the 12 hours are over; the page says that too.
- If the ticket changed since you saw it (lane, notes, review, a new commit),
  nothing is done, and the page says so.
- **Translate** on an unlocked ticket shows its title, goal, what was done and
  why, the light's reason and the review notes in your language; pressed again
  it shows the original. The language is `"language": "Deutsch"`, or yours, in
  `~/.jaira/settings.json` on the computer, the same the cockpit's own Translate
  uses. Execute always writes the original words onto the ticket.
- **Explain** beside a review note shows in one sentence why the note matters,
  the one the cockpit's Acceptance pane shows for it.
- The open cockpit makes both ready before you press: once a device is
  registered it asks the small model about each of the first 20 tickets that wait
  for you, once per change of a ticket. The unlocked page fetches that every
  minute, and a press then shows it at once. What is not ready yet is asked when
  you press.
- The cockpit takes a press within about two seconds while the page is open and
  unlocked, Execute too. Without one the page says so after 20 seconds, and
  Translate and Explain work again.
- The first line of a card names the ticket and its **round**: how often it has
  come to a person for acceptance. From round 2 on the line below says why it last
  went back. An agent that takes its ticket back before you decided adds no round.
- What became of a press is a small card: a sign, the ticket, a few words, the way
  the ticket took. A line with **⚠** is something you have to know or do. The full
  text is under **details**. **Unclear** means: look at the ticket before you press
  again.
- **The questions of your chats**, the list the cockpit shows as "Waiting for
  you", stand above the tickets, read anew every minute. Tap an option (the
  recommended one has a green border) or type your own answer, then press **Send
  answer**. It goes where a pick at the computer goes: to the session that asked,
  and as an `answer:` note onto the ticket.
- The page says where the answer went. If the session that asked is closed, it
  goes into the session of the open cockpit instead. If none takes it, the page
  says so, and the answer is kept in `~/.jaira/questions` on the computer.
- A question that was answered at the computer meanwhile, or that reads
  differently by now, takes no answer, and the page says which.
  If it changes while you are answering, **Send answer** waits until you press **I
  have looked**. What you typed outlives a Lock.
  If the question goes away or is asked in other words, your answer stays on the
  page, to copy, until you press **Discard it**.
- **Close without an answer** under a question settles it: it leaves this page,
  Messages, `jaira board`, `jaira inbox` and the cockpit, and no session gets an
  answer. **Close several questions…** lists every open one, also those no cockpit
  shows any more; those older than a day are ticked, and nothing is closed before you
  confirm. It works without an open cockpit.
- A question says when the session that asked has ended: nobody waits for that
  answer any more. For a question an older cockpit filed this is not known, and the
  page says that. A question about a ticket goes by itself once the ticket has left
  the lane it waited in; without a remote only an open cockpit sees that.
- **Explain all** on a ticket, and **Discuss** on one with an open question, start
  the chat the same button starts at the computer. The chat itself runs there,
  not on the device.
- An answer, Explain all or Discuss that no cockpit takes is given up after 75
  seconds. Until then a cockpit you open may still carry it out.
- `jaira web device ls` lists the devices, `jaira web device rm <name>` removes every
  one of that name, for all projects; an older jaira may have registered one phone
  twice. Lost a device? Remove it: what it signed and nobody carried out is
  refused, in every project.

## Messages

**Messages** at the top of `/waiting`, and in the menu of the board, carries the
number of what you have not read, on a locked page too. Press **Unlock to read**
there; then it has two tabs. No cockpit has to be open.

- **Notifications**: the same entries in the same order as `i` in `jaira board`,
  the open questions of your chats first. Tap one to open its ticket or its
  conversation, or to unfold it. The check mark takes it off the list here and in
  `jaira board`. A question of a chat has **Close without an answer** instead, as
  under **Waiting**; answer it there, or in `jaira board`.
- **Chat**: the people of the project with their unread messages. Tap one to read
  and write; the messages are then read, in `jaira board` too. **Send** goes the way of
  `jaira msg`: encrypted, from the person `jaira web` runs as.
- When somebody has no message key yet, or a new one you have not confirmed, the page
  says who has to do what, and sends nothing.
- What you type stays in this browser with the person it is for, through an error, a
  Lock and a reload, until it is sent. If the answer got lost on the way, press again:
  the same text is not sent twice.
- `@` and a ticket, a milestone or a person in a message opens it.

## The Overview

**Overview** at the top shows, once the page is unlocked, first a Summary and then
what the cockpit's Overview window shows. It only reads: nothing on the board and
no worker changes. The one thing you switch there stands above it:

- **Where you are** says for every project of the computer whether you are at the
  computer, on the phone or away, with a switch for each and for all, as `jaira
  away` does. It needs no Claude Code session, only `jaira web`.
- **Summary** says where the project stands when you come back after hours, in four
  parts. It needs no Claude Code session on the computer, only `jaira web`.
  - *Now*: the sentence a teamlead session wrote last and how old it is, then the
    tickets a session is working on.
  - *Since you were away*: three to seven lines with time and ticket: results,
    decisions, what is stuck, merged pull requests, releases, and tickets that were
    finished, blocked or came to a person. What came since your last visit is marked
    **new**. The browser remembers the visit for each project; after 30 minutes
    without a look at the Summary the next look is a new visit.
  - *Waiting for you*: what the teamlead needs from you, then the tickets and the
    open questions of the chats, the first three of each with their number. You
    answer them under **Waiting**.
  - *Next*: what the teamlead wrote comes next.
  - It is read anew every minute from the journal (`jaira journal`), the board and
    `~/.jaira/questions`. What could not be read is named at the end.
- **Workers** starts with every worker of yours, in all projects and on all your
  computers, those that wait for you first, as `jaira worker overview` lists them;
  that part needs no cockpit. Below it stands this project as its cockpit sees it:
  every agent on the board with its ticket, lane, state and how long
  this cockpit has seen it. For the agent that carries the ticket also its
  context, its prompt cache and who gets the next round, as `/cockpit workers`
  says it. Whoever waits for an approval or an answer stands first, marked.
  Where Herdr does not list its tabs, the page says so and keeps the last list.
- **Queue**, **PRs** (pull requests) and **Log**: the same lists as in the window. The
  Log's filters are only there.
- **Reports**: what the agents reported, newest first, ten at a time, with those
  held back from the conversation. Each names the session it reached: with
  several cockpits open, that need not be the one that answers. Reading a report
  here does not mark it as read on the computer.
  What was reported after you opened the view comes with **Reload**; **older**
  goes on below the last one shown.
- Each view but the Summary says when it was read, how long ago, and by which
  session. It is read when you open it, unless that was less than a minute ago,
  and on **Reload**.
- Without an open cockpit the last state fetched from a device stays in those
  views, with its age. It is kept in `~/.jaira/phone` on the computer, not on the device.

## What protects it

- The device's passkey signs a key that lives in its browser and that no page can
  read. It signs only after the device checked you by face, finger or PIN; a
  device that says it did not is refused, when it registers and at every press.
  The passkey is ES256 or RS256 (RSA from 2048 bits); any other is refused.
  The browser's key signs every Execute: for one project, for one ticket as you saw
  it, for exactly what you chose, once. In another project it is refused, even
  where the same ticket waits.
- The page's server checks the signature when it arrives; jaira checks it again
  when the cockpit takes the decision.
- Translate and Explain are signed the same way, each press once, and their
  answers go only to a page that is unlocked: while it is locked nobody makes your
  cockpit ask a model, reads the questions of your chats or answers one, or sees
  the Overview, its Summary and its last state included.
- Messages are read only by an unlocked device: each reading is signed. A message, a
  read mark and a done mark are signed with their whole content and count once.
- An answer is signed together with the question as you saw it, and counts once. So
  is closing questions: one that reads differently by now stays open.
- A change of an assignee is signed with the ticket, the new name and the name you
  saw, a new ticket with every field of the form, the board and the epic. Both
  are for one project and written once, also when a lost answer makes you press
  again; `jaira web` remembers that for 30 days. A new ticket takes no lane and
  follows no other. But for the messages and the closing above, `jaira web` takes
  no other kind of change from a phone.

## What does not

- **A program running as your user on the computer** can call `jaira move --force`,
  or change jaira's own files in `~/.jaira`. The signature protects the page, not
  the machine. Only a user of their own for the agents would.
- **An agent on the computer whose browser you unlocked**, when it runs as the same
  user as that browser (on Windows also one in WSL, which reads your Windows
  files). Tried with Chromium on 2026-12-27:
  - It cannot unlock: that takes your face, finger or PIN each time. Cancel a
    prompt you did not cause.
  - Once you unlocked, it can decide as you until the 12 hours are over. The
    browser keeps the session's key in its profile folder, and no page can read it
    there, but a program can. It can also press the buttons of the open page.
  - **Lock does not stop it.** Lock deletes the key for the page, but the browser
    leaves it in its files for a while. `jaira web device rm <name>` does stop it, at
    once and for all projects; then register the device again.
  - On the computer `jaira web` runs on, this gives an agent nothing new: it can call
    `jaira move --force` there anyway. On another computer it does. Do not register
    one on which agents you do not trust run as your user, or give them a user of
    their own.
- **A shorter session on a computer** would not change that, which is why it has the
  same 12 hours as a phone: an agent that waits takes the key in the first minute
  as well as in the last, and you would confirm so often that you stop looking at
  what asks. Against somebody at your desk, lock the screen.
- **A made-up device.** jaira believes what a device says about its check of you.
  What stands before that is the one-time code: `jaira web device add` wants a
  terminal, which keeps an agent from calling it by accident, not one that fakes a
  terminal. `jaira web device ls` shows every device; remove what you do not know.
- **Reading.** Whoever reaches the proxy can read the boards of every repository jaira
  knows on this computer, board and settings pages included, without a passkey.
