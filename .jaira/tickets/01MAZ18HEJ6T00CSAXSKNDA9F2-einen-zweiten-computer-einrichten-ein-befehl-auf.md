---
id: 01MAZ18HEJ6T00CSAXSKNDA9F2
title: "Einen zweiten Computer einrichten: ein Befehl auf jeder Seite, keine Skripte"
status: in-progress
ready: true
creator: Sascha
assignee: Sascha
goal: "Wer Worker auf einem zweiten eigenen Computer laufen lassen will, gibt dort einen Befehl ein und beantwortet hoechstens zwei Fragen."
context: |-
  Wunsch von Alex am 2026-12-28: 'надо это легче сделать через jaira без скриптов' (einfacher, ueber jaira, ohne Skripte).
  An dem Tag waren es sieben Befehle und ein Python-Skript, rund 40 Minuten: whoami --set --join, inbox, people trust --own (auf beiden Seiten), worker allow, max-workers von Hand in ~/.jaira/settings.json, worker listen.
  Woran es hing: das Board war mit dem falschen Remote verbunden und der Schluessel kam nicht an; die Zeile 'Sascha' galt nicht als eigene; ein Befehl lief im Fenster des Servers; max-workers fehlte und liess sich nur in der Datei setzen.
  Was bleibt: nur ein Mensch am Terminal darf einem Computer erlauben, hier Agenten zu starten.
definition-of-done: "'jaira worker setup' auf dem neuen Computer fuehrt durch alles: Name, Remote, Schluessel, Erlaubnis, Zahl der Worker; es macht selbst, was es kann, fragt nur das Offene und startet am Ende listen; Test"
tags:
  - cli
blocked-by: []
related:
  - 01MAZ0W76FQQP7KTD9BZY1ZRXJ
commits: []
created-at: 2026-12-28T19:15:29Z
updated-at: 2026-12-30T13:42:30Z
updated-by: Sascha
claimed-by: NX2CFP-59277
claimed-at: 2026-12-30T13:30:10Z
---

# Einen zweiten Computer einrichten: ein Befehl auf jeder Seite, keine Skripte

## Definition of Done

- [ ] 'jaira worker setup' auf dem neuen Computer fuehrt durch alles: Name, Remote, Schluessel, Erlaubnis, Zahl der Worker; es macht selbst, was es kann, fragt nur das Offene und startet am Ende listen; Test
- [ ] Beide Seiten zeigen denselben kurzen Code; die Person vergleicht ihn und bestaetigt auf jeder Seite einmal; ohne diese Bestaetigung wird nichts erlaubt; Test
- [ ] Nur am Terminal: ein Agent, eine Pipe oder ein anderer Computer bekommt eine Absage; Test
- [ ] Die Zahl der Worker laesst sich mit einem Befehl und auf der Settings-Seite setzen; Vorschlag nach Kernen und freiem Speicher; Test
- [ ] Jeder Schritt sagt, auf welchem Computer man ist; auf dem falschen sagt er es, statt Erfolg zu melden; Test
- [ ] Ein zweiter Lauf macht dort weiter, wo der erste stehen blieb, und aendert Fertiges nicht; Test
- [ ] 'jaira worker setup --check' sagt je Punkt, was fehlt, mit dem naechsten Befehl; Test
- [ ] Auf Wunsch laeuft listen nach dem Anmelden von selbst (systemd --user, sonst sagt es, dass es nicht geht)
- [x] docs/COMMANDS.md und core/release/notes/<ID>.md
  proof: docs/COMMANDS.md (worker setup, worker max rows); core/release/notes/NDA9F2.md

## Options

- [ ] brainstorm
- [ ] planning

## Plan

<Steps, in order — filled in by the pre-process step, or by you.>

## Progress
- **2026-12-30 13:29 · Sascha** — Teamlead 2026-12-30: this runs on the person's own computer, which is free for about an hour - commit and push to origin after every step, so another machine can carry on. subagents on sonnet/haiku; blockers only; no PR.
- **2026-12-30 13:31 · Sascha** — decision (worker 2026-12-30), design - no open question, disagree at signoff:
1. Two sides, one command: 'jaira worker setup' on the NEW computer (it will run workers); 'jaira worker setup --send' on the computer used so far. Each prints which computer it is ('this computer: <fingerprint>') and the line for the other one. A --send on a computer set up to run workers, and the reverse, says so and exits non-zero.
2. Resume: no progress file for steps - every run reads the real state (name, remote, keys, confirmed, allowed, max-workers, listener) and does only what is missing. Only the side (run/send) is remembered in the clone's state dir.
3. Code: both sides derive it from both public key words, sorted, slow (iterated SHA-256), shown as XXXX-XXXX-XXXX. A candidate key is an unconfirmed key on one's OWN line of the people list (box.Keys). Several candidates: show the code of each, person picks. 'y' on each side; anything else allows nothing. New side: box.Confirm(own=true) + node.Allow. --send side: box.Confirm(own=true) only, no Allow.
4. Questions on the new computer: the name only where it cannot be told (whoami), and the code. Worker count is NOT asked: set to the suggestion when unset, never overwritten.
5. 'jaira worker max [n]' shows/sets max-workers (settings.Update, >=1); same field on the TUI settings page (the web has no settings page). Suggestion = max(1, min(cores/2, freeGB/2)).
6. Terminal only: atATerminal for setup (not --check) and for 'worker max n'; also refused inside an agent session if jaira already has such a check - reuse, do not invent a second rule.
7. Autostart: 'setup --autostart' writes a systemd --user unit for listen in this clone; no systemd --user: say so, exit non-zero.
8. Without setup --check writing anything: one line per point (name, remote, key, pairing, allowed, max-workers, listener) with the next command; --json too.
- **2026-12-30 13:31 · Sascha** — waiting: in-progress lane agent on haiku (tab) since 14:31
- **2026-12-30 13:42 · Sascha** — Stand 2026-12-30 (Haiku in-progress): committed 45792ce11 'worker max' (settings.Settings.MaxWorkers, internal/cli/workers_setup.go; tests TestSuggestedWorkers, TestSetWorkerLimitKeepsOtherSettings) and 03c3dd62c 'worker setup' + '--send' + '--check' (internal/cli/workers_pair.go; tests TestPairCodeSameOnBothSides, TestWorkerSetupIsPersonOnly). Full internal/cli suite green (349s). OPEN: 8 autostart (systemd --user unit) not written; 4 TUI settings page not done (CLI only); 6 resume is partly by design (every run reads real state) but no test; the reverse refusal (setup on a computer that sends) is not done; 1/2/5/7 not proven end to end on two computers - only pairCode and the terminal refusals are tested; --check also publishes this computer's key to the people list via openStore (existing side effect of opening the board), not stated in the DoD. Next: wire the TUI page or leave as note; write the 2-computer test; then --doing/--done per item with --proof.
