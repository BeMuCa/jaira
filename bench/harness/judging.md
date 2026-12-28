Several developers implemented the same task on the same Go code base (standard library only). Judge each result by the code alone. You are not told how any was made; do not speculate about it.

Read-only inputs, all under /home/dev/blind: TASK.md (the task as given), base/ (common start, with the house rules in docs/), and the variants VARIANTS.
Use `diff -ruN base <variant>`, tests (`*_test.go`) and the rest separately. Stay inside this folder; do not modify files in it, do not spawn subagents. Spend equal effort on every variant, side by side, in the order given. Trace real call paths, not test names.

You may copy a variant to /home/dev/work/<variant> and build and run it there. Do that for every defect you think is schwer or mittel: a schwer defect counts only when you made it happen by running the program (server, CLI or a small test) and saw the consequence. If you could not make it happen, rate it mittel at most and mark it "suspected".

Give each criterion 0-10 (10 = nothing to improve for this task; half points allowed). Anchor: 9-10 only trivial remarks, 7-8 small weaknesses, 5-6 a clear weakness, 3-4 several, 0-2 broken or missing.
- F function: complete against TASK.md and works on the real path.
- Sauberkeit (cleanliness): S1 naming and readability; S2 size of functions and types; S3 no duplication; S4 layering (web, API, rules, storage apart); S5 fits the existing style, comments and house rules in docs/.
- Einfachheit (simplicity): E1 amount of code justified by the task; E2 no speculative options or abstractions; E3 control flow and state easy to follow; E4 reuses what is already there.
- Tests: T1 cover the behaviour that matters; T2 cover error paths and edge cases; T3 use real paths instead of mocks where it counts; T4 robust: no fixed waits, ports or flakiness; T5 say something: no tautologies, clear names.
- R README and docs match the code and cover what the task asks for.

Defects: real ones only, each with file:line, concrete trigger, consequence. Severity by consequence:
- schwer: data loss, security hole, crash, or a requested function that never works in normal use (executed and seen, see above)
- mittel: wrong result or a lost function in a realistic but not everyday case
- leicht: rare case, cosmetic, or an unclear message
Count a defect inherited from base only if the task depends on it, and mark it "inherited". If you find a defect in one variant, check all others for it. The same root cause is one defect.

Write the file /home/dev/scores.json at the end, valid JSON:
{"v1": {"F":n, "S1":n,"S2":n,"S3":n,"S4":n,"S5":n, "E1":n,"E2":n,"E3":n,"E4":n, "T1":n,"T2":n,"T3":n,"T4":n,"T5":n, "R":n, "schwer":n,"mittel":n,"leicht":n, "defects":[{"severity":"schwer|mittel|leicht","where":"file:line","trigger":"...","consequence":"...","status":"executed|traced|suspected"}]}, ...}
schwer, mittel and leicht are the numbers of entries with that severity in defects.
Then end with at most 12 lines: main reasons for the differences, what you could not verify, and whether you recognised how a variant was made.
