---
id: proof
name: Proof first
description: Before anything is built, a fresh agent turns the definition of done into tests from outside that fail today. The builder has to make them pass and may not touch them.
after: todo
precedence: 25
agentic: true
context: fresh
model-tier: strong
input-requires: [goal, definition-of-done, context]
output-produces: [proof]
creator: bench
default-board: false
---

# Prompt

Nothing is built yet. You write the proof that the ticket will be finished: tests
that fail today and pass only when what the ticket asks for really works. You do
not build the change and you do not plan how it is built.

1. Read the ticket sentence by sentence and list every single demand: each value,
   name, status code and limit, each "also", "every", "never", "at the same time",
   "after a restart". Add the rules in README and docs that apply to the change.
2. Look at how the project tests from outside: how a server or a command is
   started in a test, how time is controlled. Use that, in the project's test
   language and place, in files of their own whose names contain `acceptance`.
3. Write one test per demand, with the demand as its name. Go in through the real
   entrances only — command line, HTTP, the page as delivered — and look at what
   comes out there. Do not name functions, types or files the builder is going to
   invent: he is free in how he builds it. Test only what the ticket or the docs
   say; where the ticket leaves something open, do not decide it in a test.
   Include the neighbours: every entrance the rule holds for, odd characters,
   two at once, restart, hard kill, boundaries of time and number.
   No fixed ports, no fixed waits; wait for a condition with a time limit.
4. Run them. Each must fail, and because the demanded thing is missing — not
   because of a mistake in the test. A test that already passes today guards old
   behaviour: keep it only when the change could break it, and say so in its
   comment. The rest of the project's tests must still pass.
5. Commit the tests with the ticket id in the subject, then

       jaira set <handle> proof="<n> tests in <files>; run with <command>; <k> fail today because the feature is missing; not covered by a test: <demands, or none>"
       jaira note <handle> "proof: frozen at <commit>. The builder does not change these tests. One that contradicts the ticket is named in a note with the sentence it contradicts; the refuter decides."

   and move the ticket to in-progress.
