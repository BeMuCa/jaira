# Worker message eval

Can something cheaper than the teamlead decide which worker message has to wake
it? Measured on 2026-12-22 (HN9YXE). Nothing was sent or held back: old messages
were sorted again, and only numbers are written here.

## Recommendation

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
| laya, trained | 2 | 1 | 16 | 53 | 127 |
| **rules and Haiku, run 1** | **0** | **0** | **29** | 0 | **112** |
| **rules and Haiku, run 2** | **2** | **1** | **29** | 0 | **114** |
| rules and laya | 1 | 0 | 39 | 0 | 103 |

- **None of them missed an explicit question** (0 of 36). What they miss is a
  message where a person has to do something and no question is asked.
- The misses are not spread evenly: rules and the two Haiku runs missed 13
  different messages, and 6 of them come from one early ticket whose worker
  kept asking for pushes to another repository.
- Later messages were easier. From 2026-11-22 on there are 149 test messages,
  51 for the teamlead, 20 with work waiting, and no way missed one of the 20.
  Rules, laya and the second Haiku run missed one other message, the same one.
- A `needs you:` line on every request to a person would close this gap: the
  rules always catch it. Today only 2 of those 20 carry it.

| Way | Time per message | Tokens per message | Needs |
|---|---|---|---|
| fixed rules | under 1 ms | 0 | nothing |
| Haiku | 0.75 s median, 1.3 s p95 | about 1500 in, 20 out; at most $0.20 per 1000 messages | network |
| laya | 0.34 s median, 0.68 s p95 | 0 | 5.7 GB environment, 1.8 GB model files, 1.7 GB GPU memory, 2.4 GB RAM, 3.5 min training |

Haiku was called through the alias `haiku`. The answers name the model that ran:
`claude-haiku-5-5`, all 520 of them.

## Why no foreman

68 of the 487 messages are explicit questions. About 18 of them repeat three known
obstacles: files left over from `jaira update` (11), missing hashes in
`shipped.sha256` (5) and one known test (2). Fix those at the source, and nobody
has to answer them. 22 more report the third return from a lane, which needs
judgement.

## How far to trust it

- The test set is small. 0 misses in 36 still allows a true rate of up to 8 %,
  and 0 in 20 up to 14 % (95 %).
- The labels come from Opus, and Haiku got the same description of the classes.
  That favours Haiku.
- The rules were written on the training half, but their author had read
  messages from both halves while sorting the disputed ones.
- Two Haiku runs disagreed on 6 of 260 messages.
- The combination of rules and Haiku was picked after seeing the test numbers.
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
sessions, in `~/.local/share/jaira-measure/hn9yxe`. Order: `collect.py`,
`label.py`, `kind.py`, `split.py`, `prcheck.py`, `haiku.py`, `laya_run.py`,
`score.py`. `haiku.py` always uses the alias, so it measures the newest Haiku.
