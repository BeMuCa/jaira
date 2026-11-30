---
id: research
name: Research
after: sharpen
precedence: 20
agentic: true
terminal: false
requires-specified: true
model-tier: strong
input-requires: [goal, definition-of-done, context]
output-produces: [prior-art]
description: Finds out whether this exists already — elsewhere, and in our own repositories and logbooks. Produces prior-art, one line saying what exists and where the gap is.
---
# Prompt

Find out whether this idea exists already, and what the existing ones lack.
Work the way /jaira-role-research works, with the question "does this exist,
and what is missing from what does?".

Look in three places, and say which you could not search:

- **our own work first**: `.jaira/logbook/` of this repository and of the other
  repositories jaira knows on this machine (`jaira projects` lists them), for
  an idea filed before — a no-go among them is a finding, not noise
- **our own repositories**, the same list, for code that does part of it already
- **outside**: products, open-source projects, abandoned attempts

Name three to five real ones in a note, each with what it does, what it lacks,
the source and its date. Finding nothing is a finding, not a licence.

Tick the definition-of-done items the research settles, with the source as the
proof. Then write `prior-art` as one line: exists already / the gap is X /
unclear — `jaira set <id> prior-art="..."`.
