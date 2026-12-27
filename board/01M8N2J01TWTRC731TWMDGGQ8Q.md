---
id: 01M8N2J01TWTRC731TWMDGGQ8Q
title: "z macht leere Lanes nicht schmal, obwohl das Board leere Lanes hat"
status: done
ready: true
creator: Berk
assignee: Berk
goal: "Im Board macht z jede Lane ohne Ticket schmal und ein zweites z wieder breit, sichtbar sofort."
context: |-
  Berk, 30.11.2026, jaira 0.6.6: das Board hat leere Lanes, z druecken aendert nichts.
  Laut Code (v0.6.6): z schaltet thinEmpty in internal/tui/model.go:1812-1814 um, gilt nur in der Board-Ansicht (nicht v); boardFit prueft len(c.tickets)==0 in internal/tui/view.go:214; Schalter nur pro Sitzung, Start AUS (model.go:312-319).
  Noch nicht nachgestellt; Vermutungen: die Breite wird woanders gerechnet als gezeichnet, die Taste wird von einem anderen Modus geschluckt, oder 'leer' heisst im Code etwas anderes (z.B. Tickets nach Filter).
  Verwandt: NDE933 (signoff, unmerged) dreht z auf standardmaessig an.
definition-of-done: "Ein Test baut ein Board mit mindestens einer leeren Lane, drueckt z und sieht die Lane schmal; zweites z wieder breit"
tags:
  - tui
blocked-by: []
related: []
commits:
  - eea00d16c070b659e21b64a23ee5c00b0704c6bb
created-at: 2026-11-30T01:54:19Z
updated-at: 2026-12-26T16:11:46Z
updated-by: Berk
claimed-by: worker-dggq8q
claimed-at: 2026-11-30T01:56:10Z
outcome-what: "internal/tui/keylayout.go physicalRune: a letter of the Latin script is the command as typed; the Kitty BaseCode is read only for other scripts. Tests over QWERTZ/AZERTY/Dvorak/US/Cyrillic/Greek plus an end-to-end QWERTZ-z board test; release note."
outcome-why: "jaira asks for alternate key reporting; a Kitty terminal then reports the US-PC-101 position, which on QWERTZ is y for the key labelled Z. cmdKey read y, so z toggled nothing (and y confirmed nothing)."
outcome-resolves: "z on a German keyboard draws empty lanes thin and a second z widens them (TestQwertzZThinsEmptyLanesAndWidensThemAgain; tmux with ESC[122::121u on the binary)."
review-summary: "internal/tui/keylayout.go physicalRune now returns 'no mapping' for any letter of the Latin script before it reads Key.BaseCode, so cmdKey hands back the letter as typed. Before, a Kitty-protocol terminal's BaseCode (the US PC-101 position) was applied to Latin letters too, so the German Z key (BaseCode y) became y and vice versa, AZERTY a/q swapped, and é/ö became 2/;. Non-Latin letters (Cyrillic) still follow BaseCode or the usPosition table, punctuation is unchanged, and terminals without BaseCode were never affected (the table holds no Latin letters). This restores what the original layout feature Z4W2BX intended: its own comment says Latin layouts send ASCII letters and need no mapping; its ticket was about Cyrillic only. Two tests: a table over QWERTZ/AZERTY/Dvorak/US/Latin-1/Cyrillic inputs, and an end-to-end z/z on a board with an empty lane. Release note added (one line)."
review-gaps: |-
  note: edge: unicode.Latin includes the fullwidth Latin forms (U+FF21-FF5A, checked with go run); a fullwidth j typed through an IME on a Kitty terminal with BaseCode j used to move the cursor and now does nothing - excluding that range in keylayout.go:106 would restore it, but whether any terminal reports BaseCode for IME text is unverified
  note: limit: on a Latin layout a command follows the letter printed on the key, not its US position (Dvorak users get hjkl by letter, not by place) - that is the original Z4W2BX intent (keylayout.go:33) and the ticket's DoD 4
