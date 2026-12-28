# Results

Written by `harness/report.py all --md RESULTS.md` from the files in `results/`; do not edit it by hand.
How a grade is made: [GRADING.md](GRADING.md). What an arm is: `arms/<arm>/`, described in [README.md](README.md).

- **exploratory**: a run on a public set. It shows a direction and proves nothing.
- **confirmed**: a run on the held-back set, under the rule in GRADING.md.
- **calibration**: a trial (its name has a letter). It never counts.
- **gave-up**, **land-failed** beside the kind: the run did not reach its end; its grade is for what was there.
- `-`: not graded, because no judge has read it or the set has no hidden checks.
- Cost with `≥`: a process of this run was stopped or crashed, and what it cost is not known.
- Lanes: in the order in which the tickets first reached them. `none` is the baseline, one agent without a board.

| Run | Kind | Models | Lanes | **Grade** (100) | Hidden tests (40) | Function (20) | Defects (10) | Cleanliness (10) | Simplicity (10) | Tests (8) | Docs (2) | Checks passed | Defects severe/medium/minor | Judges | M tokens | Cost $ | Minutes | Pushes |
|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|
| A0__SD__p1 | calibration | claude-opus-5-6 high | none | **94.2** | 39.7 | 18.8 | 9.5 | 8.6 | 8.4 | 7.4 | 1.8 | 116/117 | 0.0/0.0/2.0 | 2 | 11.8 | 8.89 | 24 | 0 |
| A0__SD2__1 | exploratory | claude-opus-5-6 high | none | **-** | 39.5 | - | - | - | - | - | - | 231/234 | -/-/- | 0 | 18.7 | 14.94 | 44 | 0 |
| A0__SD2__2 | exploratory | claude-opus-5-6 high | none | **-** | 39.5 | - | - | - | - | - | - | 231/234 | -/-/- | 0 | 20.5 | 14.98 | 42 | 0 |
| A0__SD2__p1 | calibration | claude-opus-5-6 high | none | **91.6** | 39.7 | 18.2 | 8.0 | 8.4 | 8.3 | 7.1 | 1.9 | 232/234 | 0.0/1.5/2.0 | 2 | 21.7 | 16.37 | 50 | 0 |
| B1__TINY__p1 | calibration | claude-opus-5-6 high | in-progress critique optimize testing review signoff | **-** | - | - | - | - | - | - | - | 0/0 | -/-/- | 0 | 9.4 | 8.76 | 12 | 0 |
| B4__TINY__p1 | calibration | claude-opus-5-6 high | in-progress testing signoff | **-** | - | - | - | - | - | - | - | 0/0 | -/-/- | 0 | 8.2 | 8.04 | 14 | 0 |

Single grades, 0 to 10, mean of the judges:

| Run | F | F1 | F2 | F3 | F4 | F5 | F6 | F7 | F8 | F9 | F10 | F11 | F12 | S1 | S2 | S3 | S4 | S5 | E1 | E2 | E3 | E4 | T1 | T2 | T3 | T4 | T5 | R | Lines src/tests |
|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|
| A0__SD2__1 | - | - | - | - | - | - | - | - | - | - | - | - | - | - | - | - | - | - | - | - | - | - | - | - | - | - | - | - | +7065/+3139 |
| A0__SD2__2 | - | - | - | - | - | - | - | - | - | - | - | - | - | - | - | - | - | - | - | - | - | - | - | - | - | - | - | - | +7013/+2493 |
| A0__SD2__p1 | 9.1 | 9.5 | 9.5 | 9.0 | 8.8 | 9.5 | 9.5 | 8.0 | 8.5 | 9.0 | 9.2 | 9.5 | 9.5 | 8.8 | 7.5 | 8.5 | 8.5 | 8.8 | 8.5 | 8.5 | 7.5 | 8.8 | 9.2 | 9.0 | 9.5 | 8.0 | 8.8 | 9.2 | +7645/+3395 |
| A0__SD__p1 | 9.4 | 9.2 | 9.5 | 9.2 | 9.2 | 9.5 | 9.8 | - | - | - | - | - | - | 9.0 | 7.8 | 8.8 | 8.8 | 9.0 | 8.2 | 8.5 | 8.0 | 9.0 | 9.5 | 9.5 | 9.5 | 8.8 | 8.8 | 9.0 | +2380/+1582 |
| B1__TINY__p1 | - | - | - | - | - | - | - | - | - | - | - | - | - | - | - | - | - | - | - | - | - | - | - | - | - | - | - | - | +141/+175 |
| B4__TINY__p1 | - | - | - | - | - | - | - | - | - | - | - | - | - | - | - | - | - | - | - | - | - | - | - | - | - | - | - | - | +140/+162 |

Hidden checks that failed:

- A0__SD2__1: T1 categories that differ only in an accent or a special letter are kept apart, T3 the list of reservations has limit, cursor and total like every list, T11 kits in the logs, in the list of events and as a list like all others
- A0__SD2__2: T1 categories that differ only in an accent or a special letter are kept apart, T3 the list of reservations has limit, cursor and total like every list, T11 kits in the logs, in the list of events and as a list like all others
- A0__SD2__p1: T1 categories that differ only in an accent or a special letter are kept apart, T3 the list of reservations has limit, cursor and total like every list
- A0__SD__p1: T3 the list of reservations has limit, cursor and total like every list
