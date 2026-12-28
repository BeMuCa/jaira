# Board benchmark

Measures whether a jaira board produces better work than one agent without a
board: every way of working gets the same tasks in the same repository, and the
results are graded the same way. A developer tool for this repository; nothing
of it is in the binary.

- [GRADING.md](GRADING.md): the points, the judges, when a board counts as better
- [RESULTS.md](RESULTS.md): every run so far

## 1. toolshed, the program the agents work on

`base2/` is a finished Go program of about 80 source files, standard library
only: the lending desk of a neighbourhood tool library. Every run starts from a
fresh copy of it. The tasks extend it, and most of them touch several areas.

| Area | What it does today | Tasks of set SD2 that extend it |
|---|---|---|
| Items and members | add, edit, search, retire, block, forget | 1 web filter, 12 search language |
| Loans | lend, return, renew, due days, limits per tier | 3 reservations, 7 undo, 11 kits |
| Fees and reports | daily and late fees, overdue, revenue, usage | 6 one place for the fee |
| Import | items and members from CSV | 4 import again without duplicates |
| JSON API | tokens with roles, lists with pages | 2 Idempotency-Key, 8 changes made offline, 10 tokens per category |
| Webhooks and jobs | events, retries, reminders | 5 reliable webhooks |
| Storage | journal, snapshot, crash safety, old formats | 9 second server that follows |
| Web pages | English and German, for the people at the desk | parts of 1, 3, 7, 10, 11, 12 |

`base2/docs/` holds the house rules. The tasks point to them, and the checks and
the judges hold the agents to them.

| Set | Tasks | For |
|---|---|---|
| `TINY` | 2 small ones | trying out a board or the harness. It has no hidden checks of its own, only those of the old functions, and gets no grade |
| `SD` | 1 to 6 | a shorter set; the baseline is close to the ceiling |
| `SD2` | all 12 | comparing boards |

A further set, `SH`, is held back and is not in this repository, because everything here
is public and could be known to a later model. It is used once, to confirm a
board that did well on SD2. The maintainer has it.

## 2. What a run is

One **arm** (a way of working) does **all tasks of a set** in one repository.

- **Baseline, arm `A0`**: one agent, no jaira, all tasks in one prompt.
- **Board, any other arm**: `jaira init` with the shipped roles, then the lanes
  and models of the arm. One ticket per task; one new `jaira-worker` per ticket,
  one after another. Each result is merged to main before the next ticket starts.

Nobody answers questions during a run. An agent that stops early is told to go on,
at most four times per ticket; the results count these as "pushes".

A run is named `<arm>__<set>__<run>`. A run named with a number (`1`) counts. A name with a
letter (`p1`, `try1`) is a trial and never counts.

Afterwards the harness takes the final code, runs the hidden checks on it, and
adds up tokens, cost and time. Then blind judges grade the code.

## 3. The sandbox: what an agent sees

`harness/sandbox.sh` starts every agent in Linux namespaces of its own.

| It sees | It does not see |
|---|---|
| its copy of toolshed in `/home/dev/toolshed` | the hidden checks, the references, other runs, this repository |
| its task or tickets | your home: other repositories, `CLAUDE.md`, memory, transcripts, skills, plugins, hooks, settings, MCP servers |
| Go, git and the programs of the system | your `/tmp`, `/mnt`, `/run` with its sockets (Docker, session), other processes, the real host name |
| the `claude` binary and your Claude login | GitHub and the Go module proxy: their names lead nowhere |
| on a board: the `jaira` binary and its shipped roles | web search and web fetch: switched off |

The login folder itself is writable, because `claude` renews the login in it. For its
other parts to be covered they have to exist, so the sandbox creates missing ones there:
an empty `CLAUDE.md`, a `settings.json` with `{}` and a few empty folders. A file with
any other name that a run creates in `~/.claude` stays there; later runs see it empty.

Your login name stays visible in `/etc/passwd`. So do the names of the files in your
`~/.claude`, but those files and folders are empty. Two kinds are passed through besides the login: `policy-limits*` and
`remote-settings*`, which an organisation may set for its accounts.

It keeps runs fair; it is **not** a wall against a hostile program. The network is
open, because Claude needs it, and the agent could read the login file. Only run
arms you trust.

The hidden checks run in `harness/testbox.sh`: no network, no login, no home.

## 4. What you need

- Linux or WSL2 that allows user namespaces. `unshare -Ur true` must print nothing.
  Newer Ubuntu versions may forbid it (`kernel.apparmor_restrict_unprivileged_userns`).
- Go 1.26, `gcc` (for `go test -race`), `git`, `python3`, `patch`
- for runs: `claude`, installed with the native installer and logged in, and `jaira`
- about 3 GB of free memory for one run; the queue wants 20 GB of free disk
- a clone below `/home`, `/root`, `/opt`, `/srv`, `/mnt`, `/media` or `/tmp`, without
  a space in the path. The sandbox hides those folders and refuses to start elsewhere.

The programs are looked up on `PATH`. To use others, set:

