---
id: 01MAYSJ2YDZT2GK7RWE45AVTFV
title: "Checkliste: eine Zeile mit # verdeckt offene Punkte vor dem Tor"
status: in-progress
ready: true
creator: alex
assignee: Sascha
goal: Kein offener Punkt der Definition of Done bleibt ungezaehlt.
context: |-
  core/ticket/schema.go, checklistUnder: jede Zeile, die mit '#' anfaengt, gilt als Ueberschrift und beendet die Liste. Steht unter der Definition of Done '#79 ist die Ursache', zaehlen die offenen Punkte darunter nicht, und das Ticket kommt durch das Tor.
  Dazu: eine Zeile 'proof:' in einer spaeteren Notiz ohne Ueberschrift dazwischen ersetzt den Beleg des letzten Punkts.
  Gefunden beim Vergleich mit PR 392 (kinan9011, 2026-12-28), auf master im Code nachgelesen, nicht nachgestellt. Der PR hat eine eigene Loesung; sie ist Vorlage, uebernommen wird nur dieses Stueck, mit Nennung im Commit. Dort: core/ticket/sections.go.
definition-of-done: "Nur eine echte Markdown-Ueberschrift ('#' bis '######' mit Leerzeichen) beendet die Liste; '#79 ...' nicht; Test"
tags:
  - core
blocked-by: []
related: []
commits: []
created-at: 2026-12-28T17:00:53Z
updated-at: 2026-12-28T17:32:22Z
updated-by: Sascha
claimed-by: NVV6MG-2771529
claimed-at: 2026-12-28T17:30:07Z
executed-by: opus-5-6 medium
---

# Checkliste: eine Zeile mit # verdeckt offene Punkte vor dem Tor

## Definition of Done

- [ ] Nur eine echte Markdown-Ueberschrift ('#' bis '######' mit Leerzeichen) beendet die Liste; '#79 ...' nicht; Test
- [ ] Eine 'proof:'-Zeile gilt nur direkt unter ihrem Punkt; Test
- [ ] Alle Stellen, die Abschnitte lesen oder schreiben, benutzen dieselbe Regel
- [ ] core/release/notes/<ID>.md sagt, dass offene Tickets dadurch abgelehnt werden koennen

## Options

- [ ] brainstorm
- [ ] planning

## Plan

<Steps, in order — filled in by the pre-process step, or by you.>

## Progress
- **2026-12-28 17:30 · Sascha** — parent session: uds:/run/user/1001/cc-socks/1916361.sock
- **2026-12-28 17:31 · Sascha** — decision (worker 2026-12-28): one rule, ticket.Heading: column 0, 1-6 '#', space or tab, then text. Column 0 because jaira itself indents a line to make it plain text (AppendNote, AddItem); an indented '# comment' in an item no longer ends the list. The Progress section keeps ending only at '## ' (level 2), as Notes always read it: a stored note on this board has '# Prompt' at column 0. Proof counts only on the line right below its item, the line SetItemProof writes. Not covered: a '# comment' at column 0 inside a code fence still ends the list; the criterion defines the rule by its line, and fences need a parser of their own (PR 392 has one).
- **2026-12-28 17:32 · Sascha** — Alex 2026-12-28: was sich aus PR 392 direkt uebernehmen laesst, jetzt uebernehmen. Weg: 'git cherry-pick -n -x <sha>' in dieser Reihenfolge (Ref refs/scratch/pr392 liegt lokal), .jaira/, core/web/ui/dist und die Notizen des PRs weglassen, Konflikte auf master aufloesen, dann mit dem urspruenglichen Autor committen (git commit --author), im Betreff die ID dieses Tickets, im Text 'cherry picked from <sha>, PR 392'. Erst lesen, dann uebernehmen: was nicht zu master passt, bleibt weg, mit Grund in einer Notiz. Commits: 1e2f8b84f 1b0a1a376 304455b15 a14313e1b 688b61994.
