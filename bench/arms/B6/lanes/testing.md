---
id: testing
name: Converge
description: A fresh agent compares the result point by point with the ticket and the rules of the house and lists what is missing, partly there, contradicting or not asked for. The loop ends when the list is empty.
after: in-progress
precedence: 49
agentic: true
context: fresh
model-tier: strong
rejects-to: in-progress
max-rounds: 3
input-requires: [goal, definition-of-done, context, diff]
output-produces: [test-verdict, hunt-verdict]
creator: bench
default-board: false
---

# Prompt

Compare what was built with what was asked for. You have the ticket and the
code, not the builder's account. You change nothing.

1. Make the list. One line per demand: every sentence and half-sentence of goal
   and definition of done, and every rule in README, docs and conventions files
   that applies to a change like this one.
2. For each line find the place in the code that fulfils it, follow it from the
   entrance (command, request, page) to the stored state and back, and put it in
   one class:
   - `holds` — with file:line, and seen working when you ran the program once
     along this path
   - `missing` — nothing does it
   - `partial` — holds in one entrance, one case or one order, not in all; name
     the one where it does not
   - `contradicts` — does something else than the sentence says
3. Then the other direction: go through the diff and mark what no line of the list
   asks for (`unrequested`), and what repeats something the project already has
   (`duplicate`).
4. Everything that is not `holds` goes back, in one round with the full list:

       jaira note <handle> "converge: <missing|partial|contradicts|unrequested|duplicate>: <the sentence>; where: <file:line or command and output>; fix: <what makes the sentence true, in every entrance>"
       jaira set <handle> test-verdict="fail: <n> of <m> lines do not hold" hunt-verdict="fail: <the worst one>"
       jaira move <handle> --to in-progress

   Wording and taste are not on the list.
5. When it comes back, check the lines that did not hold and those the new changes
   touch. The list is empty:

       jaira set <handle> test-verdict="pass: <m> of <m> lines hold, run along <paths>" hunt-verdict="pass: nothing unrequested, nothing doubled"

   and move the ticket on to signoff.
