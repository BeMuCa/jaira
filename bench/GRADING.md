# Grading

A run gets 0 to 100 points. `harness/report.py` computes them from `results/`.

| Part | Points | Where it comes from |
|---|---|---|
| Hidden tests | 40 | share of the set's hidden checks that pass × 40; every check counts the same |
| Function, F | 20 | mean of the judges' grades per task (F1 to F12, each 0 to 10) × 2 |
| Defects | 10 | 10 − 3 per severe − 1 per medium − 0.25 per minor defect, never below 0. Severe only when a judge made it happen by running the program |
| Cleanliness, S1 to S5 | 10 | mean: naming, size of functions, no duplication, layering, fits the house style |
| Simplicity, E1 to E4 | 10 | mean: amount of code, nothing speculative, easy to follow, reuses what is there |
| Tests, T1 to T5 | 8 | mean × 0.8: behaviour, error paths, real paths, robust, say something |
| Docs, R | 2 | grade × 0.2 |

Tokens, cost and time stand beside the grade and are not part of it.

If the code does not build, or an old function broke, the share of passed checks still
counts, and the fault also counts as a defect. The report names broken old functions.

## The judges

- Their instructions, word for word: [harness/judging.md](harness/judging.md). They use
  three German words as keys: `schwer` is severe, `mittel` medium, `leicht` minor.
  They stay, so that new grades can be compared with the old ones.
- Two judges per group, both Opus 5.6 high, with the code in opposite order. The grade
  is the mean of both.
- A group has as many baseline runs as board runs, and at most four in all.
- Blind: a judge sees the tasks, the start project and `v1`, `v2`, ... Board files and
  ticket ids are removed. The run names are only in `map.json`.

## When a board is better than the baseline

Decided before the first run that counts. All four must hold, on the held-back set, with
at least 5 runs per arm:

1. The mean grade is at least **3.0 points** above the baseline.
2. A one-sided permutation test over whole runs gives p ≤ 0.05.
3. The mean share of passed hidden checks is not lower than the baseline's.
4. It has no more confirmed severe defects than the baseline.

Otherwise the result is "not better".

- One attempt per arm. With several arms, 0.05 is divided by the number of arms ever
  tested that way.
- The number of runs is fixed before the start. No extra runs because it is close.

**Runs on SD2 are exploratory.** They show which board is worth confirming and prove
nothing. A board goes on when it is at least 2 points above the baseline's mean and above
every baseline run.

## Changing a check

The tasks, the checks, the judges' instructions and this rule stay as they are, or old and
new runs cannot be compared. A check that is wrong (the task does not ask for it, or says
the opposite) is corrected for all arms, and every run is checked again, where its code still is:
`harness/hidden.sh runs/<run>/final <set> results/<run>`, then write RESULTS.md anew.

Known limits:

- The baseline is already above 90. There is little room to be better.
- Twelve tasks in one prompt also test the memory of a single agent. That favours a board
  with one worker per ticket. It is the real case, but say so beside every result.
