# Worker message eval

Can something cheaper than the teamlead decide which worker message has to wake
it? Measured on 2026-12-22, in this repository (HN9YXE) and in six more
projects (MB7WNH). Nothing was sent or held back: old messages were sorted
again, and only numbers are written here.

## Recommendation

Updated on 2026-12-22 after a second measurement over six more projects
(MB7WNH). It replaces the one from HN9YXE, which rested on this repository alone.

1. **Do not build the foreman (XT42NY).** 11 of 1634 messages in the other
   projects were for it, 0 of 487 here. All 11 were disputed.
2. **Build the filter (W4KK5T) from rules and Haiku, but not on its own.** In
   other projects it held back 14 to 18 of the 395 messages where work waits,
   about 1 in 25. In this repository it was 0 or 1 of 49.
3. **First make `needs you:` mandatory** whenever a worker waits for a person.
   All 86 waiting messages that carried it woke the teamlead. It would have
   caught 12 of the 18 missed in run 1.
4. **Keep the timer and the cockpit display.** They have to catch the rest,
   mostly workers that wait for another ticket.
5. **Do not use laya.** With the rules it misses fewer (10 instead of 18), but
   wakes the teamlead 130 times more for nothing, and it needs 7.5 GB.

## All projects (MB7WNH)

Six more projects have a jaira board and worker messages in old teamlead
sessions. Three boards were left out: their main checkout has no session with
worker messages. Nothing was tuned: same rules, same Haiku prompt, and laya
trained on the same 227 messages of this repository. Opus labelled with the text
Haiku got, which includes the decision on open pull requests.

At most about 500 messages per project: whole tickets in the order of a hash of
the ticket id, until the next ticket would pass 500. Three messages of A were
taken out afterwards: their sender turned out to be a teamlead.

| Project | Messages, all | Tickets, all | Measured | Tickets | Teamlead | Work waits | Foreman | File |
|---|---|---|---|---|---|---|---|---|
| A | 662 | 87 | 497 | 63 | 246 | 159 | 2 | 249 |
| B | 101 | 17 | 101 | 17 | 26 | 18 | 0 | 75 |
| C | 7 | 3 | 7 | 3 | 6 | 5 | 0 | 1 |
| D | 653 | 116 | 495 | 85 | 216 | 109 | 6 | 273 |
| E | 43 | 15 | 43 | 15 | 26 | 13 | 1 | 16 |
| F | 917 | 243 | 491 | 114 | 217 | 91 | 2 | 272 |
| **together** | **2383** | **481** | **1634** | **297** | **737** | **395** | **11** | **886** |

"Work waits" is part of "Teamlead" and defined as in HN9YXE: the message is a
question (320 of the 395), asks a person to do something before the ticket is
finished, or says the worker is stuck. Opus called 186 more teamlead messages
blocked: 177 report a finished ticket, nearly always in signoff, 9 are progress
reports. They are not in this column; the misses among them are named below.

### Result

An abstention or "foreman" wakes the teamlead, as before.

| Way | Missed, of 737 | Missed while work waits, of 395 | Missed questions, of 320 | Needless wakes, of 886 | Abstained | Held back, of 1634 |
|---|---|---|---|---|---|---|
| fixed rules | 74 | 42 | 24 | 173 | 132 | 790 |
| Haiku | 76 | 31 | 13 | 38 | 1 | 930 |
| laya | 29 | 14 | 5 | 224 | 578 | 692 |
| **rules and Haiku, run 1** | **32** | **18** | **6** | **195** | 0 | **725** |
| **rules and Haiku, run 2** | **27** | **14** | **4** | **190** | 0 | **725** |
| rules and laya | 20 | 10 | 3 | 325 | 0 | 581 |

Per project: missed / missed while work waits / needless wakes.

| Project | Rules | Haiku | laya | Rules and Haiku, run 1 |
|---|---|---|---|---|
| A | 33 / 17 / 62 | 29 / 14 / 11 | 15 / 8 / 61 | 15 / 7 / 69 |
| B | 2 / 1 / 8 | 2 / 1 / 2 | 1 / 1 / 10 | 1 / 0 / 10 |
| C | 1 / 0 / 0 | 0 / 0 / 0 | 0 / 0 / 0 | 0 / 0 / 0 |
| D | 19 / 12 / 35 | 19 / 9 / 11 | 6 / 2 / 59 | 9 / 6 / 42 |
| E | 4 / 4 / 5 | 4 / 3 / 2 | 2 / 1 / 9 | 3 / 3 / 6 |
| F | 15 / 8 / 63 | 22 / 4 / 12 | 5 / 2 / 85 | 4 / 2 / 68 |

- Held back per project by rules and Haiku, run 1: 195, 66, 1, 242, 13, 208.
- Run 2 asked Haiku only about the messages the rules hold back; the others
  wake the teamlead anyway.
