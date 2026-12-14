---
id: 01M67K72RDJY2N2R2KQGATDG74
title: "Eine Lane kann von mehreren Agenten gleichzeitig bearbeitet werden (Schwarm), parallel wenn der Speicher reicht, sonst nacheinander"
status: done
ready: true
creator: berkc
assignee: Berk
goal: "Eine Lane laesst sich mit N Agenten eines Modells besetzen (z.B. 5x Haiku in critique), deren Ergebnisse zusammengefuehrt werden, damit ein guenstiges Modell durch Menge an Qualitaet gewinnt."
context: |-
  Idee von berkc am 31.10.2026 (Punkt 7): 'if i set haiku as agent for my critique lane, it should be possible to instead call 5 haikus to run the lane ... Maybe even make it so they run in parallel if the ram allows it, but runs them back to back if not enough ram.'
  Offen: wie werden N Ergebnisse vereint (Vereinigung der Befunde, Mehrheit, ein Zusammenfasser)? Passt besonders zu lesenden Lanes (critique, review), kaum zu in-progress (N Agenten im selben Worktree kollidieren).
  Verwandt: CXH98W (Modell + Effort je Lane/Tier).
definition-of-done: "Brainstorm: welche Lanes, wie zusammenfuehren, Speicher-/Parallel-Regel, Kosten gegen Nutzen"
tags:
  - concurrency
blocked-by: []
related:
  - 01M658C7SP4V29E95574CXH98W
commits:
  - 71f812811bd997015ae675670c35cb4dbceefa15
  - f1ee778db036daa4b03eb05e47b93c9bf6dfbd9e
  - 7f954667c2977cde8f45772b18b66e43d6751bab
  - 0cfd45fd17b5e72979c8ff7ec7c8b8fda5a833b8
created-at: 2026-10-30T23:44:42Z
updated-at: 2026-12-14T00:09:24Z
updated-by: Berk
question: "ATDG74 (Schwarm je Lane) ist durch FSPJP9 (agents: N) und WFHPZT (+/- im Graph) gebaut, beide warten auf dich. Was soll mit ATDG74 passieren? A) ablegen, sobald FSPJP9 und WFHPZT angenommen sind - nichts mehr bauen (kostet nichts). B) wie A, plus ein neues Ticket: mit lane-eval messen, ob 5x cheap in critique mehr findet als 1x strong (ein Messlauf, etwa ein Abend Tokens). C) jaira startet die N Agenten selbst und prueft den Speicher im Binary (bricht 'kein Runner', nicht empfohlen). Empfehlung: A."
---

# Eine Lane kann von mehreren Agenten gleichzeitig bearbeitet werden (Schwarm), parallel wenn der Speicher reicht, sonst nacheinander

## Definition of Done

- [x] Brainstorm: welche Lanes, wie zusammenfuehren, Speicher-/Parallel-Regel, Kosten gegen Nutzen
  proof: Brainstorm-Notiz Teamlead 2026-11-30 am Ticket; FSPJP9 71f812811, WFHPZT feat/wfhpzt

## Options

- [ ] brainstorm
- [ ] planning

## Plan

<Steps, in order — filled in by the pre-process step, or by you.>

## Progress
- **2026-11-30 01:57 · Berk** — Brainstorm (Teamlead, 2026-11-30). Stand am Code: die Idee ist gebaut, aber nicht gemergt. FSPJP9 (human, Commit 71f812811, Zweig feat/fspjp9): Schluessel agents: N (1-9) in der Lane-Datei, abgelehnt auf Lanes mit outcome-what oder plan, show --for-lane gibt ihn aus. Die Skills jaira-worker und jaira-role-lane sagen: N Leser, vor jedem Start free -h, unter 2 GiB nacheinander, nie mehr als 4 zugleich, Befunde vereinigen, jeden am Code pruefen, EIN Ergebnis und EIN Verdict, keine Mehrheit (gelesen auf feat/wfhpzt, jaira-worker/SKILL.md Zeile 336-343). WFHPZT (signoff, Zweig feat/wfhpzt): + und - in der Compact View schreiben agents in die Lane-Datei, t das Tier. Damit sind alle vier Punkte der DoD beantwortet: welche Lanes = lesende (critique, testing, review); zusammenfuehren = Vereinigung plus Pruefung am Code; Speicher = Regel im Skill-Text, jaira startet nichts; '5x Haiku' = agents: 5 plus model-tier cheap.
Was uebrig ist: (1) die offene Frage an FSPJP9 (optimize schreibt, liefert aber nur review-gaps, der Check sieht es nicht) - liegt schon bei Berk, hier nicht doppelt. (2) Kosten gegen Nutzen ist nicht gemessen: ob 5x cheap in critique mehr findet als 1x strong, weiss niemand; N Agenten kosten N-mal Tokens.
Wege: A) nichts mehr bauen, ATDG74 ablegen sobald FSPJP9 und WFHPZT angenommen sind. Kostet nichts. B) wie A, dazu ein eigenes Ticket, das mit dem Skill lane-eval (docs/LANE-EVAL.md) 1x strong gegen 5x cheap in critique auf den Golden-Tickets misst. Kostet einen Messlauf (Tokens, etwa ein Abend), gibt eine Zahl statt einer Vermutung. C) jaira startet und zaehlt die N Agenten selbst und prueft den Speicher im Binary. Bricht 'kein Daemon, kein Runner' und waere ein anderes Projekt - nicht empfohlen.
Empfehlung: A. B nur, wenn Berk den Schwarm wirklich nutzen will. Ob die Idee damit erledigt ist, entscheidet Berk - deshalb human. Nicht geprueft: ob ein Worker die Skill-Regel bei agents > 1 in einem echten Lauf einhaelt (kein Lauf gemacht).
- **2026-12-14 00:09 · Berk** — Berk accepted in the chat on 14.12.2026 (option A: file it): built by FSPJP9 (agents: N; 71f812811, f1ee778db) and WFHPZT (tier/agents in the graph; 7f954667c, 0cfd45fd1). Claude executed the move and filed it on feat/wfhpzt.
