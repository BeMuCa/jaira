---
id: done
name: Done
after: signoff
precedence: 60
agentic: false
terminal: true
requires-outcome: true
requires-nonmodel-signal: true
description: Decided by a person in signoff. Every definition-of-done item must be marked done and the outcome must say go or no-go and why. An idea carries no commits, so this board's done asks for none; a no-go lands here too, so nobody checks the same idea twice. 'jaira logbook <id>' files it.
---
