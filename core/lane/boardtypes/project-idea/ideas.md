---
id: ideas
name: Ideas
precedence: 0
agentic: false
terminal: false
description: A raw project idea — one line, and the context it came from. The value check is ticked in the ticket's Options; untick it with 'jaira dod <id> --option value --todo' when the idea does not need one.
---

# Ideas

A project idea as somebody said it: a sentence as the title, and where it came
from as the context (`jaira create` asks for both). Nothing here needs a goal, a
definition of done or an assignee yet; sharpen writes them.

Everything the person says about the idea goes onto its ticket as a note:
`jaira note <id> <text>`.

The value check is on for every new idea. Untick it before the idea leaves this
lane when it does not need one: `jaira dod <id> --option value --todo`.
