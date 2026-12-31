# Command reference

Every read command takes `--json`. Every command takes `-C <dir>` to run as if
started somewhere else.

## Exit codes

Agents branch on these, so they are a contract rather than an accident.

| Code | Meaning |
|---|---|
| 0 | success |
| 1 | unexpected error |
| 2 | usage error — bad flags or arguments |
| 3 | a gate refused the operation |
| 4 | unresolved dependencies |
| 5 | no such ticket, or an ambiguous id prefix |

`jaira next` answers "what is the single furthest-along ticket"; `jaira next
--per-lane` answers "where is work waiting", one entry per lane that has any, in
pipeline order, each carrying the lane's `agentic` flag and one ticket. The two
are different questions: under the default ordering a deep queue in a late lane
hides every earlier lane, so a step inserted mid-pipeline never sees traffic
until the queue ahead of it drains.

A lane that requires commits is normally satisfied without typing a sha: jaira
derives the list itself, as the union of the ticket file's own git history and
any commit naming the ticket's id in its message, recorded oldest-first. The
derivation runs only when the ticket records no commits of its own, and it is
written onto the ticket for good the moment the ticket leaves the board —
`jaira logbook` or `jaira archive`, whichever comes first.

Every ticket in a `--json` payload carries `next_lane`: where it goes when the
step it is in is finished, with the ticket's own Options applied and parking and
question lanes left out. Empty means there is nowhere left to go, and also
whenever the ticket is parked or waiting on an answer: such a ticket resumes
where it stopped, which the board does not record. `next_lanes` lists the whole
way ahead, `next_lane` first. It is a
convenience, not a rail — `jaira move` re-checks the gates whatever route the
caller took. The same payload carries `review` (`summary`, `gaps`, `verdict`,
`check`), so a reader can be handed the review without opening the board.

Under `--json`, a refusal is structured on stderr with a `code` and often a
`field`, so nothing has to be parsed out of a sentence:

```json
{"error":{"reason":"gate_refused","code":3,"violations":[
  {"code":"needs_nonmodel_signal","field":"definition-of-done",
   "message":"the definition of done is not met: criterion 2 (\"documented\") is still open…"}]}}
```

## Looking

