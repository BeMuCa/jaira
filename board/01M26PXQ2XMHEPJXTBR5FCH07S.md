---
id: 01M26PXQ2XMHEPJXTBR5FCH07S
title: "Ein Lane-Kommando sagt, dass es CLAUDE.md und AGENTS.md neu geschrieben hat"
status: backlog
ready: false
creator: BeMuCa
goal: Niemand findet CLAUDE.md oder AGENTS.md unerklaert geaendert im Working Tree.
context: |-
  Aus notes/jaira_findings_2026-09-11.md, Punkt 5. Nach einer Lane-Reihenfolge-Aenderung tauchten CLAUDE.md und AGENTS.md als modifiziert im Working Tree auf, ohne dass irgendein Kommando das gesagt haette. Ein Subagent meldete sie prompt als fremde, verdaechtige Aenderung.
  Der Code will bereits das Gegenteil. core/board/announce.go:309 traegt den Kommentar 'It reports what it did rather than doing it quietly, because editing a file the user wrote is not something a tool should do invisibly'. AnnounceInAgentFiles gibt dafuer 'written []string' zurueck, gefuellt mit 'AGENTS.md (created)' bzw. '(updated)', und laesst unveraenderte Dateien weg.
  Der Aufrufer wirft genau das weg: internal/cli/lanes.go:453, 'if _, err := board.AnnounceInAgentFiles(...)'. Gedruckt wird nur der Fehlerfall. Der Fix ist damit klein - den Rueckgabewert ausgeben statt ihn zu verwerfen -, aber jedes Lane-Kommando, das refreshAgentNote aufruft, muss ihn dann auch durchreichen.
  'jaira init' macht es bereits richtig und gibt 'Told your agents about this board: AGENTS.md (created), CLAUDE.md (created)' aus. Nur die Lane-Kommandos schweigen.
  Verwandt, aber nicht dasselbe: D4ETTS will, dass ein VERALTETER Block sich von selbst meldet. Hier geht es um die stumme Neuschreibung eines aktuellen.
definition-of-done: "Jedes Lane-Kommando, das den Agent-Block neu schreibt, nennt die geaenderten Dateien in seiner Ausgabe; unveraendert gelassene Dateien werden nicht gemeldet; --json bleibt unverschmutzt; ein Test deckt es ab; go test ./... -race gruen"
tags:
  - docs
blocked-by: []
commits: []
created-at: 2026-09-10T22:27:27Z
updated-at: 2026-09-10T22:27:27Z
---

# Ein Lane-Kommando sagt, dass es CLAUDE.md und AGENTS.md neu geschrieben hat

## Definition of Done

- [ ] Jedes Lane-Kommando, das den Agent-Block neu schreibt, nennt die geaenderten Dateien in seiner Ausgabe; unveraendert gelassene Dateien werden nicht gemeldet; --json bleibt unverschmutzt; ein Test deckt es ab; go test ./... -race gruen

## Options

- [ ] brainstorm
- [ ] planning

## Plan

<Steps, in order — filled in by the pre-process step, or by you.>

## Progress

