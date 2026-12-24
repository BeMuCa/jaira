# Deciding on a phone

The page `/waiting` of `jaira web` shows what waits for you, one project at a
time; the switcher at the top names every project jaira knows and how much waits
in each. A registered phone
can also press Execute there: ok, fix or ticket on each review note, a text, and
the cockpit on your computer carries it out as if you had pressed it there. It
can also translate a ticket and explain a note.

## Set it up

You need a private proxy that gives this machine an HTTPS name; Face ID works
only there. With Tailscale:

1. `jaira web --no-open --port 7420 --allow-host <machine>.<tailnet>.ts.net`
2. `tailscale serve --bg 7420`
3. `jaira web phone add iPhone`, typed by you at a terminal in the project's
   folder. It prints a code, valid for 5 minutes and 5 tries.
4. On the phone open `https://<machine>.<tailnet>.ts.net/waiting`, choose that
   project at the top, type the code,
   press **Check code**, then **Register with Face ID**.
5. Press **Unlock with Face ID to decide**.

A phone is registered per project: repeat steps 3 to 5 for each one you want to
decide in. In the others it can read, and the page says so.

Keep a Claude Code session with the jaira cockpit open in each such project: it
carries out what you decide there, and nothing of another project.
Two boards in one git repository show the same tickets, epics and counts, as
`jaira list` does; phones, sessions, decisions and answers stay apart per board.

## Use it

- The page stays open for 12 hours, or until you press **Lock**, which locks
  every project. Each project is unlocked on its own.
- The project stands in the address: a bookmark or a shared link opens the same
  one. Without it, `/waiting` opens the project `jaira web` was started in, or
  the one used last.
- The line above Execute says what will happen, in the cockpit's words.
- After Execute the page says what became of it. Without a running cockpit the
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
- Both are answered by the open cockpit, which takes a press within about two
  seconds while the page is open and unlocked. Without one the page says so
  after 20 seconds, and the button works again.
- `jaira web phone ls` lists the phones, `jaira web phone rm <name>` removes one.
  Lost the phone? Remove it: what it signed and nobody carried out is refused.

## What protects it

- Face ID signs a key that lives only in the phone's browser and cannot be read
  out. That key signs every Execute: for one ticket as you saw it, for exactly
  what you chose, once.
- The page's server checks the signature when it arrives; jaira checks it again
  when the cockpit takes the decision.
- Translate and Explain are signed the same way, each press once, and their
  answers go only to a page that is unlocked: without Face ID nobody makes your
  cockpit ask a model.

## What does not

- **A program running as your user on the computer** can call `jaira move --force`,
  or change jaira's own files in `~/.jaira`. The signature protects the page, not
  the machine. Only a user of their own for the agents would.
- **Reading.** Whoever reaches the proxy can read the boards of every project in the
  switcher, without Face ID.
