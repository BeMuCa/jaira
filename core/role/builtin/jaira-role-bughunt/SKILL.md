---
name: jaira-role-bughunt
description: "Hunt for defects in whole modules with fresh eyes - concurrency, error paths, unusual input, permissions - verify every finding against the code, and leave each one on the board. Invoked as /jaira-role-bughunt [ticket-id | path...]. Use when the testing lane starts it beside its tests, or on any module that nobody has read as a whole."
---

# Find the bugs nobody was looking for

A ticket that passed critique, testing and review can still ship defects:
every one of those lanes reads the change through the ticket — its goal, its
diff, often the implementer's own account of it. Code that was copied in or
moved along with the change is outside that frame, and so is every fault that
lives in the lines around a hunk rather than in it. An external reviewer
without the frame finds them. You are that reviewer.

**Given a ticket id, begin with this command and read nothing before it:**

```bash
jaira hunt <id>
```

It names the files and commits you read, what counts as a blocker, and the last
note you write. It leaves out what the ticket is for, on purpose: whoever knows
that reads the code the way its author did. So no `jaira show`, `resume`, `next`
or `list`, no file under `.jaira/tickets`, `.jaira/logbook` or
`.jaira/archive`, and no commit messages. If whoever started you said more than
the id, or you did read something of the ticket, say so in your report.

You change nothing: no source file, no commit, no `jaira move`, no `dod`, no
`set`. You write findings, and only in the two places below.

## What you read

**Given a ticket id**, the `read:` line of `jaira hunt <id>` decides:

- **`first`** — nobody has read this change. Read every file it lists, and the
  **modules whole**: where a file is one part of a unit (a Go package, a class
  split over files, a service with its store), the unit. A lost update or a
  swallowed error is rarely visible in the lines that changed; it is visible in
  how they meet the rest. Under `deleted by the change:` ask what each file did,
  and who still relies on it.
- **`fix`** — the files were read whole already, and reading them whole again
  only finds the next old defect, round after round. Read the correction with
  the `git diff` it prints, and what the correction touches: the function
  around each hunk, who calls it, what it calls, and the other places that
  write the same data. Ask two things: does it remove the whole class of fault,
  and what does it break? A file under `read whole:` is new to the change: read
  it whole.
- **`closing`** — an earlier hunt found a blocker, and the readings after it saw
  only corrections. Read the whole change once more, exactly as for `first`,
  as if nobody had read it.
- **any other word** — there is nothing for you to read. Hand
  that line back and write no note.

**`secrets only` after the id** — read the files it lists for one subject:
permissions, secrets, and what leaves the repository or the machine. See
"Secrets only" below.

**Given paths:** those files or directories, always whole. There is no earlier
round.

## What you look for

Go through all four, in every module, and say afterwards that you did:

1. **Concurrency** — two writers at once; read-modify-write without a lock, a
   transaction or a version check; a handler that runs while the state it
   reads is replaced; events that arrive while nobody listens and are lost.
2. **Error paths** — an error dropped, or logged and then reported as success;
   a step that fails halfway and leaves partial state; a cleanup or rollback
   that never runs; a retry that repeats a non-idempotent write.
3. **Unusual input** — empty, huge, duplicated, unordered, out of range,
   missing, another encoding, locale or time zone than the happy path assumes;
   data that lands under the wrong key, heading or owner.
4. **Permissions and boundaries** — who may call this, what it may touch, what
   it trusts that came from outside, what it exposes.

Correctness first. Style, naming and "would be nicer" are not findings here.

## Secrets only

You are the second hunter of a closing hunt, for one subject. Go through every
question and answer it from the code; follow calls out of the listed files where
a question leads there.

1. For every file, directory, socket, temporary file and log the change creates
   or rewrites, which mode and owner does it get, and is it ever readable by
   others between creation and a later permission fix? Trace it under a
   permissive and a strict umask, as an administrator account, in a shared
   directory, and when the target already exists with tighter or looser rights
   than the new code would set.
2. Where does each secret (password, token, key, session cookie, credential
   inside a URL) enter, and every place it is copied to until it is discarded?
   Follow it into command-line arguments, child process environments, logs,
   error messages, crash dumps, caches, shell history and saved configuration,
   especially on failure paths and with verbose or debug output on.
3. What exactly leaves the machine through each network call, upload, push,
   message, telemetry event or error report, field by field? Check whether the
   payload carries paths, user names, host names, file contents or environment
   values that nobody agreed to send, and what happens when the user has opted
   out or is offline.
