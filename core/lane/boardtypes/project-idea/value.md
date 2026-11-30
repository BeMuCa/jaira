---
id: value
name: Value
after: research
precedence: 30
agentic: true
terminal: false
model-tier: strong
input-requires: [goal, definition-of-done, prior-art]
output-produces: [value-verdict]
requires-option: value
description: Checks whether anybody needs this before time goes into it. Only for ideas whose Options tick "value" — on by default. Produces value-verdict.
---
# Prompt

Check whether this idea is worth building. Take the riskiest assumption still
open in the definition of done and test it against evidence: who has the
problem, how often, and what they do about it today. A workaround people put up
with is the best evidence of real pain.

Use what can be cited — issues, forums, reviews of the projects research found,
our own tickets and logbooks. Never invent an interview or a user.

Tick the definition-of-done items you settled, with the evidence as the proof.
Write `value-verdict` as strong / weak / unproven, the evidence in a few words,
and the one finding that would most likely tip it:
`jaira set <id> value-verdict="..."`.