test-verdict: "pass: go build ./... and go vet ./internal/tui green; go test -race ./internal/tui -run 'TestCmdKey|TestQwertzZThins|Cyrillic|TestZ|Lane|Thin|Layout' ok (full suite not run, brief: targeted only); DoD 1-4 verified (tests run, note present, release note line 1); DoD 5 left for the person; binary in tmux on a copy of the jAIra board: ESC[122::121u (QWERTZ Z) thins and widens again, ESC[1103::122u (Cyrillic я) still thins, ESC[121::122u (QWERTZ Y) no longer toggles; no failure path or writer exists in this change (key decoding only)"
hunt-verdict: "pass: bughunt done at 5567f1207, 1 change edge (fullwidth Latin, not a blocker, note), 0 pre-existing; hunt run by the worker itself, not a fresh agent"
review-verdict: "accept: DoD 1-4 met in code and tests (go test -run TestCmdKey|TestQwertz passes); reproduced in tmux on a scratch board: ESC[122::121u (German Z on a Kitty terminal) now thins the empty lanes and a second one widens them; no blocker"
review-round: 1
review-verdict-gaps: |-
  note: edge: unicode.Latin includes the fullwidth Latin forms (U+FF21-FF5A, checked with go run); a fullwidth j typed through an IME on a Kitty terminal with BaseCode j used to move the cursor and now does nothing - excluding that range in keylayout.go:106 would restore it, but whether any terminal reports BaseCode for IME text is unverified
  note: limit: on a Latin layout a command follows the letter printed on the key, not its US position (Dvorak users get hjkl by letter, not by place) - that is the original Z4W2BX intent (keylayout.go:33) and the ticket's DoD 4
review-check: |-
  1. On your German keyboard, in the terminal you use every day, cd into a repo with a jaira board that has at least one lane without tickets, and run: go build -o /tmp/jaira-dggq8q ./cmd/jaira in /home/berk/git/.worktrees/jAIra-dggq8q, then /tmp/jaira-dggq8q (in the board repo). You see the board.
  2. Press the key labelled Z. You see every empty lane shrink to a narrow strip with its name written downwards.
  3. Press Z again. You see the empty lanes back at full width.
  4. Open the milestone roadmap dialog where y confirms, press the key labelled Y. You see the dialog confirm.
  5. Seen by a person (DoD 5): tick it with jaira dod DGGQ8Q 5 --done --proof "seen on my keyboard" once steps 2-3 held.
  Wrong if: Z does nothing, or Y toggles the lanes, or the lanes do not come back on the second Z.
---

# z macht leere Lanes nicht schmal, obwohl das Board leere Lanes hat

## Definition of Done

- [x] Ein Test baut ein Board mit mindestens einer leeren Lane, drueckt z und sieht die Lane schmal; zweites z wieder breit
  proof: internal/tui/keylayout_test.go:211 TestQwertzZThinsEmptyLanesAndWidensThemAgain
- [x] Ursache als Notiz am Ticket (Datei:Zeile)
  proof: note: internal/tui/keylayout.go physicalRune, BaseCode branch (fix at keylayout.go:106)
- [x] Release-Notiz in core/release/notes/<ID>.md
  proof: core/release/notes/DGGQ8Q.md:1
- [x] Klasse: jeder ASCII-Buchstabe, den ein lateinisches Layout (QWERTZ, AZERTY, Dvorak) tippt, ist das Kommando selbst, auch wenn das Terminal per Kitty-Protokoll eine andere PC-101-Basistaste meldet; nicht-lateinische Layouts (Kyrillisch, Griechisch) folgen weiter der Basistaste. Ein Test ueber diese Eingabeklassen
  proof: internal/tui/keylayout_test.go:184 TestCmdKeyReadsALatinLetterAsTyped; keylayout.go:106
- [ ] seen by a person: auf der deutschen Tastatur im eigenen Terminal macht z im Board leere Lanes schmal, ein zweites z wieder breit

## Options

- [ ] brainstorm
- [ ] planning

## Plan

<Steps, in order — filled in by the pre-process step, or by you.>

