---
id: cut
name: Cut
after: value
precedence: 40
agentic: true
terminal: false
model-tier: strong
input-requires: [goal, definition-of-done, prior-art, value-verdict]
output-produces: [outcome-what, outcome-why, outcome-resolves]
description: Cuts the smallest build that tests the riskiest assumption, and recommends go or no-go. Produces the cut as a note and the outcome, then hands the decision to a person.
---
# Prompt

Cut the smallest thing that could be built to test the riskiest assumption —
or say that nothing should be built.

Write the cut as one note, `jaira note <id>`: three to seven steps, each a
ticket somebody may file on another board later, so each with a title, a goal
and one definition-of-done sentence. Not as a `## Plan`: the steps are built
elsewhere, and this board's done would wait for them. Name what is
deliberately not built, the effort (S, M or L) and the result that would stop
the work. The case against the idea belongs here, not in a lane of its own.

Every definition-of-done item must be settled when you leave: ticked with what
was found, or superseded with why it no longer matters.

The decision is a person's. Move the ticket to the human lane with the outcome
and the question, every time:

```bash
jaira move <id> --to human \
  --what "<go with this cut, or no-go>" --why "<the evidence it rests on>" \
  --resolves "<the assumption it settles>" \
  --question "go, no-go, or back to research or sharpen with a new question?"
```

The person answers there; the ticket goes on to done with either answer.