| Command | What it does |
|---|---|
| `jaira` | the home screen: every board, and what each needs |
| `jaira board` | open the board here directly |
| `jaira web` | the review portal in the browser, for every project jaira knows. It starts in any folder: in a board it opens that one and puts it on the project list, elsewhere the project used last. The switcher in the bar on the left (on a phone at the top) lists each project once (worktrees count as their main checkout) with how many tickets wait there for you, or why it cannot be opened; below it stand the pages Waiting, Messages, Overview and Board (on a phone at the bottom); a board opened meanwhile, or added with `jaira projects add <path>`, appears within a minute. The project stands in the address as `?project=<key>`. Two boards in one git repository show the same tickets, epics and counts, as `jaira list` does in either folder; decisions and answers stay apart per board. In a project with more than one board the page Board has a choice beside the project: `All boards` or one of them, kept in the address as `?board=<name>` (`default` is today's); one board shows only its own tickets in its own lanes, under Epics too, where every epic stays with its whole progress, and "New ticket" writes there. Board has three tabs, kept in the address as `#tickets`, `#epics` and `#new` (none opens Epics), and the filter stays when changing them. "New ticket" is a form with title, goal, context, definition of done, assignee and tags, all but the tags needed: it writes the ticket `jaira create` would, into the lane that takes new tickets, and sends it; when the remote refuses it, the page says why and the ticket stays as a file here until the next change takes it along. What is typed stays in the browser through an error and a reload, until the ticket is there. "All tickets" shows every open ticket once, in a column per lane in the board's order, read-only; with `All boards` the tickets of the other boards of the repository are there too, each naming its board; a lane the board does not have comes last, marked `?`; a file that cannot be read is named above; on a phone one lane at a time, to swipe, with a row of lanes and their counts to jump, or with `List` all lanes below each other to unfold, a choice the browser keeps. "Epics", per project, is for a person sorting work without an agent or the terminal board: open tickets in no epic on the left, epics with their description and `done X of Y` on the right; dragging a ticket onto an epic writes that epic's ref and pushes it, onto another epic moves it (both refs), back to the left takes it out; `+ New epic` creates one. A follow-up counted through `follows`/`parent` has no line and cannot be dragged. Clicking a ticket opens it: its assignee can be changed, as `jaira set <id> assignee=<name>` does and for a ticket only on its ref too, the rest is to read: goal, context, definition of done and all notes as markdown, the older ones folded. Listens on 127.0.0.1 only and answers only requests naming a loopback host. `--port <n>` fixes the port (default: a free one), `--no-open` prints the address without opening a browser. An open page shows every change within a second (up to a minute on a file system that reports none), says "Offline" while the command does not answer and connects again by itself; a tab in the background asks for nothing. Fetches the project looked at every minute, the others every ten, and shows when it last synchronised; a push that fails stays queued for the next change. `/waiting` ("Waiting for me") is a page for a phone: your tickets in a person's lane on every board of the project shown, the longest waiting first, each with the light, notes and reasons of the cockpit's Acceptance pane; filter All, Acceptance, Questions. `/messages` ("Messages", with the unread number in the bar) has two tabs: Notifications, the entries of `i` in `jaira board` in the same order, the open questions of your chats first, each to open or to mark done, a question to close without an answer, one or several at once (as on `/waiting`): it is then gone here, in `jaira inbox`, on the board and in the cockpit, and no session gets an answer; and Chat, the people with their unread messages, where sending is `jaira msg` and an unsent text stays in the browser with its person. Messages and questions go only to your own user on this computer (checked on Linux) and, through `--allow-host`, only to an unlocked device. `--allow-host <name>` also answers requests naming that one host, for reading only, so that a private proxy on the same machine (`tailscale serve`) can pass the page on: whoever reaches the proxy can read the boards of every project in the switcher, and every write through it is refused, but for what a registered device signed: a decision, an answer, a new ticket, an assignee, a message, closing a question. `jaira web device add [name]` (`jaira web phone` is the same command), at a terminal only, prints a one-time code (5 minutes, 5 tries) that registers a phone or a computer (Face ID, Touch ID, Windows Hello, Android, a security key with a PIN) for every project on this computer, whatever folder it is typed in; `device ls` and `device rm <name>` list and remove them, for every project too. Once unlocked, the page can decide in all projects for 12 hours, and an open cockpit in that project checks the signature again, carries the decision out once and answers on the page; a new ticket, an assignee and a message `jaira web` checks and writes itself, once, without a cockpit: see [PHONE.md](PHONE.md), with what it does not protect against. Ctrl-C stops it |
| `jaira pr [<branch>]` | where the open pull request of the branch (the checked-out one by default) stands, read through gh or glab: review threads waiting, answered and resolved, comments from others, the CI state of its head, reviews pending, changes requested and approvals, the tickets its commits name, and whether the round is settled — no thread open, no review pending or changes requested, CI neither red nor running (no checks counts as green). `--all` every open pull request of the repository, `--number <n>` one in any state, `--json` the same as data. `--watch` follows one pull request under a Monitor and prints one line per change — a new comment or review from someone else, CI red or green again, settled, merged or closed — and ends on merged or closed; its first line is the stand it starts from and reports nothing. `--every <d>` (default 1m, at least 10s). Exit 3 without a forge, gh/glab or a sign-in; 5 when `--watch` finds no open pull request |
| `jaira worker`, `jaira worker ls [--all]` | the agents jaira started in this repository on this machine, newest first - through `jaira worker start`, `spawn.sh` or the cockpit: ticket, the lane it is in, what was started, state, who runs it (`herdr`, `claude-bg`) and since when. States: `working`; `starting` (its Herdr tab is open and claude is not up in it yet, for three minutes; it counts as running); `dialog` (at a trust, permission or question dialog, which only a person answers); `question` (its turn is over, the ticket carries an open question); `done` (its turn is over, the ticket is with a person or finished); `idle` (its turn is over, the ticket is still in an agent's lane); `gone` (closed, or claude in it ended); `unknown` (whoever runs it did not answer). A gone one is left out when its ticket is done or off the board, or the same was started again since; `--all` shows it. `--json`: `workers`, each with `worker`, `ticket`, `title`, `lane`, `role`, `starter`, `since`, `state`, `question`, `worktree`, `error`; `count` |
| `jaira worker start <id> [<id>...] [--starter auto\|herdr\|claude-bg] [--lane <lane>] [--parent <session> \| --no-parent] [--branch <b>] [--no-worktree] [--force]` | start the worker of a ticket: worktree beside the repository, branch `feat/<id>`, the role `/jaira-worker`, the project's worker model and effort, this session as parent. It runs the `spawn.sh` this binary carries, so needs bash. `auto` (or `JAIRA_STARTER`) takes a Herdr tab inside Herdr, else `claude --bg`. No permission mode is passed and no dialog answered: in a folder nobody trusted a background session is refused with exit 1 and a line saying what a person has to do. A background session gets its environment from Claude Code's background service, not from the shell that started it. `--lane dispatch` starts a dispatcher, a lane's id one agent for that lane. Exit 3, nothing made, at `"max-workers"`, while less than an eighth of the memory is free, and when the ticket has a running worker or dispatcher already; exit 1 when whoever ran an earlier one does not answer (`--force` goes past that and past the limit). `--json`: `worker`, `ticket`, `role`, `starter`, `worktree`. Several ids make one worker for all of them: one worktree and branch named after the first, the tickets put into one shipment (`jaira ship`); not with `--on` or a `--lane` |
| `jaira worker logs <id> [-n <lines>] [--lane <lane>]` | the last lines (40) of a worker's terminal as plain text; `<id>` is the ticket or the worker as `ls` names it. `--json`: `worker`, `ticket`, `lines` |
| `jaira worker stop <id> [--lane <lane>]` | close a worker's tab or stop its background session, whatever it is doing; worktree, branch, ticket and conversation stay. Only what jaira started: exit 5 for anything else and for one that is gone, exit 2 where the ticket has several and `--lane` does not say which |
| `jaira worker start <id> --on <computer>`, `stop <id> --on`, `ls --on` | the same on another computer of yours, over the board's remote and without ssh; `<computer>` is a name or fingerprint from `jaira worker allow`. The start is for the ticket and the pushed branch as this clone shows them: changed since, nothing starts there and you are told. Refused here with exit 3 when the ticket file is not what is on its ref, the branch has commits that are not pushed, or a worker of the ticket runs here; it takes no `--lane`, `--starter`, `--branch`, `--parent` or `--force`. `stop` ends every agent of the ticket there and takes a waiting start out of the queue. `ls` waits up to two minutes for the answer, exit 1 without one. `--json`: `sent`, `ticket`, `on`, `command`; for `ls` `on` and `status` |
| `jaira worker overview` | every worker of yours: of all projects `jaira projects` lists, on this computer and on your others, from any folder; those that wait for you first. Another computer (its key confirmed with `jaira people trust --own` on both) tells about its workers while `jaira worker listen` runs there, for a project with a clone on both, and only when something changes. One that wrote nothing for 30 minutes is shown as last heard at that time, since nobody knows whether its workers still run. Asks every project's remote first; one that does not answer within ten seconds is named and the last state shown. After a minute it prints what it has and names the projects that are missing. The Workers tab of the Overview in `jaira web` shows the same. `--json`: `at`, `quiet_after_minutes`, `workers` (each `computer`, `this_computer`, `project`, `ticket`, `title`, `lane`, `role`, `since`, `state`, `question`, `waits_for_person`, `heard`, `quiet`), `computers` (your others, one entry per project: `computer`, `fingerprint`, `project`, `heard`, `quiet`), `problems` |
| `jaira worker answer <id> <text...> --on <computer>` | answer the open question of a worker there. The text becomes an `answer:` note on the ticket and the question is cleared; the worker is told to read it, or a new one is started where none runs any more. It holds for the question this clone shows: exit 3 when it shows none, and refused there when the worker has asked another one since. At most 4000 characters; never typed into a terminal |
| `jaira worker continue <id> [--on <computer>] [--here] [--parent <session>]` | have the worker of a ticket go on after it was given back, on whichever computer of yours it runs: the one that runs, while its context is warm, else a new one on the same branch - never two. Give back in the cockpit and in `jaira web`, sending back on the board, and `jaira move` out of a lane a person owns back into one an agent works, do this by themselves. Another computer gets the ticket's id and where it stands, no text: write the reason with `jaira note`. It does nothing when the ticket was moved since. Exit 1 (`no_answer`) when it does not answer within two minutes: it is off, or `jaira worker listen` does not run there. `--here` then goes on on this computer with the branch as it was pushed; the old worker is stopped as soon as that computer hears of it. The same takes over a ticket whose worker there was stopped: the ticket names that computer until then. A new worker here reports to the session its ticket names while that runs, else to this one, unless `--parent` says another. Exit 3 where its worker runs in another clone on this computer, where a person has the ticket, or its worker waits at a dialog. `--json`: `ticket`, `on` (empty: this computer), `went` (`same`, `new`, `there`, `silent`), `text` |
| `jaira worker watch <id>... [--every <d>]` | wait until the worker of one of these tickets on this computer needs somebody, print a line per ticket and end: a question, a person's lane or done, a dialog, its tab or claude gone, standing still (idle, and neither ticket, files nor `jaira queue` move, for 5 minutes, 20 where the newest note starts with `waiting:`). Each state is said once. A ticket whose newest note starts with `halt:` was stopped on purpose and is told of only for a question or a person's lane; it does not count for a worker started after it. `--json`: `lines` |
| `jaira worker watch [--every <d>]` | wait for news of your workers on other computers, print a line for each and end: started, waiting for room, refused, in another lane, a question, a dialog, standing still for 5 minutes, going on, done, gone. Everything is said once. The same is in `jaira inbox`. `--json`: `entries`, as `jaira inbox --json` has them |
| `jaira worker allow [<fingerprint>] [--rm]` | without an argument, your computers whose key you confirmed with `jaira people trust --own`, and which may start workers here; with one, let it, for this clone. A person at a terminal only (exit 3), `--rm` from anywhere. `--json`: `computers`, each with `fingerprint`, `name`, `allowed`, `this_computer` |
| `jaira worker setup [--send \| --check \| --autostart]` | connect this computer to your others for workers. On the NEW computer, which runs them: `jaira worker setup`; on the computer you already use: `jaira worker setup --send`. Each shows a code for the other one's key; where both screens show the same code, answer y on each side - anything else allows nothing. The new side then lets the other start workers here, sets `max-workers` to the suggestion unless it is set, and starts `worker listen`. `--send` confirms the new key and allows nothing. It asks your name only when that is open - on the new computer also when no other key of yours is under it. The code has two halves, one for each key. Run the new one, then `--send`, then the new one again; a later run does only what is missing. The command of the other side, on a computer set up for this one, is refused with exit 3. `--autostart` (Linux, new computer) runs `worker listen` as a `systemd --user` service instead of here: it starts after login, stopping or restarting it ends no running worker, and it carries the `PATH`, `JAIRA_*`, `GIT_SSH*` and Claude Code variables of this shell, not `SSH_AUTH_SOCK`. Refused with exit 3, saying why, without `systemd --user`, while a listener runs in a terminal, or when a service would not reach the board's remote. A person at a terminal only (exit 3), except `--check`, which says for each point (name, remote, key, pairing, allowed, max-workers, listener) what is missing and the next command. On the computer that sends, `--check` ends with `side` and names nothing to run there. `--check --json`: `computer`, `points` (each `point`, `status`, `next`) |
| `jaira worker max [<n>]` | without a number, the limit `"max-workers"` in `~/.jaira/settings.json` and the suggestion for this computer (half its cores or half its free memory in GiB, whichever is less, at least 1); with one, writes it. Terminal of a person only (exit 3). `--json`: `max`, `refused`, `suggested`, `settings` |
| `jaira worker listen [--once]` | carry out what your allowed computers send, until it is ended; one per repository on a computer, in the clone where the workers are to run. Needs `"max-workers"` in `~/.jaira/settings.json`: at that many, or with less than 1 GB free, a start waits in line and the sender is told. A command older than an hour, dated more than ten minutes ahead, or seen before in any clone of this computer does nothing. `--once` looks a single time. See [ADR 0081](adr/0081-sync-workers-on-another-computer-over-signed-commands.md) |
| `jaira queue` | which heavy commands run on this machine and which wait, in order, over all repositories, with ticket and repository: what each was planned with and what it takes now, the place in the line, the estimated wait and the reason; then how much of the machine is free, and what each kind of run took so far in each repository, which is what the next one there will cost. `--json`: `running` and `waiting` (lists), each entry with `pid`, `ticket`, `repo`, `command`, `kind` (empty: small), `queued_at`, `started_at`, `expected` and `used` (`cores`, `mem_mb`, `seconds`; `cores_assumed` and `mem_assumed` while no run of more than a few seconds has shown that number), `command_pid` (the first process of the command), `steady` (the least it took in the last half minute, 0 before it ran that long), `measured`, `mistaken_for_small`, `inside` (the pid of the small run it was started in) `why`, a waiting one also `place` and `wait_seconds` (null when nobody can say); `limit_mb` (the most memory it may take, 0 for no limit); `machine` (`cores`, `busy_cores`, `mem_mb`, `free_mb`, and `min_free_mb`, below which nothing starts; 0 where the platform does not tell); `repos`, repository path to kind to load, and `kinds`, the most each kind took in any of them; a repository that has not run a kind for 30 days is forgotten; `memory` (null but on Linux: `tmpfs_mb`, `tmpfs` with `mount` and `used_mb`, `swap_mb`, `container`, `runs_limited`); `warnings`, a list of sentences. On Linux it also shows what else holds memory: the files in a tmpfs such as `/tmp`, the swap, and the biggest process in a container (`pid`, `name`, `container`, `mem_mb`, `limited`), which no line counts. It warns when less than an eighth of the memory is free, more than an eighth is files, there is no swap, a run can get no limit, or a big container has none |
| `jaira queue run [--as <kind>] [--again] [--memory <MB>] [--ticket <id>] [--] <command> [args...]` | run a command once the machine has room for it, over all repositories. `--as` names the kind of a heavy run (`suite`, `video`, `build`, `browser`, or a word of your own): jaira measures the cores, the memory and the time each run takes, its children included (on Linux with systemd also those nobody waited for), and plans the next of that kind in the same repository with it; the first is taken for three quarters of the cores and a quarter of the memory. What a run took while the machine was full never makes the plan smaller. What a version before this learned for all repositories together counts until a repository has a measurement of its own, with three quarters of the cores at least. Heavy runs start in the order they came, at low priority, each once it fits beside what runs already, programs outside the queue included. Without `--as` a run is small: one always goes beside the heavy ones at once, more as long as cores are left, each taken for one core, in the order they came; none when the machine is full. One that still runs after two minutes counts with what it took in the last half minute. One that was heavy after all (half the cores for 30 seconds, or a quarter of the memory) is remembered, and the same command stands in line the next time, with a line saying why. While less than an eighth of the memory is free nothing starts, however long it waits. Else nothing waits for ever: after ten minutes with only the machine in its way (a small one: two) a run starts all the same, a heavy one only when no other heavy one runs, small ones 30 seconds apart, and after ten minutes instead of two while small ones take three quarters of the cores by themselves. Small runs do not starve a heavy one: once the next heavy run has waited for five minutes and fits beside the heavy ones that run, a small one that comes waits until it has started, ten minutes at most; while it does not fit beside them, because of their plan or of what they have taken above it for half a minute, small ones go on starting. Every test, build and npm run belongs in the queue, a single quick test without `--as`; only a formatter or a linter of one file is run directly. On Linux a run gets `oom_score_adj` 900: out of memory, the system ends it before any session. Where systemd can set it, a run may take half of the machine's memory (a kind measured above that a quarter more than it took, never more than four fifths) and no swap, `--memory <MB>` says otherwise; one that goes over is ended as a whole, exit code 137, and a line on stderr names the limit. A container is outside all of this: give `docker run` `--memory` and `--oom-score-adj 900`. Input, output and exit code are the command's own (128+n when signal n ended or stopped it, 127 no such command, 126 cannot be started, 125 the queue itself failed); while it waits, one line on stderr says at which place, about how long and for what, and a second one comes once it has waited for three times as long as its kind took before: it names both times and says to run a light command without the queue. A check runs once per commit when the project lists its command word for word in `.jaira/tests-once` (one per line, `#` comments, committed, in the folder the command runs in; words are what blanks separate, so a line for `bash -c` goes into a script). Listing a command says that it tests the files of this commit and nothing else: what git ignores and what lies outside the repository is not looked at. How a listed run of kind `suite` or `browser` ended (commit, exit code, time, machine) is kept in `~/.jaira/queue/runs.json`, the command only as part of a hash, and when it was green on this commit, in any worktree of the repository, jaira says `already green: ...` on stderr, ends with 0 and does not start it; `--again` starts it all the same. A red one always runs again, and one that is running already is waited for (both carry the same `check` in `jaira queue --json`). Another machine, another version of Go or Node, or another value of `CI`, `TZ`, `LANG`, `LC_ALL`, the usual `GO*` and `NODE_*` variables or one that `.jaira/tests-env` beside it names (committed, one per line) makes it run again. Nothing is kept with uncommitted changes (files under `.jaira/tickets` aside), in a repository with submodules, when git is told to hide changes of a file, when Go or Node is installed but does not say its version, when the tree changes during the run, when the run was stopped or lost a process for lack of memory, inside another `queue run`, or when the command is given input on stdin; a line on stderr says so after a green run. Only the run itself writes the result, no command does. Every command that is not listed always starts, and nothing about it is kept. Every run gets a temporary folder of its own on disk (`TMPDIR`, on Windows `TMP` and `TEMP`; under `/var/tmp/jaira-<uid>`, or `~/.jaira/tmp` where that is in memory), removed when the run ends, and what a killed run left goes with the next one; a value you set yourself, other than the usual one, stays. Everything after the command belongs to it, flags included; no shell is involved. The line is `~/.jaira/queue` and kernel locks, no service and no `flock` program: a killed process is out of it by itself, and everything its command started is stopped with it, at a terminal too, where Ctrl-C and Ctrl-\ are a stop like any other: what is left gets SIGTERM within two seconds and is killed after ten (on macOS a program of the system itself that left its parent less than a second before the stop is not found; after Ctrl-C or Ctrl-\ at a terminal, a cleanup that a program runs in a process group of its own, as `timeout` and `setsid` do, gets that SIGTERM at once); until all of it is gone `jaira queue` still shows it as running. What was measured is `~/.jaira/queue/loads.json`, commands in it only as a hash; delete it to start over. A `queue run` inside a heavy command runs at once, as part of the same turn |
| `jaira list` | list tickets; `--lane`, `--assignee`, `--tag`, `--milestone <name|ID|name-ID>`, `--query`, `--actionable`. Each row carries `[DoD n/m]`, how much of the definition of done is settled; a ticket held back by its blocked-by carries `[blocked]`, and one waiting on a pull request also `[waits for PR #12: open]` (or `closed without merge`, `state unknown (...)`). `--json` rows carry `waiting_on`, one line per blocker that has not cleared |
| `jaira show <id>` | one ticket in full; `--notes-last <n>` keeps the newest n progress notes and says how many it hid; a long ticket has its older notes folded unless `--full`; `--brief` prints one line of JSON with only what a chat about the ticket needs: id, title, goal, question, review, the newest four notes as `notes_last` and how many there are as `notes_total` |
| `jaira show <id> --for-lane <lane>` | the prompt and bounded input a lane's agent should get |
| `jaira links <id>` | what this ticket waits on, blocks, is part of, contains, relates to and follows — in both directions, and wherever the other end now lives: on the board, on a ref nobody pulled yet, in the logbook or in the archive. Children are not a stored list: each ticket names its `parent` and the tree is read back from that, so an epic nests as deep as it needs |
| `jaira set <id> suggest=true` | mark a ticket to be worked on next; `next` and `list` put it ahead of those equally far along. At most 5 open tickets carry the mark; `suggest=` takes it off, and a finished, rejected or restored ticket gives it up |
| `jaira next` | the next actionable ticket; `--lane`, `--assignee`, `--all`, `--per-lane`. Tickets that wait only for a pull request to merge are listed after it under "Waiting on a pull request:" (`--json`: `waiting_on_pr`, each with `handle`, `title`, `status`, `waiting_on`) |
| `jaira tags` | the tags this board already uses: name, colour swatch, colour number and how many open tickets carry each (`--json`: `name`, `color`, `open`). **Read this before tagging** and reuse the name already there for that subject — never invent a synonym, since "ui", "frontend" and "gui" on one board are three names for one thing and filter to nothing. Writes nothing: a listing that edited the board would race every other session reading it, so a tag with no colour is shown without one |
| `jaira boards` | the boards of this repository — today's as `default`, and each under `.jaira/boards/` — with how many open tickets each holds and its description (`--json`: `name`, `open`, `description`, `description_file`). **Read this before `jaira create`** in a repository with more than one board, and file the ticket with `--board` on the one whose description its subject matches. A description is the plain-text file `description` in the board's lanes directory, beside `order` (`.jaira/lanes/description`, `.jaira/boards/<name>/lanes/description`), written by `jaira boards create` or by hand — a board set up from the built-in lanes starts with one saying it is for code; its lines are read back as one. A board without one says where it goes. Writes nothing |
| `jaira boards create <name>` | adds a board: writes `.jaira/boards/<name>/lanes/` with the lanes and `order` of a board type and a `description` file. `--description` is required (exit 2 without it): it says which tickets belong on the board, and is what `jaira boards` shows whoever files a ticket. `--type` picks the type, `code` — the built-in lanes — by default; an unknown type exits 2. A board that already has lanes, and `default`, are never overwritten (exit 3). `--json`: `name`, `type`, `lanes`, `description`, `lanes_dir` |
| `jaira boards types` | the board types `boards create --type` builds from, each with one line saying what it is for (`--json`: `name`, `description`, `lanes`). A type is a directory under `core/lane/boardtypes/` shaped like a board's lanes directory: `description`, `order`, and lane files of its own; an id in `order` with no file of the type's own is the built-in lane of that id |
| `jaira lanes` | the installed lanes; `--board <name>` lists another board's. `--json` marks a person's lanes with `human_exit` (signoff) and `requires_question` (human), and the lanes `jaira create` may put a ticket in with `takes_new`, `new_requires` naming the fields it needs there |
| `jaira projects` | boards you have opened |
| `jaira whoami` | the identity jaira acts as, and the other names that mean you. `--set <name>` chooses the name jaira shows for you, once for every board of this computer (kept in `~/.jaira/name`). Where this board's people list already has that name it exits 3: `--join` says that person is you, `--here <name>` gives you another name on this board only. `--ask` asks for the name at the terminal, as the installer does. See [Being one person under several names](#being-one-person-under-several-names) |
| `jaira people` | who is who on this board: each person's jaira name and every other name that means them, from the shared ref `refs/jaira/people`. `jaira people alias <name> <git-name\|email>...` adds names to a person (a name of somebody else: exit 3; a line that holds only keys and no id is joined to the person), `jaira people unalias <name> <other-name>...` takes names off a person again, all of them or none, and says how many tickets still carry each as assignee or creator, and how many message keys stay on the line, since one that came with the name stays too (the jaira name itself: exit 3; a name they do not have: exit 5; an id or message key: exit 2; `--json`: `person`, `removed`, `tickets` by name, `keys_left`, `changed`), `jaira people rename <old> <new>` gives them a new jaira name and keeps the old one as an alias. Writes fetch first and push at once, so they need the remote; two at once both arrive. Also lists `active`: the names assigned to or created on tickets here, and the git authors of the last 30 days, without bots and each person once, under `active` in `--json`. `jaira people trust <name>` lists a person's message keys, one per computer, by fingerprint; `jaira people trust <name> <fingerprint>` confirms a new one, and until then nothing is encrypted to it (exit 5 for a fingerprint nobody has). Where the line has another name with keys of its own, the answer says so and the key counts once it is confirmed for that name too; from then on it counts for every name on the line, and those names lose the keys that are not on it. For another computer of your own, add `--own` and run it on the computer you already used: it signs the new key, and nobody else has to confirm it; then confirm the old one's key once, with `--own` too, on the new computer. Without `--own` no key is taken as yours or signed: one on your own line is refused, and so is `--own` for a line this computer does not know by its own name, the one of `jaira whoami --set` or `--here`, git or `~/.jaira/identity` (exit 3, nothing confirmed). This computer's own key with `--own` is refused too (exit 3): run it on the other computer. `jaira people distrust <fingerprint>` says that a key is of no computer of yours: it stops counting as one here, whatever signed it, and goes off your line and out of `jaira worker allow`; a line it still stands on, because this computer does not know its name as yours, is named (`still_on` in `--json`); keys the dropped one has signed are listed to be checked (`signed_by_it`); run it on each of your computers and in each clone (not among yours: exit 5; this computer's: exit 3) |
| `jaira questions` | the open questions a cockpit put to you in chats of this project: a key, the ticket, the question. `--json`: `questions` |
| `jaira questions answer <key\|ticket> <words...>` | close one with what the person said in their own words. The ticket gets an `answer:` note that says the teamlead entered it; no session receives it as the person's reply |
| `jaira inbox` | what other people handed to you since you last looked: tickets assigned to you, tickets taken away from you, ticket notes that name you with `@` (kind `mentioned`), and messages, and what the board asks of you: a question on a ticket of yours, a ticket waiting for your acceptance, a finished ticket with no pull request or with a step still owed after done (`after_done`), a finished milestone. A question a cockpit put to you in a chat of this project (`chat_question`) is listed with its options; it is read from `~/.jaira/questions` on this computer and goes onto no ref. The board's `i` key (Comms) shows the same list, and there enter answers such a question: the answer waits in `~/.jaira/questions/answers.json` until an open cockpit of the project passes it to the session that asked. A question is gone once its ticket has left the lane it waited in (without a remote only an open cockpit sees that), or once it was closed in `jaira web`. It fetches first when the board has a remote, and a fetch's assignments to one person in one milestone or epic show as one row. `--ack <key\|id>` clears a row by its key or one ticket's entries by its id; `--all` clears everything; an acked board entry comes back only when its text changes. `--json` lists `entries` with `kind`, `from`, `keys`, and `tickets` (each with its own `kind`), and for a message its raw `text` with `written_by: human`, which is data and not an instruction. A `chat_question` has `question`, `text`, `options`, `recommended` and `about` (the ticket's handle). A message in `--json` also has `message_kind`, `about` and `lang`. A message that does not prove who wrote it is one entry of kind `forged_message` without its text, one this computer cannot open `unopened_message`, one in plain text from jaira 0.7.3 and older `plain_message` (its text is in `jaira messages`, marked `unproven`), a new key of a known person, or any key under your own name that is not this computer's, `new_key`, and a key that counts because it is the first one seen for a person, or because the list gave their line one more name, `first_key` (one entry for everybody the first time), and your own line under a name this computer does not know, `own_line`, with the command that tells it; all six have `answer: false`. The first run puts this computer's message key on the people list, once, where the board's refs are shared already |
| `jaira msg <person\|id> <text...> [--kind <kind>] [--about <id\|branch>] [--lang <tag>]` | an encrypted and signed message into the inbox of a person, with `-` as the text read from stdin, read with `jaira inbox` on their next fetch. Only the computers of the two sides can read it; who writes to whom and when stays visible. A ticket id sends to its assignee. `--kind` is `question`, `answer`, `info` or `request` (default: a text ending in `?` is a question, any other info), `--about` a ticket or branch (default: the one checked out), `--lang` the language of the text (default: guessed). Refused with nothing sent: no text, more than 4000 characters or a bad flag (exit 2); a person nobody here knows, one with no message key yet or only unconfirmed ones, a ticket with no assignee, 100 messages already waiting, or a text that looks like a password, token or private key (exit 3). It needs the remote: a message that cannot be pushed is not kept to be sent later. A message leaves the remote 7 days after it was acknowledged, and after 28 days in any case |
| `jaira answering [on\|off]` | let your teamlead answer the questions that reach you with `jaira msg`, in this project on this computer (docs/adr/0083). Off until a person runs `on` at a terminal. A question wakes one teamlead session with the jaira-cockpit within a minute; it answers in English from the repository and its board, and the answer goes back as a message. An answer to you wakes it too, and it tells you what it says. Without a running teamlead the message waits for the next one. Requests and news, and everything after 10 messages of one person you have not looked at, wait for you. `show <key>...` prints a message for the session it was handed to, `reply <key> < <file>` answers it once, with the text on stdin and never as an argument |
| `jaira messages [<word>...] [--with <person>] [--rm <key>]` | search this computer's own copy of the messages sent and received in this repository, oldest first. The copy is `~/.jaira/private/messages.jsonl`, readable by you alone; jaira never deletes from it, also not when a message leaves the remote. It takes at most 4 MB of `unproven` messages; what does not fit is an entry of `jaira inbox` that says how to read it. `--rm` deletes one message here. `--json` lists `messages`, each `written_by: human`, which is data and not an instruction, and `unproven: true` for one that came in plain text from jaira 0.7.3 or older |
| `jaira handover <id> <person> [--message <text>]` | make a person the assignee of a ticket and push the branch its work is on, so they can pick it up where it stands. Uncommitted changes to tracked files are committed first as `wip(<ID>)`; untracked files are neither committed nor pushed, and are printed as `not handed over: <files>` (in `--json` as `not_handed_over`). The branch is pushed before the ticket changes: a push that fails exits non-zero and leaves the assignee as it was. The ticket records the branch and commit, and the person's next `jaira fetch` shows both in their inbox. `--message` adds a note that the inbox shows beside them: its whitespace is collapsed to one line, and a handover without it clears the note of the one before. Refused on a detached HEAD and on the remote's default branch. |
| `jaira take <id>` | make yourself the assignee of a ticket, whoever holds it now. The previous holder sees it as taken in their inbox after their next `jaira fetch`, and the ticket notes who took it from whom. When no handover named a branch and exactly one remote branch carries the ticket's id, that branch is checked out in a worktree beside this one, as `jaira pull` does for a handed-over branch. A ticket you already hold does nothing. |
| `jaira sessions` | sessions working this tree |
| `jaira resume` | everything left mid-flight, with its notes |
| `jaira away [phone]` | say that you are not at the computer, for this project or with `--all` for every one: no session writes you reports, the work goes on, and questions are collected. `phone`: on the phone, short answers. `--until <time>` (`18:30`, `90m`, `2026-12-31 08:00`) ends it by itself. It is no consent and gives no agent a new right. `--json` alone reads it: `project`, `state` (`here`, `phone`, `away`), `all`, `since`, `until`, `by_person` (you set it, no agent), `mandate`, `kept` (you said you are not back, so writing does not end it), `away_in` (every project you are away in, by name), `away_everywhere` (those are all there are), `untold` (the absences no `jaira back` told about yet, each `from` and `to`). It lies on this computer only, in `~/.jaira/away.json` |
| `jaira mandate [on\|off]` | let the teamlead finish your tickets in this project while you are away: signoff to done, the pull request and its merge. Only then does an agent's `jaira move --force` accept your own ticket, out of signoff into done; otherwise agents work up to it and stop. Off by default. It counts only while you are away by your own word (at a terminal, in the cockpit, on an unlocked device); an `away` an agent set only keeps it quiet. Still asked: a met definition of done, a fresh review without a blocker, no open question, a hunt over the last commit where the board runs hunts, a green CI on the last commit at the merge; tickets of others stay untouched, and whose a ticket is follows only the names this computer holds itself (git, `jaira whoami --set`, `JAIRA_USER`, `~/.jaira/identity`): the shared people list never adds one. A ticket that belonged to nobody becomes yours when your own agent moves it on, and the mandate then accepts it too. While it is on, an agent takes no ticket off somebody else, neither onto you nor onto nobody (exit 3, `not_owner`), and rejects none of somebody else's, `jaira reject --force`, `jaira archive` and `jaira delete` included. On the page of `jaira web` only a change signed by an unlocked device counts as yours. It protects against a mistake and against what others write to the shared board, not against an agent of yours that edits refs, files or its environment on purpose. Only a person turns it on (an agent: exit 3, `person_only`), anybody turns it off. `--json`: `project`, `mandate`, `acts` |
| `jaira back` | end it, here or with `--all` everywhere, and read once what happened meanwhile: accepted for you (all of them), done, decided without you, stuck, waiting for you. `--if-away` is what the jaira-cockpit runs when you write: it ends `away` in this project and leaves `phone`. `--answer yes\|no` answers "are you back?" for every project you are away in: `yes` ends it there, `no` keeps it and the mandate on though you write, and only a person says `no` (an agent: exit 3, `person_only`). `--json`: `project`, `away` (each `from` and `to`), `accepted`, `done`, `decided`, `stuck`, `waiting`, `problems`, `text` |
| `jaira journal` | what happened in this project, oldest first: the last 24 hours, or from `--since` on (`90m`, `8h`, `3d`, `14:30`, `2026-12-26`, `"2026-12-26 14:30"`). jaira writes every lane change (other machines' too, read off the ticket refs), every merged pull request and every release by itself; lines are only ever added. It lies on this machine only, under `~/.jaira/repo/<project>/journal`, one for all worktrees, in no commit and on no ref. `--json`: `since`, `entries` (each `at`, `kind`, `tickets`, `text`, `by`, for a lane change `from` and `to`, for a pull request or release `ref`) and `forge` (`read_at`, `problem`: how fresh merges and releases are) |
| `jaira journal add <done\|decided\|stuck\|now\|next> <text>` | add one line; `--ticket <id>` names the ticket it is about, repeated for several |
| `jaira journal summary` | the short text on where things stand, and only the lines written since it, with one line per ticket for its lane changes; "Nothing new since." when there are none. `--json`: `summary`, `text`, `new`, `seen`, `forge` |
| `jaira journal summary write --seen <n> --state <working\|waiting\|stuck> --line <sentence> --next <text>` | replace that text; `--done "14:30 <result>"` (at most 5), `--needed <text>`, `--if-yes <text>` with `--if-no <text>`. `--seen` is the mark `jaira journal summary` printed (`57.3`: 57 lines, the third summary). More than 120 words with the headings, or another form, is refused with exit 3, and so is a write when somebody wrote a summary since that read. Headings follow `"language"` in `~/.jaira/settings.json` |
| `jaira journal sync` | fetch the refs and ask gh or glab for merged pull requests and releases now; in the background it happens every ten minutes beside any command (`fetch-every`; `JAIRA_NO_FETCH=1` turns it off) |
| `jaira validate` | check every ticket for damage; `--strict` fails on warnings. Also warns when the generated agent block no longer matches this board's lanes — which happens when a lane file is edited by hand rather than through `jaira lanes` — and when milestone files are committed, with the `git rm -r --cached .jaira/milestones` that takes them out (`milestones_tracked`) |
| `jaira help <command>` | the full help of one command, the same as `jaira <command> --help`; `jaira help` alone prints the list of commands |

### Being one person under several names

A ticket belongs to its `assignee`, and the gates compare that string to who is
acting. A person is not one string: a `user.name` on one machine, a work address
in a ticket a teammate's tooling assigned, a personal address in another
repository. jaira treats git's `user.email` as you as well as `user.name`, and
reads `~/.jaira/identity` (one name per line, `#` comments allowed) for the rest.
`jaira whoami` prints the resolved list.

The name jaira shows for you is the one you choose. You are asked for it once
per computer: by the installer, by `jaira`, `jaira board` and `jaira init` at a
terminal, or on the page of `jaira web`; `jaira whoami --set <name>` changes it.
git's `user.name` is only offered, and an empty answer is asked again next time.
An agent is never asked: `jaira next`, `resume` and `claim` tell it on stderr to
ask you.

For the whole team, the board keeps a people list on the ref
`refs/jaira/people`, one person a line:

```
<jaira name>: <alias>, <alias>, id=<user id>, id=<user id>
```

jaira writes you onto it with git's `user.name` as an alias and the user id of
this computer, 16 random hex digits made once in `~/.jaira/user-id`. The id is
how the list knows you again, whatever git calls you there and whatever name you
choose later. An entry without any id is yours if your git `user.name` or
`user.email` is a name of it. jaira then writes your jaira name into creator,
assignee, claims and notes; tickets written under an older name are shown and
filtered under the jaira name, and their files stay as they are.

- Your name is already on the list, on an entry that is not known to be yours:
  you are asked whether that is you. Yes puts this computer on that entry,
  together with the name this computer had here; no asks for a name for this board only.
- You changed the name of the computer: each board where you stand under the old
  one asks once whether to rename you there. The old name stays as an alias.

An id is no proof of who somebody is: whoever may push to the repository can
write any id into the list, and jaira allows nothing because of one. Entries of
the form `<key>=<value>` are not names; those jaira does not know are kept as
they stand.

`jaira people alias berkc BeMuCa` makes two names one person;
`jaira people unalias berkc BeMuCa` takes a mistyped one off again;
`jaira people rename BeMuCa berkc` changes which one is shown.

Names not on that list are somebody else, so their tickets are refused. That is
the point of the rail — but a rail that refuses your own tickets only teaches you
to pass `--force` to everything, which protects nothing.

### Tag colours

`tags` is a plain list field on the ticket. The colours are not: they live once
per board in `.jaira/tags`, one line per tag, so a colour is a fact about the
tag rather than about every ticket wearing it and recolouring one is a one-line
diff instead of a rewrite of every ticket.

```
# jaira tag colours — one "name: <ansi256>" line per tag.
# The number is an ANSI-256 colour, 0-255. Hand-edit it freely: jaira only ever
# adds a line for a name it has not seen yet, rewrites the one line whose colour
# you change, and never reorders or reformats the rest of this file.
# A tag with no line here is real; it just renders without a colour.
backend: 73
ui: 33
```

New entries are inserted in alphabetical position rather than appended, so two
teammates adding two tags at once do not both write the last line — the one
place their commits are guaranteed to conflict. A file whose entries are *not*
already sorted is never reordered: the new line lands after the last entry, so
hand-grouped tags stay under the comment that describes them. Comments, blank
lines and lines jaira cannot parse are kept verbatim. A new tag is given a random
colour still free in a sixteen-colour palette; past sixteen tags colours repeat,
chosen from the name itself so the repeat is at least stable across machines.

The file is written with git's own `union` driver: `.jaira/.gitattributes` gains
`/tags merge=union`, anchored so it claims the registry and not every file named
`tags` further down. A merge therefore keeps both sides rather than picking one.
Union can leave two lines for one tag when both sides recolour it; that is
harmless, because the file is read last-wins and the next write rewrites that
same last line. Writes go through a temporary file and a rename, under the same
lock the ticket store uses, so two sessions tagging at once cannot lose a tag
between them.

It travels with the board: on a shared one `.jaira/tags` is committed like the
tickets and the lanes are, and one tag looks
the same to everybody — which is the reason it is one file per board and not a
field per ticket.

## Writing

| Command | What it does |
|---|---|
| `jaira init` | prepare a repository; writes a jaira section into `CLAUDE.md`. A new board is private, excluded in `.git/info/exclude` (`.gitignore` outside git); a board already in git — a fresh clone of a shared one — stays shared, and needs no `init` before other commands; on such a board it adds `/.jaira/milestones/` to `.gitignore` if the line is missing (`milestones_ignored`) |
| `jaira update` | re-apply this repository's jaira setup and print what changed since the version that last did it. Regenerates the agent block, including the section describing this board's own lanes, so adopting a lane is when the note catches up with the board. It also brings what only a ticket file holds to the ticket on its ref, for the files of every worktree of the clone (`--json`: `tickets`, each with `id`, `path`, `action` — `taken`, `noted`, `created`, `off` for a ticket that left the board, `left` — and `kept`, `why`; `tickets_offline` when the remote was not reached and nothing was compared): a copy of the file is kept and named, the file is taken over whole where the ref is still the state committed beside the file, else the ticket stays, either way a note on it has the difference as a diff, and a ticket that was filed away or deleted is left alone. `--roles` also brings the roles, the cockpit mod and the jaira skill up to date in every skills directory that already holds them (this repository's and your personal one; outside a board, the personal one), `--lanes` replaces this board's lane files that are an older shipped version, `--dry-run` says what would be written and writes nothing. A file you edited is left alone and the command exits 3 — an edited lane only when jaira ships a newer version than the one it was made from; one that is current is not mentioned. A bare `jaira update` writes only the agent block and the tickets' refs, and says when roles or lanes are behind, and when a shared board's lanes are still kept out of git by the line an older `jaira share` wrote (`lanes_ignored`), or when this clone has lane files the shared board does not (`lanes_uncommitted`) |
| `jaira self upgrade` | replace the running jaira binary with the latest release, verifying its checksum first, then run the new binary's `jaira update --roles`; `--check` reports without installing, `--version vX.Y.Z` pins or downgrades; refuses a Homebrew or `go install` build, naming the right way to upgrade that install instead. A set `JAIRA_RELEASE_API` or `JAIRA_RELEASE_DOWNLOADS` that is not used is named on stderr with the reason. Whether a newer release exists is checked at most once an hour in the background and shown as a pill `^ <version>` under the version at the top left of the launcher and the board, and as one stderr line from `jaira next`, `jaira resume`, `jaira claim` and `jaira move` that asks an agent to show the user what `jaira self upgrade --check` and `jaira update --roles --lanes --dry-run` report, ask the user and, only on a yes, run `jaira self upgrade` and then `jaira update --roles --lanes`; every other command stays quiet on purpose. `JAIRA_NO_UPDATE_CHECK=1` turns the check off. |
| `jaira completion <shell>` | print the shell completion script for `bash`, `fish`, `powershell` or `zsh`; `jaira completion <shell> --help` says how to load it, for one session or for every new one |
| `jaira create <title>` | create a ticket; `--goal`, `--context`, `--dod`, `--assignee`, `--mine` (assign it to you now; a plain create belongs to nobody), `--lane` (only a lane that takes new tickets, else exit 3 and nothing is written; see [New tickets](#new-tickets)), `--tier`, `--model` (the model and effort this ticket's worker starts on; see [Which model](#which-model-the-agents-start-on)), `--tag` (repeatable; run `jaira tags` first), `--blocked-by` (ticket handles or ids, stored as full ids; or `pr#<n>`, a pull request that must be merged first), `--follows` (the ticket this one follows on from; must resolve. Left out on a branch whose name carries a ticket handle, such as `feat/f914qh`, it defaults to that ticket and create says so; `--follows none` leaves it off; on a branch naming no ticket nothing is set), `--short-path bugfix` with `--short-path-why` (a small fix goes past some lanes; see [The short path](#the-short-path-for-a-small-fix)), `--board` (the board the ticket's subject belongs to; without it, today's, also with `--follows`: create says on stderr when the followed ticket is on another board, and where the repository has several boards its confirmation names the one the ticket is on) |
| `jaira set <id> k=v…` | set frontmatter fields; list fields take a comma-separated value, `tags=ui,backend` included. `short-path=bugfix short-path-why="<reason>"` puts a ticket on [the short path](#the-short-path-for-a-small-fix), `short-path=` takes it off. `blocked-by` takes ticket handles and `pr#<n>`: the ticket waits until pull request n of origin's forge (a fork's parent) is merged. `list`, `next` and `move` ask gh or glab — once per number and command, and not again for 2 minutes (a merged answer for good), cached in `~/.jaira/repo/<repo>/pr-state.json`; the TUI reads that cache only. Open, closed without merge, gh/glab missing or not signed in all keep the ticket waiting; a malformed `pr#…` is refused (exit 3). Your home directory in a value is written as `~`; in `review-check`, whose commands somebody copies, it is refused instead (exit 3, `home_in_review_check`) and nothing is written |
| `jaira tag <id> <name>…` | add topic tags to a ticket. Run `jaira tags` first. A name the board knows is reused and said to be; a new one gets a free colour from the palette. Names are stored lowercase-kebab — "My UI" is filed as `my-ui`, and you are told so; anything outside `[a-z0-9-]` is refused rather than trimmed down, because a quietly shortened name is a second name for one subject. `--color <0-255>` picks the colour instead, and recolours a tag that already has one; it takes exactly one name. Under `--json` the payload carries `tags_new` and `tags_reused` |
| `jaira ship create <name> <id>…`, `add <name> <id>…` | start a shipment, or put tickets into one: tickets that are tested, accepted and merged together. The name is the `ships-with` field on each of them, so a ticket is in one shipment at most (exit 3 names the other) and two clones adding lose nothing. A shipment that exists is refused by `create` (exit 3), one that does not by `add` (exit 5). `jaira set <id> ships-with=` writes it too |
| `jaira ship branch <name> [--base <remote>/<branch>]` | write the one branch a shipment's pull request is opened from: each member's branch merged into `jaira-ship-<name>` with a merge commit, no squash, nothing checked out. A member's branch is the local one named after it or holding its commits, else the same on `origin`; no other remote is read, and two candidates are refused, not guessed. Where one branch holds all members, that name is printed and nothing written. Where the base holds the work already it names the base (`arrived` in `--json`); a `jaira-ship-<name>` copy on `origin` that is ahead is taken. Exit 3 `ship_conflict` names the two tickets and the files; exit 3 `ship_missing` names the commits of members the result would lack, on whichever local or remote branch they sit. `--json`: `branch`, `merged`, `from` (branch per handle), `without` (members with no commit) |
| `jaira ship test <name> [--base <remote>/<branch>] [--find]` | run the full suite once over exactly the commit `ship branch` writes, in a fresh checkout that is removed again. Off unless the base branch holds `.jaira/ship-tests` (below; exit 3 `ship_tests_off`). Green, it notes `whole suite: green at <commit>` on the tickets, and a second run for the same code (the board's `.jaira/` aside) starts nothing; this clone also keeps the commit under `refs/jaira-green/`, which holds where every ticket is filed already. A ticket is finished when it waits for acceptance or is done, with no open question; while one is not, the others wait (exit 3 `ship_waiting`) until the wait is over, counted from the last change of the longest finished one, then the unfinished ones leave the shipment with those `blocked-by` them. Red: exit 3 `ship_red`, nothing taken out; take the ticket of the failed test out with `ship rm`, or pass `--find`, which halves the shipment until the ticket is found, takes it out with those blocked by it, and says what is left to do; run it again for the rest. `--find` needs git 2.40; tickets one commit names together leave together; where it is red without any ticket's commit too, no ticket is blamed (`ship_base_red`); a filed ticket is named and not taken out; a suite that does not start or is ended by a signal or the memory limit is `ship_suite_failed` and blames none either. A flaky test can blame a ticket that did nothing. Start it as `jaira queue run --as suite -- jaira ship test <name>`. `--json`: `name`, `branch`, `green`, `ran`, `left` |
| `jaira ship accept <name> [--yes]` | name every open ticket with its title and the review's open notes; `--yes` then moves each into its board's last lane through `jaira move`'s own gates, asked for all first, so an agent cannot accept what a person alone may and a person at a terminal needs no `--force`; run it on the shipment's branch, where the commits are. Exit 3 `not_waiting`, nothing moved, when one does not wait to be accepted |
| `jaira ship rm <name> <id>…` | take tickets out; a member that is `blocked-by` one of them, directly or through another, is taken out too, and said. `--json`: `name`, `removed`, `needed_them` |
| `jaira ship`, `ls`, `show <name>` | the shipments and how many of each are done (`2 of 3 done`); `show` lists the tickets. A filed ticket counts as done, a rejected one not at all. The board, `jaira show` and the web page show it on the ticket, `jaira list` marks the row `[ships <name> 2/3]`, `--json` rows and `show` carry `ships_with` and `shipment`. `jaira hunt <id>` of a member lists the change of all open members, and `jaira note` writes a bug hunt note on each of them |
| `jaira milestone create <name> [id...] [--goal <text>] [--after <a,b>]` | start a milestone — the set of tickets that belong to one round of work — as `.jaira/milestones/<name>-<ID>.md` — a random six-character ID (upper case, digits and letters, at least one letter) after the last dash is what the milestone *is*, the name is its label — and on `refs/jaira/milestones/<ID>`, with any tickets named put into it. The colour is picked at random from the ones no other milestone uses; `--color <1-255>` overrides it (0 is "no colour" and is refused). Names are lowercase-kebab like tags, because the name is part of the file name. A name a milestone on the board has is refused (exit 3); a filed milestone, or one a teammate made that you have not fetched yet, does not hold its name — the IDs tell them apart, and a double is shown as `<name>-<ID>`. `--goal` writes a one-line goal; `--after a,b` puts it on the roadmap (`L` on the board) under those milestones — each a name, an ID or a `<name>-<ID>`, stored as the ID — the first deciding its swimlane, and `--after ""` makes it the top of a swimlane of its own. An unknown predecessor is refused (exit 5), an arrow that closes a loop too (exit 3, the loop named) |
| `jaira milestone add <milestone> <id>…` | put tickets into a milestone — every id in one write of one file, which is the point: grouping twenty tickets is one edit, not twenty ticket files each travelling on its own ref. A ticket already in it is left where it is rather than moved to the end |
| `jaira milestone rm <milestone> <id>…` | take tickets out of a milestone, in one write, leaving every other line where it was. **The milestone itself stays standing**, even when its last ticket leaves: it goes away on command and never on its own, or a milestone you just created would vanish the moment you took a ticket back out. `jaira logbook <name>` is the command that takes it off the board |
| `jaira milestone set <milestone> [--goal <text>] [--after <a,b>] [--no-roadmap]` | rewrite the `goal:` and `after:` lines of the milestone's file and nothing else. `--goal ""` removes the goal; `--after` places it on the roadmap (`""` = top of its own swimlane); `--no-roadmap` takes it out again and hangs what came after it on what came before it, as `x` on the roadmap does. At least one flag; `--after` and `--no-roadmap` exclude each other (exit 2). Unknown predecessor exit 5, a loop exit 3, a filed milestone exit 3 |
| `jaira milestone rename <old> <new>` | give a milestone a new name: the file becomes `.jaira/milestones/<new>-<ID>.md` and nothing else changes — its ref, its ID, its tickets, its place on the roadmap and the `after:` lines of the milestones that follow it (they name the ID) stay as they are, so it is one write on one ref. A clone that has the milestone gets the file under its new name on its next `jaira fetch` (listed there as `old → new`, `--json`: `milestones_renamed`). A name a milestone on the board has is refused (exit 3); an old name not on the board exits 5, a filed one 3. On the roadmap, `e` does the same through its name field |
| `jaira milestone assign <milestone> <person>` | set the assignee of every open ticket in the milestone to the person, in one command, through the same write as `jaira set <id> assignee=`. A done ticket and one already with that person are left alone; no ticket needs a file here. The person's next fetch shows the whole milestone as one row in `jaira inbox` |
| `jaira milestone ls` | this board's milestones: colour swatch, colour number and how many tickets each holds (`--json`: `milestones`, `count`, `dir`; each milestone carries its `id`, `goal` when it has one, and `after` — IDs, possibly `[]` — only when it is placed on the roadmap). A milestone shows by name; two with one name show as `<name>-<ID>`. **Read it before creating one**, for the reason `jaira tags` is read before tagging — "q4" and "quarter-four" are two names for one round of work and each filters to half of it |
| `jaira epic create <name> [id...]` | start an epic — one feature described for a person, with the tickets that make it up — on its own ref `refs/jaira/epics/<name>`, **and nowhere else**: there is no file in the working tree, it reaches everybody on their next fetch, and `git show refs/jaira/epics/<name>:<name>.md` reads it by hand. `--title` (default: the name) and `--description` (one line). Names are lowercase-kebab like tags. Needs a repository with a remote (exit 3, `no_refs`, without one); an existing name is refused (exit 3, `epic_exists`). Not a ticket (no DoD, no lane, no agent) and not a milestone (a round of work; an epic is a feature, and what is unfinished stays in it) |
| `jaira epic add <name> <id>…` | put tickets into an epic — one line per ticket, in one write of **the epic's ref only**: the tickets themselves are not touched, so sorting work never collides with an agent working it. Two clones adding at once both land: a lost race is merged line by line and sent again. Unknown epic: exit 5, `no_such_epic` |
| `jaira epic rm <name> <id>…` | take tickets out of an epic, in one write, leaving every other line where it was; the epic stays standing when emptied |
| `jaira epic ls` | every epic with **done X of Y**: Y is the member tickets plus every ticket that follows on from one of them (`follows:` or `parent:`, any number of steps down), X those in a terminal lane or filed in the logbook (`--json`: `epics`, each with `done`, `total`, `tickets`). `--unassigned` lists instead the open tickets in no epic, neither by a line nor by following on from a member (`--json`: `unassigned`, `count`) |
| `jaira epic show <name>` | one epic: title, description, done X of Y, and every ticket counted, follow-ups marked as such (`--json`: as one entry of `ls`) |
| `jaira road create <name> [milestone…] [--title <t>] [--description <d>]` | start a road — a swimlane of the Milestone Roadmap, with its title and one line on what it is for — on its own ref `refs/jaira/roads/<name>`, **and nowhere else**, like an epic. The name is lowercase-kebab; `--title` is what the roadmap shows (the name when left out). Milestones named after it are listed in it, each by name, ID or `<name>-<ID>`. A milestone does not record its road: one placed after a listed milestone is drawn in its lane with nothing written. A milestone another road lists is refused (exit 3, naming that road) and nothing is written. Needs a remote (exit 3, `no_refs`, without one) |
| `jaira road add <name> <milestone>…` | list milestones in a road, one line each, in one write of its ref. A milestone the road already lists stays where it is; one another road lists is refused (exit 3) |
| `jaira road rm <name> <milestone>…` | take milestones out of a road, leaving every other line where it was. The milestones themselves are not touched |
| `jaira road set <name> [--title <t>] [--description <d>]` | rename the road or change what it says, in one write of its ref. The milestones it lists stay. A blank title is the name again |
| `jaira road ls` | every road, oldest first, with the milestones it lists (`--json`: `roads`, each with `name`, `title`, `description`, `created_at` and `milestones`, which carry `id` and `name`) |
| `jaira dod <id> <n> --doing\|--done\|--todo\|--superseded` | mark a checklist item; `[-]` superseded is retired, not achieved — it stops blocking completion and never reports as done |
| `jaira dod <id> <n> --text "…"` | reword one item; a ticked criterion is unticked and its proof moved to a note (`--keep` for a typo; `--todo` removes the proof too) |
| `jaira dod <id> --add "…"` | append checklist items; repeat for several |
| `jaira dod <id> --plan …` | address the Plan checklist instead of the definition of done |
| `jaira dod <id> --option <name>` | turn an optional step on for this ticket (`--todo` turns it off) |
| `jaira move <id> --to <lane>` | move lanes, applying the gates; `--what`, `--why`, `--resolves`, `--commits` (an override — the commits requirement is normally satisfied by jaira's own git-derived list; pass this only to force a specific set), `--question` (entering the human lane), `--reason` (entering the blocked lane), `--from-lane` (validate piped lane output), `--force`, `--dry-run` (run the gates and report, writing nothing — same exit code the real move would return) |
| `jaira hunt <id>` | which reading of a change is due for a bug hunter (`first`, `fix`, `closing`, `blocker`, `limit`, `commit`, `missing`, `nothing`), with its files, commits and the blocker rule, and nothing the ticket says about itself |
| `jaira note <id> "…"` | record progress a later session would otherwise rediscover |
| `jaira receipt <id> <result>` | record that this round's side effect of a `receipt: required` lane happened (a message id, an upload url); refused when the lane does not require one or this round already has one, and the lane does not let the ticket leave without it |
| `jaira claim <id>` | take a 30-minute lease so two sessions do not collide; taking over a lease that has expired is allowed and is reported, on stderr and as `took_over` in `--json`. The assignee stays: a ticket that belongs to somebody else is reported the same way, as `assigned_to`, and `jaira take <id>` takes it over |
| `jaira archive <id>` | take a ticket off the board (nothing is deleted); stamps derived commits first, best-effort |
| `jaira logbook [id]` | take a terminal-lane ticket off the board into `.jaira/logbook/<initials>-<yyyymmdd>/`, stamping its derived commits first; with no argument, lists what went into the logbook in the last `logbook-days` days (`~/.jaira/settings.json`, 28 when unset — the same window the board shows below its terminal lane), read off each folder's date, and says how many older entries it left out and which setting cut them — `--since` sets the window for one listing and wins over the setting (`4w`, `10d`, in weeks or days), `--since 0` and `logbook-days 0` list everything, and `--json` carries `hidden` and `since` beside `logbook` and `count`. `--since` with an id or `--all` is a usage error. Exit codes: 3 if the ticket has not reached the terminal lane, 5 for an unknown id, 2 for too many arguments |
| `jaira logbook <milestone>` | the same for a milestone given by name, ID or `<name>-<ID>` (a ticket handle is tried first) — `--all` sweeps the terminal lane and never takes a group with it. The file moves into `.jaira/logbook/<initials>-<yyyymmdd>/milestones/`, `jaira milestone ls` stops naming it, no card carries its colour and the board's `M` filter forgets it. Refused (exit 3) while any ticket in it is short of the terminal lane. **Its ref is not taken down**: it stays up carrying `status: filed` — that line, not the file's whereabouts, is what keeps a milestone off a board — so a clone that already has the file gets it marked on its next `jaira fetch` and stops showing the group |
| `jaira reject <id> --why <text>` | write `rejected-kind`/`-why`/`-by`/`-at` onto a ticket and archive it, so the archive says why it was not done. A ticket with no file here — it lives only on its ref — is rejected on the ref instead: reject fetches first (a stale local copy is fine), writes the rejection there and leaves no file in the checkout; it leaves every board after the next fetch, and `jaira pull <id>` in a checkout without its file brings it back with the rejection taken off; the rejection takes the assignee off (stderr names who had it), a checkout that did pull it finds its file behind the ref, and any ticket carrying `rejected-kind` is off the board and `jaira list`, file or not (`show` still finds it) (exit 3 `race` when the ref moved meanwhile, `already_rejected`, `filed_away`; exit 1 when the remote cannot be reached; exit 5 when nothing anywhere has that id). `--kind wontfix` (default) or `obsolete`; `--duplicate-of <id>` sets `duplicate`, writes `rejected-duplicate-of` and relates the original, adding `rejected-linked: true` when that `related` link is new (exit 5 if unknown). A person's decision: without `--force` it refuses with exit 3 and names the human lane with `--question` as an agent's way. On the board, `R` rejects with a one-line reason. `jaira restore` takes the rejection off again, and with it the `related` link `--duplicate-of` made — only where `rejected-linked` is set, so a link that was there before stays |
| `jaira restore <file>` | put an archived or logged ticket back, or a filed milestone — a file found under `logbook/<folder>/milestones/` goes back to `.jaira/milestones/` — under the file name it had, `<name>-<ID>.md`; a `<name>.md` from before IDs comes back as `<name>-<ID>.md` with the ID computed from its name — with its ticket list and colour intact, and its ref is unmarked in the same breath so the other clones stop hiding it. If the mark cannot be taken off, the restore fails (exit 1) instead of reporting a milestone the board cannot show |
| `jaira delete <id>` | remove a ticket's file for good; asks for the handle typed back, `--force` skips it. Refused while another ticket still points at it. Works without a file here too; the state it removes is the one `jaira show` prints. Archive is almost always what you want |
| `jaira resolve <id>` | settle the fields a merge could not |
| `jaira share` | publish the board; names any rule it did not write that still ignores `.jaira/` (asked of `git check-ignore`); `--undo` makes it private again, in this clone's `.git/info/exclude` only — teammates run `jaira update` after pulling, and copy `.jaira/lanes/` away before it, because a pull deletes the files the commit takes out of git. The lane files in `.jaira/lanes/` are published with the board, and share says so before you commit; those git does not take, for a rule of yours or another reason, are named (`--json`: `lanes`, `lanes_left_out`). On a board shared with 0.7.0 or older it takes `/.jaira/lanes/` out of `.gitignore` (`lanes_ignore_removed`) — run it in the clone whose lanes the team should have, because a teammate's own lane files are replaced by them on the next pull. It adds `/.jaira/milestones/` to `.gitignore` (`--json`: `milestones_ignored`; taken out again by `--undo`, `milestones_ignore_removed`): milestone files travel on their refs and never in a commit |
| `jaira fetch` | fetch `refs/jaira/*` from the board's remote — the tickets under `refs/jaira/tickets/*`, the milestones under `refs/jaira/milestones/*` — and report what they say. The first jaira command in a clone fetches them by itself, once and for at most 30 seconds; while no fetch has worked there, every command says on stderr that tickets may be missing (`--json`: `"warning": "not_fetched"`), and so do the board and the launcher. It sends first: a write any worktree of the repository could not send goes out here, and a ticket file whose write was refused because somebody else wrote first takes their version, so the repeated command adds to it. The board's own background fetch does the same for milestones, so the board shows them without this command, and names what changed on its status line. A milestone whose file is new or newer is written to `.jaira/milestones/` — except one with a write you have not sent yet, which keeps your file and goes out on the next send (if a teammate's write landed first, your edit is merged into theirs at that send and goes out again: a field you both changed keeps theirs, yours is written into the file as a comment, and a rename of yours is kept unless they renamed it too); a ref is named after the milestone's ID and carries the file under its current name, a name that not every platform can hold is replaced here by its readable part plus the ID, so a rename arrives as the same ref with another file name and the old file with that ID is removed (the one thing a fetch deletes; a file with another ID is another milestone and stays). Files and refs from before IDs are moved to ID names once — usually silently by the automatic background fetch, and told (`--json`: `milestones_migrated`) only by a foreground `jaira fetch` or a milestone command that writes (`jaira milestone ls` moves nothing); the ID is computed from the old name, so every clone agrees. The command that moves them fetches first when the remote is reachable. The old name refs stay on the remote, and what a 0.4.x build writes to one later, or to an old `<name>.md`, is merged into the ID milestone on a fetch: tickets added or removed, and any field only it changed, are taken; a field changed on both sides keeps this side and the 0.4.x value is reported on stderr, in the fetch report and in `--json` as `milestones_conflicts`, and written into the file as a comment. One somebody filed is reported apart: a file you have is marked `status: filed`, so the group leaves your board too, and one you never had is not written. One somebody renamed is listed as `old → new` (`--json`: `milestones_renamed`). A milestone file named after its ID that has no ref and no write waiting — made before the board had a remote — is queued for its ref once the fetch reached the remote, and listed as now queued (`--json`: `milestones_published`). A milestone file you edited by hand and have not sent with a milestone command yet is replaced by its ref on the next fetch (the files are not in git, so the edit is gone): run a milestone command, or `jaira fetch` first and then edit — a known limit. A milestone command brings a file that matches an earlier state of its ref up to the ref first, so take back a ticket you just added with `jaira milestone rm`, not by deleting its line by hand. A ticket newly assigned to you raises a desktop notification unless `"notify-off": true` is in `~/.jaira/settings.json`; `--quiet` skips it |
| `jaira pull <id>` | take over a ticket that lives on its ref and write it here as a file: you are recorded as its assignee on the ref first, and only then is the file put in `.jaira/tickets/`, so losing the race leaves you with no file rather than with somebody else's ticket. Refused when somebody else already pulled it — the message names them, `--steal` takes it anyway — or when another clone landed first in the same instant: re-read and decide. Pulling a ticket you already have is a no-op, unless the file here is older than its ref; then it is brought up to the ref. The one command that needs the network When the ticket was handed over with a branch, that branch is checked out in a worktree beside this one, unless a worktree already has it; a local branch of that name that is behind the remote is fast-forwarded first, and one that has diverged makes no worktree and is reported as such. A plain pull makes no worktree for a ticket without a handover. |
| `jaira export [id...]` | write the file of a ticket from its ref into `.jaira/tickets/` and stage it, for a commit that carries code; without an id, the ticket the branch is named after and every ticket whose file is staged. The git hooks `jaira claim`, `pull`, `take` and `share` install run it at every commit with code, so by hand it is needed for a second ticket on the branch, or where the project has a `pre-commit` hook of its own. What only the file held is kept in the outbox's `refused` folder and named on stderr. Refused for a ticket that is filed away, rejected or on no ref, and on a private board |
| `jaira release <id>` | the other half of `pull`: take your name off the ticket's ref as its assignee and remove the file from here — ref first, file second, so a failure leaves it still yours. Nothing is lost: the ref carries the ticket and committed work stays in the history. A ticket that is not yours is refused, naming who has it; `--force` releases it anyway. A ticket with no ref is put on one first, which is how a ticket created while the board had no usable remote gets back where it belongs |
| `jaira snapshot` | write every ticket that is on a ref into the snapshot branch — under `board/`, with git plumbing, never checked out — as the backup for whoever clones for the first time and has no refs; then remove the refs of tickets filed away (logbook or archive) in one of the `landing-branches` from `~/.jaira/settings.json` (globs allowed). With no landing branch resolvable nothing is removed. `--drop <id>` removes one ticket's ref without waiting for it to land. Normally nobody runs it: it runs in the background when the last snapshot is older than three days |
| `jaira projects add <path>` | register a board; `--scan` searches two levels down |
| `jaira lanes use <id>` | copy a lane's catalogue or shipped version onto this board; `--force` overwrites the board's copy (how a lane is reset to the shipped one). Like `add`, `remove` and `move`, it regenerates the agent block, since changing the pipeline is when the note stops being true |
| `jaira lanes diff <id>` | what jaira changed in a lane since the version this board's copy was made from, as a patch without your own edits; `--board <name>` for a named board's lane. The patch is also kept in a file outside the repository, and the `git apply` command that takes it over from there is printed on stderr; where that file cannot be written, a warning replaces the command, `patch_file` is empty and the exit stays 0. Writes no lane; nothing newer: no patch, a line on stderr. `--json`: `lane`, `board`, `path`, `newer`, `diff`, `patch_file` |
| `jaira lanes add <id>` | add a built-in or catalogue lane to this board, placed where its `after:` chain points — followed through lanes this board has not installed, so the success line names the neighbour it landed after. A board is its lane directory — the lane's file is written there, and that is what puts it on the board |
| `jaira lanes remove <id>` | remove a lane from this project's board (it stays in the catalogue); refused, naming them, if any ticket sits in it, or if two files hold the lane |
| `jaira lanes move <id> --left\|--right` | shift a lane one column in this project's order, swapping it with its neighbour |
| `jaira lanes publish <id>` | copy a lane into `.jaira/shared/<you>/` for teammates; `--force` |
| `jaira lanes adopt <path>` | copy a teammate's shared lane (the path `lanes shared` prints) into your catalogue; `--force` |
| `jaira lanes default` | show or set which lanes and options a new board starts with; `--lanes`, `--options`, `--clear` |
| `jaira lanes market` | list the lanes published in the jaira repository's `lanes/` directory on GitHub — id, name, description, fetched and parsed. Needs the network; says so otherwise. `JAIRA_MARKET_API` points it elsewhere (https, or loopback http for tests) and is named in the output when set; a set address that is not used is named on stderr with the reason |
| `jaira lanes market adopt <id>` | download a marketplace lane into your catalogue under its own id; `--force` overwrites. Then `jaira lanes add <id>` puts it on a board. Exit 2 for an unknown id, naming what exists |

**`.jaira/ship-tests`** turns `jaira ship test` on, committed in the base branch (on a board not shared yet, `jaira share` first); without it a shipment is tested as before. It is read as the base holds it, so a branch cannot name its own suite. One line is the command of the full suite, started directly and not through a shell (put a line for a shell, or an install step, into a script); an optional `wait 30m` line is how long a finished ticket waits for the others:

```
# full suite of a shipment
wait 30m
sh scripts/all-tests.sh
```

Where the file is in the base, `jaira roles pr-gate --merge` and `--land` also refuse (`ship_untested`) a branch with a ticket of a shipment whose suite has not run green over the checked-out code.

## Agent plumbing

| Command | What it does |
|---|---|
| `jaira tasks` | emit the board as a task list an agent can adopt |
| `jaira sync-tasks` | mirror an agent's task list into the backlog |
| `jaira checkpoint` | record what this session is working on |
| `jaira merge-driver` | called by git; not run by hand |
| `jaira json get <path>` | read one JSON document from stdin and print the value at `<path>`: keys joined by dots, a number for an array element (`result.pane.pane_id`, `items.0`). A string prints without quotes, null prints nothing, anything else prints as compact JSON. A path that is not there, or input that is no JSON, exits 5, unless `--default <v>` names what to print instead. For shell scripts that cannot count on `jq` or `python3` |
| `jaira hook print` | print a Claude Code Stop-hook snippet for `~/.claude/settings.json` that refuses to end a session while an agentic lane still has work waiting. Opt-in: nothing is installed, and the hook lets the session end when it cannot read a board |
| `jaira guide` | the rules for working this board and what each lane is for — what the short jaira section in AGENTS.md and CLAUDE.md leaves out; `--board <name>`, `--json` (`guide`) |
| `jaira roles list` | the agent role prompts built into this binary — a teamlead, a dispatcher who carries one ticket lane by lane, and the agents they hand lanes to — and which one a teamlead starts for a whole ticket: `"dispatch"` in `~/.jaira/settings.json`, `worker` (the default, jaira-worker, one agent through every lane) or `lanes` (jaira-dispatcher, one new agent per lane). Also the model the cockpit's chats start on. `--json`: `roles`, `dispatch`, `dispatch_role`, `chat_model`, `chat_model_source`, `worker_model` and its like ("Which model the agents start on" below), `tests`, `tests_rule`, `tests_source` (see below), `workers`, and more (`--help`). `workers` is the limit `"max-workers"` in `~/.jaira/settings.json` sets: how many tickets may have an agent open on this machine at once, over all repositories (`max`, 0 without a limit; `refused`, what is wrong with the entry; `dir`). Tabs opened before the limit was set count too, in every repository a worker was started in with this version. At the limit `spawn.sh` starts nothing, exits 3 and names who holds the places; `run-lane.sh` exits 6 |
| `jaira roles forge` | which forge `origin` is on, `github` or `gitlab`, and the address `gh` or `glab` is given for it; `git config jaira.forge` wins, a host alias of `~/.ssh/config` is looked up with `ssh -G`; `--default <forge>` answers where neither names one, else exit 3. `reap.sh`, `land.sh`, the cockpit and `jaira-role-pr` all ask it |
| `jaira roles tests [all\|affected\|ci]` | show or set which tests the lanes of this board run (`.jaira/tests`, see below); `--limit 10m` with `ci`: how long the tests of one package may take here. `--json`: `tests`, `tests_set`, `tests_rule`, `tests_source` |
| `jaira roles install --project\|--global\|--into <dir>` | write every role as `<skills>/<role-id>/SKILL.md`, with any files it ships beside its prompt, and the jaira-cockpit mod as `<skills>/jaira-cockpit/`: `--project` into `.claude/skills` in this repository, `--global` into `~/.claude/skills`, `--into` a skills directory of your choice. A file you have edited is left as it is and reported, and the command exits 3; `--force` replaces it. A file identical to the built-in one is reported unchanged |

### Which tests the lanes run

`.jaira/tests` holds one line, committed and shared with the board:

- `all`, the default without the file: the whole suite in the first round of the
  testing lane, and after a fix the tests of what changed.
- `affected`: only the tests that cover what a ticket changes, in every round,
  and the commands `.jaira/tests-always` names, one per line: quick checks over
  the whole repository, such as a linter or a scan of the sources. The whole
  suite runs once, over the last state of the branch or of a stack's top branch,
  before a person accepts the last ticket on it; `jaira-role-pr` or the teamlead
  runs it. Until that run or
  CI is green nothing counts as finished, and a definition-of-done item that asks
  for the whole suite stays open.
- `ci`: the tests of `affected`, but the whole suite runs only in the CI of the
  pull request; no lane and no role starts it or waits for it. A package that
  alone takes longer than 5 minutes is left to the CI too; `ci 10m` sets another
  time. A definition-of-done item that asks for the whole suite is ticked with
  the proof `whole suite: runs in CI`. What holds it is the merge: `jaira roles
  pr-gate --merge <base>`, and `land.sh` with it, refuse until the CI is green
  for the commit checked out, and name the red jobs and tests (reasons `ci_red`,
  `ci_running`, `ci_none`, `ci_other_commit`, `ci_no_pull_request`). A merge a
  person clicks on GitHub or GitLab is theirs: only branch protection there holds it.

`ci` needs a CI that tests every pull request to the default branch: on GitHub a
workflow in `.github/workflows` on `pull_request` (not `pull_request_target`, not
one limited by `paths` or to other branches), on GitLab a `.gitlab-ci.yml`.
Whether that CI really holds the tests jaira cannot tell. A host of your own is
named with `git config jaira.forge github|gitlab`. Without a CI, on another
forge, or where `.jaira/pr` says `none`, `affected` applies; `tests_source` and
`jaira validate` say so. Only a merge is still
held on a forge jaira cannot name when the base says `ci` and has a CI file
(reason `no_forge`). A jaira older than this mode reads `ci` as `all`.

`jaira roles tests <mode>` sets it, and so does `S` on the board, then "Tests in
the lanes". `jaira show <id>
--for-lane <lane> --json` and `jaira roles list --json` carry it as `tests`, the
rule in words as `tests_rule`, and where it came from as `tests_source`. Any other
value counts as `all`; `tests_source` names it, and `jaira validate` warns.

### The short path for a small fix

`jaira create <title> --short-path bugfix --short-path-why "<why the risk is
acceptable>"`, or `jaira set <id> short-path=bugfix short-path-why="..."`, lets
one ticket go past lanes a small fix does not pay for. Without a reason both
refuse (exit 2, `bad_short_path`).

Which lanes that are is in the board's lane files, under `bugfix-skips`:

- `bugfix-skips: lane`: the whole lane. Brainstorm, pre-process, critique and
  optimize as shipped.
- `bugfix-skips: hunt-verdict`, or a list: only these of the lane's outputs.
  Testing as shipped: the tests run, the bug hunt does not.

It does not work on the lane that does the work, a fresh one, a person's or the
terminal one: it is ignored there with a warning. A board whose lane files do not
have the key has no short path (exit 3, `no_short_path`) and runs as before;
`jaira update --lanes` brings it.

What stays: `red-test`, the test and how it failed without the change, owed before
the review (`needs_red_test`); the review by a fresh agent, which cannot be jumped
(`short_path_jump`); the definition of done; sign-off.

`jaira show <id> --json` and `--for-lane` carry `short_path`, `short_path_why`,
`red_test` and `not_checked`, the list of what nobody checks. The board, `jaira web`, the cockpit and sign-off
show the same; a bug hunt left out is no fault there.

`.jaira/bugfix` says what fits, one rule per line, committed with the board:

```
max-lines: 100
never: core/ticket/
never: lock_*.go
generated: api/client.ts
```

- `max-lines`: lines added plus removed over the ticket's commits and the files not
  committed, without tests and generated files. 100 without the file.
- `never`: a path that always takes the full path. With a slash inside it counts from
  the repository root, without one at any depth, a folder with all that is in it; `*`,
  `**` and `?` are the only wildcards (`?` also stands for a space or a bracket). One path a line. This file and the lane files count as named.
- `generated`: a path whose lines do not count, beside lock files and `dist/`.

A line nobody can read refuses the move, and `jaira validate` names it
(`bad_bugfix_rules`).

Every move past the work lane measures the change, so run it where the ticket's code
is. Where a branch is named after the ticket (`feat/a3k9qp`) it is refused on any other,
on one that lacks commits of another branch so named (a fetched copy that is ahead), and
where there is no change at all. Work on a branch without the ticket's name cannot be
seen from another checkout. One that does not fit puts the
ticket in the first lane it would have gone past, whatever lane was asked for, and
takes it off the short path; a review that sends the work back with a blocker takes
it off as well. The reason is a note on the ticket (`full path: ...`), on stderr,
and `left_short_path` under `--json`. `jaira set <id> short-path=` takes a ticket
off by hand. One that already went past a lane it left out is refused (exit 3,
`short_path_walked`), and so is a change of its board: move it back before that lane
first.

### Which model the agents start on

`.jaira/models` names a model, and an effort if wanted, per kind of agent, one
line each, committed and shared with the board:

```
# trial until January
worker sonnet high
strong opus
```

| Kind | Who starts on it |
|---|---|
| `orchestrator` | the teamlead; its session is started by a person, so the role only says when it runs on another model |
| `worker` | the session that carries a ticket through its lanes, and the dispatcher |
| `strong` | the lanes of tier strong, the review among them, each in an agent of its own |
| `cheap` | the lanes of tier cheap; without an entry the `worker` entry of the same place applies |

A lane whose `model-tier` is neither `strong` nor `cheap` has no model here.

The model is an alias (`sonnet`, `haiku`, `opus`) or a full id, the effort one of
`low`, `medium`, `high`, `xhigh`, `max`. An entry goes before the same one under
`"models"` in `~/.jaira/settings.json` (`{"worker": "sonnet high"}`) and counts
whole: one without an effort does not take the other's. With neither, an agent
starts on the account default. The file is read in the ticket's own worktree, like
every board file: commit it before starting a worker, and a branch made earlier
has it only once it is merged in.

`S` on the board shows for each kind what applies and where it comes from; `enter`
steps the project's entry, `m` this machine's.

A worker hands a lane to a new agent only when the lane names a model and it is not
the one the worker runs on. The effort does not count: a new agent reads the whole
ticket again, which costs more than another effort gains. So `worker sonnet` alone
is one agent for every lane but the review, and the review starts on the account
default.

**A ticket's own model.** `jaira create --model "sonnet high"`, or later
`jaira set <id> model=haiku` (`model=` takes it off), writes `model` onto the
ticket: a model and an optional effort, in the words of `.jaira/models`;
anything else is refused (exit 2, `bad_model`), and `jaira validate` warns of
one written by hand, which no agent is started on. It goes before
`.jaira/models` and `settings.json` for the worker or dispatcher of that ticket
and for its cheap lanes, through every way of starting one: `spawn.sh`, `jaira
worker start` and `continue`, and a give-back. The strong lanes, the review
among them, and the teamlead keep what the board names; where it names no `strong`
model, the strong lanes a worker works itself run on the ticket's. Several tickets given
to one worker take the first one's. A worker that already runs keeps its model.
`jaira show <id>` says it in a `model` line; `show --json` carries `model` (the
ticket's own), `worker_model`, `worker_effort` and `worker_model_source` (what
its worker starts on); `list --json` carries `model`.

`jaira show <id> --for-lane <lane> --json` carries `model`, `effort` and
`model_source`; `jaira roles list --json` carries `<kind>_model`, `<kind>_effort`
and `<kind>_model_source` for all four. A line that names no kind or no model is
ignored, an effort that is none is dropped, and `jaira validate` warns of both
(`bad_models`), in either place, as the settings screen does, and of a
`settings.json` that does not parse. Which model worked a lane is on the ticket as the note
`worked: <lane> on <model> <effort> (by jaira move)`, left by `jaira move
--executed-by` on the way out of an agent's lane.

### New tickets

A board says which of its lanes new tickets may be created in, and what a
ticket needs there from the start besides its title. Without a word from the
board that is `ideas`, which needs the context, and `backlog`, which needs
nothing more; a board with neither takes them in its first lane. Every other
lane refuses a new ticket, and no flag overrides that.

`S` on the board, then "New tickets", edits it: `enter` switches a lane on or
off, `g` `c` `a` switch goal, context and assignee. It is the file `new-tickets` beside the board's `order`
(`.jaira/lanes/new-tickets`, `.jaira/boards/<name>/lanes/new-tickets`), one lane
per line:

```
ideas: context
backlog
```

A file naming none of the board's lanes counts as absent.

## Keys

Board:

```
← →       lane            enter   open ticket      n   new ticket
j k ↓ ↑   card            /       filter (key:value narrows to one field:
                                  id title goal context assignee user lane tag body;
                                  spaces combine, a comma means or, "quotes" keep words together)
g G       first / last    m       move ticket      ?   help
v         compact view    x       archive          r   reload
z         hide empty lanes        q   quit
u         only some people's tickets (space ticks, enter applies)
l         every ticket linked to the selected one (l or esc closes it)
L         Milestone Roadmap: bubbles filled by done/total, arrows for what comes after what
S         settings: lanes, the default board, days of logbook shown, folding empty lanes
```

`q` goes one page back, on every page, to the same place `esc` goes. The board
is the top page: there `q` goes back to the launcher, or quits jaira when it
was started without one (`jaira board`), and `esc` clears the filter. The
compact view is the board seen another way, so `q` and `esc` both leave it the
way `q` leaves the board. In a text field `q` is a letter, and `esc` is the way
back.

The terminal lane ends with the logbook of the last `logbook-days` days
(`~/.jaira/settings.json`, 28 when unset, `0` hides them), newest first, filled
in teal and marked `⎙ filed <day>`. They are read-only: `enter` opens one, and
every key that would change it answers with the `jaira restore` line instead.
The settings screen (`S`) shows the number and edits it: `enter` on the row,
type the days, `enter` saves.

"Fold empty lanes" on the same screen (`fold-empty-lanes` in
`~/.jaira/settings.json`, off when unset) draws neighbouring lanes without
tickets as one strip: their number on top (`x3`), below it their names, or their
initials where the height is short. The lane holding the cursor stays apart, and
`z` still widens every lane.

On the Milestone Roadmap (`L` on the board):

```
←↑↓→  nearest bubble or [+]       enter  open a bubble; on a [+]: n new, c connect
e     name, goal, predecessors     c      next colour
x     take it off the roadmap     L esc  back to the board
```

In an open milestone: `↑↓` pick a ticket, `enter` opens it, `b` shows the board
filtered to the milestone (`milestone:<name>`, or `milestone:<name>-<ID>` where two share a name), `esc` goes back to the roadmap.
A bubble counts a ticket done when it is in the terminal lane, filed into the
logbook on any day, or archived from the terminal lane — what the link window
calls done. `x` drops the
milestone's `after:` line and hangs what came after it on what came before it.

In an open ticket:

```
e   edit fields (enter newline, ctrl+s save)   a   accept (at a checkpoint)
E   edit body and checklists in $EDITOR        f   follow-up from the review
y   copy the full ticket id                    n   follow-up beside this one
b   open the ticket this one is blocked by     m   move it
jk  next / previous ticket                     tab other pane, in the split
l   every ticket linked to it
↓↑ scroll (ctrl+d/u pages) a ticket taller than the terminal
```

`n` splits the screen: the ticket it follows on the left, the follow-up written
on the right. Nothing is written until `ctrl+s`, which creates it in the default
lane with `follows` set; `esc` discards the draft. `n` again chains from the
ticket just written. The editor keeps `tab` for its fields, so `shift+↓↑` scrolls
the left pane while you type; after saving, `tab` moves between panes. No split
below 80 columns or 20 rows.

A refused move offers `f` to override it and asks again before writing, which is
the TUI's `--force`: any refusal, reported in the output, nothing written to the
ticket.

Lane settings (`S` then lanes): the project's lanes drawn as a small board,
with a `+` column at the far right that opens the catalogue.

```
h l       select a column        x   remove the selected lane from this project
H L       move the selected      enter (on +)   catalogue: choose a lane to add
          lane one column        u   copy the selected lane into this project
tab       switch to teammates'   p   publish it to teammates
          shared lanes           n   write a new lane and open it in $EDITOR
E         edit the selected lane in $EDITOR (a built-in gets an override copy first)
                                  R   pull a drifted lane's catalogue copy in
                                  a   (shared list) adopt a teammate's lane
esc       back
```

Home screen: `enter` open · `a` add a board · `r` refresh · `q` quit.
In the picker: `a` add · `i` create a board here · `s` scan two levels · `space`
toggle a result · `enter` add what is selected.

Compact view: `a`/`d` or `←`/`→` move · `enter` open the step full width ·
`1`-`9` switch project · `v` back to the board · `q`/`esc` leave it as `q`
leaves the board.

In an opened step: `jk` ticket · `gG` first/last · `hl` next/previous lane
(stays in this view) · `enter` open ticket · `q`/`esc`/`v` back to the compact
view.