- Of the 11 foreman messages rules and Haiku held back 2, both in project D.
- All Haiku answers name `claude-haiku-5-5`, called through the alias `haiku`.
- No times are given: the computer was overloaded while this ran.

### Why messages were missed

The 18 of run 1 where work waits, each read. Only 4 of them were clear to Opus;
the other 14 it had marked as disputed.

| Messages | Cause |
|---|---|
| 3 | an answer, a wording or a permission is awaited, but the text only says "waiting for ..." after a progress report |
| 3 | the worker stands still until somebody starts Docker, reported as a status |
| 3 | an OK on a diff or an access link is requested in the middle of a progress report |
| 1 | the worker waits for the commit of another session in the same worktree |
| 4 | the worker waits until another ticket is committed or merged and wants to be told |
| 2 | a commit line for a person to run stands at the end of a report |
| 1 | a link to create a merge request stands in a report that goes on |
| 1 | a server is down; the worker says it is trying again for a while |

Run 2 missed 13 of these 18 and one other: a worker waited for an approved text
from the teamlead and said so only in its last line. The two runs differ on
24 messages.

Of the 186 blocked messages outside that column, run 1 missed 2 and run 2 one of
the same two. Both are progress reports of one ticket in A that end with "waits
for" a person's text or look-through. With them it is 20 of 581 and 15 of 581.

The common cause: "waiting:" means both "waiting for my own review agent" and
"waiting for you". Neither the rules nor Haiku can tell the two apart reliably.

- The rules alone missed 24 more: mostly "I wait for your OK" on a diff, in
  words the rules do not know.
- Haiku alone missed 13 more: mostly a question to a person while the worker
  goes on with something else.
- laya missed 2 that neither of them missed: a wait for a choice, and Docker.

### What else would have caught the 18

- **A mandatory `needs you:` line** when a person has to act or answer: 12 of
  18, and 5 of the 6 questions. The other 6 wait for another ticket (4), another
  session (1) or a server (1).
- **The state of the ticket** (an open question on it, or a lane a person owns):
  0 of the 12 whose state at that moment can be rebuilt from git. Their question
  field was empty and they stood in a working lane. It would probably have caught
  2 more, both questions of one ticket in A: 4.5 hours earlier, its last recorded
  lane was one a person owns. The other 4, one of them a question, cannot be
  rebuilt: no history left, or no exact time of the message.

### How far to trust it

- 311 of the 1634 were disputed. 267 fall under the three patterns decided in
  HN9YXE. 33 are a new one: a closing or status report without a question, such
  as "the ticket is in signoff". It goes to the teamlead, because a person has
  to accept it. Filed instead, rules and Haiku miss 25 of 704, and still 18 where
  work waits. The last 11 are the foreman messages.
- 75 messages had "foreman" as the second choice of Opus. Even if all of them
  counted, it would be 86 of 1634, about 5 %.
- The collector of HN9YXE only took workers whose session name holds a ticket
  id. In project D that lost more than half, so here other session names count
  too, with the ticket their messages name most often. The 487 messages of this
  repository were not collected again.
- The labels come from Opus alone; no person checked the clear ones.

# This repository alone (HN9YXE)

Everything below is the first measurement and stays as it was written.

## Recommendation of HN9YXE, replaced above

1. **Build the filter (W4KK5T).** Hold a message back only when the fixed rules
   *and* Haiku both say "file it". Anything else wakes the teamlead.
2. **Do not build the foreman (XT42NY).** After the disputed cases were decided,
   0 of 487 messages were for it.
3. **Do not use laya.** Alone it misses fewer than Haiku, but beside the rules
   it gains nothing: 1 missed, 10 more needless wakes. It needs 7.5 GB on disk
   and was measured on a GPU.
4. **Keep a safety net.** Held messages stay visible in the cockpit, and the
   timer for silent workers stays in W4KK5T. No way is proven free of misses.

## Data

- 487 worker messages from 109 tickets, 2026-11-02 to 2026-12-22, duplicates
  removed. Source: the old teamlead sessions of this repository.
- Opus labelled each one once: 256 teamlead, 0 foreman, 231 file. It called 73
  disputed; a person decided those as three patterns.
- Final labels: 220 teamlead, 0 foreman, 267 file.
- Split by ticket: 227 to train (51 tickets), 260 to test (58 tickets). No
  ticket is in both.
- Of the 260 test messages 119 need the teamlead. In 49 of those the work waits
  for a person or is stuck; 36 of the 49 are explicit questions.

What the person decided:

| Pattern | Messages | Goes to |
|---|---|---|
| a pull request is open and waits for review, merge or CI | 36 | file; teamlead if it holds a question, a red check or another request (2 did) |
| the worker goes on, but decided something itself or found an old defect | 29 | file |
| the worker waits for a push or a restart by a person | 8 | teamlead |