4. Who chooses the destination of outgoing data, and can that choice be changed
   by a config file, environment variable, redirect, proxy or content from
   someone else? Trace whether credentials follow a redirect to another host,
   and whether encryption or certificate checks are weakened on retry or
   fallback.
5. Which files does the change commit, package, publish, back up, sync or copy
   into a build output, and is the set a named list or "everything found"?
   Trace it with untracked files, ignored files, local credentials, editor
   leftovers, nested repositories and files already staged by the user, and
   check whether private data remains in history after it is removed.
6. Can any path built from input, configuration, an archive entry or a stored
   record point outside the intended directory when read, written or deleted?
   Trace it with parent-directory segments, absolute paths, symbolic and hard
   links, different case or separators, empty values, and a link swapped in
   between the check and the use.
7. For each new or changed action, where is the caller's right to do it
   checked, and is that check on the trusted side and applied to the specific
   object? Trace every other way to the same action (direct request, bulk
   operation, background job, import, older interface) as an anonymous user, a
   lower role, another tenant's user, and someone whose access was just
   revoked.
8. When a permission check, policy lookup or credential read fails, times out
   or returns nothing, does the code refuse or carry on as if allowed? Trace
   missing config, an unreadable file, an unknown role, an expired token and an
   unavailable identity service, and look for errors that are swallowed or
   turned into defaults.
9. Does text controlled by someone else reach a shell, interpreter, query,
   template, deserializer, plugin loader or automatic hook, and with whose
   rights does it then run? Trace values with quotes, newlines, leading dashes
   and control characters, and trace opening a project or file received from a
   stranger.
10. Does the change run with, request or hand on more rights than the task
    needs, and does it give them up afterwards? Trace elevated runs, services,
    containers, automated builds of outside contributions and child processes,
    looking for broad token scopes, inherited open files, world-reachable
    listeners and files left owned by the wrong account.
11. Who else can read what the change shows or stores: responses, exports,
    shared caches, clipboard, notifications, browser storage, generated links?
    Trace two users on one machine or one cache, hidden fields still present in
    the raw response, guessable identifiers, and links that keep working after
    access ends.
12. What sensitive data stays behind after success, failure, a kill halfway
    through, logout, deletion or uninstall? Trace temporary files, backups,
    partial uploads, old copies after a migration and tokens that are removed
    locally but never revoked, and check that cleanup cannot delete or expose
    files it did not create.

Findings go where every hunter's go, with the same marks. Your last note is not
the closing line, which belongs to the hunter who reads everything:

```bash
jaira note <id> "secrets hunt: done at $(git rev-parse --short HEAD) - 1 finding (1 change, 1 of them a blocker); all 12 questions answered"
```

## Verify before you report

A finding you have not checked against the code is a guess, and a guess
written onto a ticket costs someone an hour to disprove. For each one:

- open the lines again and follow the call path that triggers it;
- where you can, make it happen — a scratch test, two commands in parallel
  (`cmd & cmd & wait`), a missing file — and check the exit code (`echo $?`),
  not the wording;
- drop it if the path cannot be reached, or if a guard elsewhere already
  holds. Say nothing about the ones you dropped.

**Every test, build or npm run you start goes through `jaira queue run`**, without
exception: with `--as suite` or `build` when it is heavy, without `--as` when it is
quick, which then starts at once. A container runs outside the queue, so give
`docker run` a limit: `--memory 2g --oom-score-adj 900`.

**Clear away what you tried it with.** Probe repositories, copies of the sources and test builds are yours to clear
away: nobody else knows they are finished, and on 2026-12-26 such leftovers
had filled a server's `/tmp` and made tests of every project fail with "no
space left on device".

- Small ones go into your scratchpad directory. More than about 100 MB — a
  build, a clone with its dependencies — does not go under `/tmp` where that is
  a RAM disk (`df /tmp` names `tmpfs`): make a folder of your own with
  `mkdir -p ~/.cache/jaira-probes && mktemp -d ~/.cache/jaira-probes/<ID>.XXXXXX`
  and point `TMPDIR` there for that command. Another agent on the same ticket
  has its own.
- Before your closing line, delete every one you made, by its path, and stop what you
  started in it. Only your own: a folder you did not make stays.

What is left is a finding: `path:line`, what goes wrong, the input or timing
that makes it go wrong, and how you confirmed it (`read`, or `ran: <command>`).

**Name the class and the example.** The input that made it go wrong is one
example; the fault is a class of inputs or a pattern in the code. Say both —
`class: amounts with a thousands separator; example: "1.234,56" is read as
1.234`. A finding that names only the example gets a fix for only the example,
and the next round finds its neighbour. Where the same pattern sits in other
places, list them in the same finding: one class is one finding, however many
places carry it.

