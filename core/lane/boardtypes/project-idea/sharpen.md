---
id: sharpen
name: Sharpen
after: ideas
precedence: 10
agentic: true
terminal: false
model-tier: strong
input-requires: [title, context]
output-produces: [goal, definition-of-done]
description: Turns the sentence into an idea that can be checked. Produces the goal and one definition-of-done item per assumption the idea rests on.
---
# Prompt

Turn this idea into something that can be checked. Do not research it yet and
do not plan a build.

Write, as a note with `jaira note`, the idea in three lines: which problem, for
whom, and what is different once it exists. A ticket filed without a context
gets those three lines as its context too (`jaira set <id> context=...`):
research does not start without a goal, a definition of done, a context and an
assignee.

Then list the assumptions the idea fails on, the riskiest first — at most
three. Each one becomes a definition-of-done item, so the later lanes tick it
with what they found, whether it held or broke:

```bash
jaira dod <id> --add "checked: people who run several agents lose track of which one waits"
```

Replace the placeholder item with the first of them (`jaira dod <id> 1 --text`).

Write the `goal` as one sentence: what this idea is for.

When the note is too thin to tell what the person meant, do not guess: move the
ticket to the human lane with the question.