## Progress
- **2026-11-30 01:58 · Berk** — Nachgestellt (tmux, Kopie des jAIra-Boards, Build von master 4a3a361f9): ein einfaches z oder ein Kitty-z ohne Basistaste (ESC[122u) macht leere Lanes schmal. Die Taste Z einer deutschen QWERTZ-Tastatur, wie ein Terminal mit Kitty-Tastaturprotokoll sie meldet (ESC[122::121u = Text z, PC-101-Basistaste y), aendert nichts. Ursache: internal/tui/keylayout.go:105-112 (physicalRune) nimmt Key.BaseCode auch fuer ASCII-Buchstaben; die Basistaste ist die US-Position, auf QWERTZ liegt dort y. cmdKey liefert also y statt z (und z statt y). jaira fordert ReportAlternateKeys an (internal/tui/view.go:115, home.go:426). Der Kommentar keylayout.go:32-33 sagt selbst: lateinische Layouts brauchen die Umrechnung nicht. Vermutlich dieselbe Ursache wie 2R6AX5 (y im Roadmap-Dialog).
- **2026-11-30 01:59 · Berk** — Fix: physicalRune gibt fuer jeden Buchstaben der lateinischen Schrift (unicode.Latin, also auch ö/é) (0,false) zurueck, bevor BaseCode gelesen wird. Warum Latin statt nur ASCII: mit BaseCode wurde é (AZERTY, Position 2) zum Kommando 2 = Board wechseln, ö (QWERTZ) zu ';'. Geprueft im Binary: tmux, ESC[122::121u schaltet jetzt schmal und wieder breit. Nicht geprueft: welches Terminal Berk benutzt; keylayout.go:29 behauptet, Windows Terminal melde keine BaseCode — trifft das zu, muss Berks Terminal ein anderes sein (oder WT spricht inzwischen Kitty). Kategorien: Nebenlaeufigkeit n/a (reine Funktion), Fehlerpfade n/a, ungewoehnliche Eingabe: Grossbuchstaben/Shift (Test), nicht-lateinische Schriften unveraendert (Kyrillisch/Griechisch-Tests gruen), Berechtigungen n/a. Folge fuer 2R6AX5: dieselbe Ursache (y auf QWERTZ kam als z an).
- **2026-11-30 02:00 · Berk** — critique: nichts. Die Aenderung sitzt in der einen Funktion, durch die alle Tastenpfade laufen (cmdKey: model.go, layer.go, edit.go, home.go); kein zweiter Weg zu BaseCode im Code. Latin statt ASCII bleibt: haelt é/ö von Ziffer-/Satzzeichen-Kommandos fern.
- **2026-11-30 02:01 · Berk** — bughunt: change: internal/tui/keylayout.go:106 - class: unicode.Latin also covers the fullwidth forms (U+FF21-FF5A); example: a Japanese IME in fullwidth mode types ｊ, which a Kitty terminal reports with BaseCode j - before this change that moved the cursor, now it is no command; not a blocker (fullwidth input already did nothing on terminals without BaseCode); fix if wanted: test typed <= unicode.MaxLatin1 or exclude unicode.Is(unicode.Latin) && width==2; ran: reasoning over unicode tables, not executed
- **2026-11-30 02:01 · Berk** — bughunt: done at 5567f1207 - 1 finding (1 change, 0 pre-existing) in 1 module (internal/tui/keylayout.go, callers model.go/layer.go/edit.go/home.go read), first hunt, run by the worker itself after its passes (brief forbade subagents), so not a reader without the ticket; concurrency n/a (pure function), error paths n/a, input: shift/caps, Latin-1 letters, Cyrillic, punctuation checked, permissions n/a
- **2026-11-30 02:01 · Berk** — report: Latin letters are the command as typed (keylayout.go:106), QWERTZ z/y no longer swapped | review, not run (brief: stop at review) | review lane needs a fresh agent; DoD 5 for Berk on his keyboard
- **2026-11-30 02:11 · Berk** — review: done at 5567f1207
- **2026-12-26 15:56 · Berk** — 26.12: berkc accept im Chat (Interview). Offener DoD 'seen by a person' / DoD 3 (4BN68F, am 29.11. gestrichen) per Abnahme erledigt.