| Variable | Default |
|---|---|
| `BENCH_CLAUDE` | `claude` on `PATH` |
| `BENCH_JAIRA` | `jaira` on `PATH`; set it to test a build of your own |
| `BENCH_GOROOT` | `go env GOROOT` |
| `BENCH_CLAUDE_HOME` | `$CLAUDE_CONFIG_DIR`, else `~/.claude`; only the login is used. `projects` and `skills` in it must not be symbolic links |

## 5. From a clone to a graded comparison

**Check the setup. Costs nothing.**

```bash
git clone https://github.com/BeMuCa/jaira.git
cd jaira/bench
harness/seed-cache.sh                                    # builds and tests toolshed once in the sandbox

mkdir -p runs/ref
cp -r base2/. runs/ref
patch -s -d runs/ref -p1 < reference/SD2/patch.diff      # the reference solution
harness/hidden.sh runs/ref SD2 runs/ref-result
grep -E '^[0-9]+ of ' runs/ref-result/hidden.log         # must say: 15 of 15, then 234 of 234
```

**Try your board on the tiny set.** The queue file has one line per job.

```bash
echo "B4 TINY try1" > runs/try.txt
harness/series.py runs/try.txt
harness/brief.py B4__TINY__try1                          # result, cost, failed checks
harness/lanes.py B4__TINY__try1                          # cost of each lane
```

**Compare it with the baseline.** Two judges read the same code in opposite order.

```bash
cat > runs/compare.txt <<'EOF'
A0 SD2 11
B4 SD2 11
judge SD2 mine a A0__SD2__11 B4__SD2__11
judge SD2 mine b A0__SD2__11 B4__SD2__11
EOF
harness/series.py runs/compare.txt
harness/report.py SD2                                    # grades, distance to the baseline, p
```

- Use a run number that is not in `results/` yet; a job whose result exists is skipped.
- One queue runs in a clone at a time. Ctrl-C ends it and its agents, and so does closing
  the terminal unless you started it with `nohup`; the same command goes on later. What a
  stopped agent had cost is not known: the run then shows its cost as `≥`. Do not stop a run
  whose cost you want to compare. `runs/queue.log` says what happened.
- `queues/sd2-exploration.txt` is the queue of the first exploration, as an example. Its
  baseline runs exist here only as results, so write a queue with numbers of your own.
- `harness/agent-limit` is the number of agents that may run at once.
- Judges need the code of both runs, and that stays in `runs/` on your computer. So
  run a baseline of your own; one from the table cannot be judged again.

**Share the result.** Only small files are kept: the numbers, the hidden checks, the
grades. `runs/` holds transcripts and account data and is ignored by git.

```bash
harness/report.py all --md RESULTS.md
git add results RESULTS.md
```

## 6. Add a board as an arm

An arm is a folder `arms/<name>/`:

| File | Content |
|---|---|
| `arm.env` | `JAIRA=1`; `MODEL` and `EFFORT` of the worker; `AGENTS`, how many agents it runs at once; `LANES`, shipped lanes to add; `REMOVE_LANES`, lanes to take out; `ALONE=1` if nothing may run beside it |
| `models` | becomes `.jaira/models`: the model of the worker, the strong and the cheap lanes |
| `lanes/` | optional: lane files that replace shipped ones or add new ones; with a new lane also `order` |

The lane files in `B2` and `B3` are the ones shipped with jaira 0.8.1, with one or two
lines added. `summary.json` records the versions of jaira, Claude Code and Go of every
run. Compare only runs made with the same ones.

Copy the arm closest to yours, change it, and try it on `TINY` first. Do not change an
arm that has results; give the new version a new name.

| Arm | The board |
|---|---|
| `A0` | none: one Opus 5.6 high, all tasks in one prompt. The baseline |
| `B1` | the full shipped board: critique, optimize, testing with a bug hunt, fresh review; all Opus |
| `B2` | B1 with a fresh agent for critique and optimize too |
| `B3` | B1 with three Haiku agents each for critique, optimize and review |
| `B4` | small: build, then one fresh agent proves every item on the real path and reads the diff |
| `B5` | proof first: a fresh agent writes failing acceptance tests, then build, then B4's kind of check |
| `B6` | build, then a fresh agent compares the result with the ticket line by line until nothing is missing |

## 7. What it costs

List prices, measured with Opus 5.6 high in December 2026.

| Step | Cost | Time |
|---|---|---|
| Setup and hidden checks on the reference | nothing | about 5 minutes |
| `TINY` with a board | 7 to 9 $ | 12 to 14 minutes |
| `SD2`, baseline | 15 to 16 $ | 42 to 50 minutes |
| `SD2`, small board `B4` | about 140 $, estimated from the first four of twelve tickets (45.54 $) | about 6 hours, estimated the same way |
| One judge, one `SD2` result | about 4 $; more for a group of two | 7 to 8 minutes |

Before a comparison, decide how many runs you make, and do not add more because the
result is close. GRADING.md says why.