## Result on the 260 test messages

An abstention wakes the teamlead, and so does "foreman", since there is none.

| Way | Missed, of 119 | Missed while work waits, of 49 | Needless wakes, of 141 | Abstained | Held back, of 260 |
|---|---|---|---|---|---|
| fixed rules | 7 | 4 | 26 | 11 | 122 |
| Haiku, run 1 | 5 | 4 | 5 | 0 | 141 |
| Haiku, run 2 | 7 | 5 | 4 | 0 | 144 |
| Haiku, run 3 | 4 | 3 | 6 | 0 | 139 |
| laya, trained | 2 | 1 | 16 | 53 | 127 |
| **rules and Haiku, run 1** | **0** | **0** | **29** | 0 | **112** |
| **rules and Haiku, run 2** | **2** | **1** | **29** | 0 | **114** |
| **rules and Haiku, run 3** | **0** | **0** | **31** | 0 | **110** |
| rules and laya | 1 | 0 | 39 | 0 | 103 |

- **None of them missed an explicit question** (0 of 36). What they miss is a
  message where a person has to do something and no question is asked.
- The misses are not spread evenly: rules and the three Haiku runs missed 13
  different messages, and 6 of them come from one early ticket whose worker
  kept asking for pushes to another repository.
- Later messages were easier. From 2026-11-22 on there are 155 test messages,
  53 for the teamlead, 21 with work waiting, and no way missed one of the 21.
  Rules, laya and the second Haiku run missed one other message, the same one.
- A `needs you:` line on every request to a person would close this gap: the
  rules always catch it. Today only 2 of those 21 carry it.

| Way | Time per message | Tokens per message | Needs |
|---|---|---|---|
| fixed rules | under 1 ms | 0 | nothing |
| Haiku | API time 0.75 to 0.81 s median, up to 1.6 s p95; a whole `claude -p` call 1.6 to 4.3 s (11 calls) | about 1500 in, 17 to 25 out; at most $0.20 per 1000 messages | network |
| laya | 0.14 to 0.34 s median over three runs | 0 | 5.7 GB environment, 1.8 GB model files, 1.7 GB GPU memory, 2.4 GB RAM, 3.5 min training |

Haiku was called through the alias `haiku`. The answers name the model that ran:
`claude-haiku-5-5`, all 1040 of them.

## Why no foreman

68 of the 487 messages are explicit questions. About 18 of them repeat three known
obstacles: files left over from `jaira update` (11), missing hashes in
`shipped.sha256` (5) and one known test (2). Fix those at the source, and nobody
has to answer them. 22 more report the third return from a lane, which needs
judgement.

## How far to trust it

- The test set is small. 0 misses in 36 still allows a true rate of up to 8 %,
  and 0 in 21 up to 13 % (95 %).
- The labels come from Opus. Haiku got the same description of the classes, with
  the decision on open pull requests added afterwards. That favours Haiku.
- An earlier Haiku run with the description Opus had, before that addition,
  missed 4 of 119 and 2 of 49, with 17 needless wakes.
- The rules were written on the training half, but their author had read
  messages from both halves while sorting the disputed ones.
- Any two of the three Haiku runs disagree on 6 to 9 of 260 messages.
- The combination of rules and Haiku was picked after seeing the test numbers.
- laya's description of the classes still said that an open pull request is for
  the teamlead; only Haiku got the corrected text. A laya run with the corrected
  text gave 2 missed, 1 with work waiting, 19 needless wakes, and beside the
  rules 1, 0 and 42. The conclusion stands.
- laya ran with its default reader (0.8B) and two classes, because there was no
  foreman example to learn from.

## laya setup

```bash
uv venv --python 3.12 .venv
uv pip install --python .venv/bin/python laya==0.6.0
```

`laya.Agent(vegaml=True)` loads `Qwen/Qwen3.5-0.8B` and `nandakishorm/vega-U`
from Hugging Face on first use; `agent.fit(rows, questions=...)` trains it. The
package has no telemetry call and does not unpickle downloaded files (searched,
not audited).

## Run it again

The messages are private, so scripts and data stay on the machine that has the
sessions, in `~/.local/share/jaira-measure/hn9yxe`. To measure the newest Haiku
on the same 260 messages:

```bash
cd ~/.local/share/jaira-measure/hn9yxe
python3 haiku.py haiku-<name>.json   # a new name each time; about a minute
python3 score.py                     # every run side by side, with its model
```

`haiku.py` always asks for the alias `haiku`, refuses an existing file and writes
nothing when an answer is missing.

The second measurement lies beside it in `mb7wnh`: `python3 score.py` prints
every table above per project, `python3 state.py rules+haiku-run1` the ticket
states. Its `haiku.py` makes 4 calls at a time.
