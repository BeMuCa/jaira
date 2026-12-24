# Deciding on a phone

The page `/waiting` of `jaira web` shows what waits for you. A registered phone
can also press Execute there: ok, fix or ticket on each review note, a text, and
the cockpit on your computer carries it out as if you had pressed it there.

## Set it up

You need a private proxy that gives this machine an HTTPS name; Face ID works
only there. With Tailscale:

1. `jaira web --no-open --port 7420 --allow-host <machine>.<tailnet>.ts.net`
2. `tailscale serve --bg 7420`
3. `jaira web phone add iPhone`, typed by you at a terminal. It prints a code,
   valid for 5 minutes and 5 tries.
4. On the phone open `https://<machine>.<tailnet>.ts.net/waiting`, type the code,
   press **Check code**, then **Register with Face ID**.
5. Press **Unlock with Face ID to decide**.

Keep a Claude Code session with the jaira cockpit open in the repository: it
carries the decisions out.

## Use it

- The page stays open for 12 hours, or until you press **Lock**.
- The line above Execute says what will happen, in the cockpit's words.
- After Execute the page says what became of it. Without a running cockpit the
  decision waits, until the 12 hours are over; the page says that too.
- If the ticket changed since you saw it (lane, notes, review, a new commit),
  nothing is done, and the page says so.
- `jaira web phone ls` lists the phones, `jaira web phone rm <name>` removes one.
  Lost the phone? Remove it: what it signed and nobody carried out is refused.

## What protects it

- Face ID signs a key that lives only in the phone's browser and cannot be read
  out. That key signs every Execute: for one ticket as you saw it, for exactly
  what you chose, once.
- The page's server checks the signature when it arrives; jaira checks it again
  when the cockpit takes the decision.

## What does not

- **A program running as your user on the computer** can call `jaira move --force`,
  or change jaira's own files in `~/.jaira`. The signature protects the page, not
  the machine. Only a user of their own for the agents would.
- **Reading.** Whoever reaches the proxy can read the whole board, without Face ID.