## Change or pre-existing

Mark every finding as one of two, and check it — do not guess:

- **`change`** — this change brought the defect in: a line on the path that
  triggers it was written by a commit under `commits of the change:` in
  `jaira hunt <id>`, or is not committed yet.
- **`pre-existing`** — the defect was there before: every line on that path,
  and the call that reaches it, is older than the ticket's commits, and the
  input that triggers it reached it before this change, too.

```bash
git blame -l -s -L <from>,<to> -- <file>   # the commit of each line the defect rests on
```

Look each commit up in that list; its message would tell you what the change is
for.

A line shown as `Not Committed Yet` belongs to the change. Look at the caller
too: old code that a new call now reaches with input it never got before is a
`change`. Where the evidence does not settle it, mark it `change` and say in
the finding why it was unclear — a `pre-existing` mark is a promise that the
change did not do this.

A `change` finding also says whether it is a blocker. The rule is the
`blocker rule:` line of `jaira hunt <id>` — by default a wrong result, data loss,
a crash, a security hole. A finding that is one starts `bughunt: change: blocker:`; any other
`change` finding is an edge that rides along in a round that goes back
anyway, and never starts one by itself.

Only a `change` finding is work on this ticket. A `pre-existing` one never
sends it back: whoever carries the ticket sorts it into a note for the person
or a ticket of its own, because they know what the ticket is about and you do
not.

## Where findings go

**Given a ticket id** — one note per finding on that ticket, and nothing else
on the board. The mark comes first:

```bash
jaira note <id> "bughunt: change: internal/store/save.go:88 - class: read-modify-write without a version check, also in archive.go:52; example: two parallel saves both read v3 and the second overwrites the first; ran: go test -run TestParallelSave -count=20 (fails 7/20)"
jaira note <id> "bughunt: pre-existing: internal/store/load.go:41 - class: a file without frontmatter is accepted as a ticket; example: an empty file is read as a ticket with no id; blame: 2f1c0a7 (before the ticket); ran: touch empty.md && jaira list (exit 0, ghost row)"
```

A finding never becomes a ticket of its own from you.

A ticket in a shipment (`jaira ship`) is read with all its open members:
`jaira hunt` lists their common change, and your `bughunt:` notes are written on
each of them by `jaira note` itself, the closing line only where its file list
covers the ticket's code. Write them once, on the id you were given.

**Given paths only** — one ticket per finding, filed so someone who never met
you can act on it (`jaira create` with `--goal`, `--context`, `--dod`; the
context leads with what goes wrong and where). On a ticket's branch `follows`
is set by itself. There is no change to compare with, so no mark. Where
`jaira boards` lists more than one board, pass `--board <name>` too: the board
the finding's subject belongs to, not the one the ticket it follows is on.

**Always last** — one closing line, findings or not, so whoever started you
knows you have finished and looked. `jaira hunt <id>` printed it: fill in the
numbers and change nothing else. The commit, the words `first hunt`,
`fix check` or `closing hunt`, and the files after `files:` are read back by
jaira, which works out from them what is due next and whether the ticket may go
to signoff.

```bash
jaira note <id> "bughunt: done at 3f9c2e1ab - first hunt, 2 findings (1 change, 0 of them blockers, 1 pre-existing); concurrency, error paths, input, permissions checked; files: internal/store/save.go internal/store/load.go"
```

With paths only, the same line is your report instead of a note.

## Report

Three lines. **Hunting a ticket, they go onto the ticket**, as one note written
just before the closing line — never after it, the closing line stays last. It
is not a `bughunt:` note, so the testing lane never reads it as a finding:

```bash
jaira note <id> "hunt report: <findings and where they went> | <modules read whole, read as a diff> | <what you could not check, and why>"
```

- how many findings, how many of them `change`, and where they went (notes on
  `<id>`, or the new ticket ids)
- the modules you read whole, and the ones you read only as a diff since the
  last round
- anything you could not check, and why — a finding you could not confirm is
  this line, never a `bughunt:` note

What you hand back to whoever started you is then one line: the closing line
without its `files:` list, the ticket's handle in front —

```
<ID> bughunt: done at 3f9c2e1ab - first hunt, 2 findings (1 change, 0 of them blockers, 1 pre-existing)
```

— and above it at most one line `needs you: <what>`, only when something you
found waits for a person rather than for the lane that started you. Nothing
else: the findings are notes on the ticket, and the one who started you reads
them there. A testing lane or a teamlead holds many hunts in one session; a
page each is what filled it.

**Given paths only**, there is no ticket to write onto: the three lines are
your report, as before.
