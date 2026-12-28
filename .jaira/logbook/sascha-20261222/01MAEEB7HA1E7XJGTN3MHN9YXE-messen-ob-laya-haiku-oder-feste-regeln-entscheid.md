---
id: 01MAEEB7HA1E7XJGTN3MHN9YXE
title: "Messen, ob laya, Haiku oder feste Regeln entscheiden koennen, welche Worker-Nachricht den Teamlead braucht"
status: done
ready: true
creator: Sascha
assignee: Sascha
goal: "Es liegt eine Messung an echten Nachrichten vor, mit der Alex entscheiden kann, ob und welches kleine Modell im Vorarbeiter sortieren darf."
context: |-
  Niemand weiss, ob ein kleines Modell zuverlaessig erkennt, welche Worker-Nachricht zum Teamlead muss. Uebersieht es eine Frage, wartet ein Worker still, und die Person erfaehrt es nicht.
  Alex traut dem Vorarbeiter (XT42NY) deshalb vorerst keine Antworten zu und will zuerst messen.
  Verglichen werden drei Wege: feste Regeln ohne Modell, Haiku und laya (https://github.com/nandhakishorm/laya).
  laya laeuft lokal, waehlt nur unter festen Antworten, lernt aus Beispielen und kann sich enthalten (abstain). Bisher ist nur die README gelesen.
  Entscheidungen Alex 22.12.2026: Installation ueber uv. Beispiele nur aus alten Sessions dieses Projekts (~/.claude/projects/-home-alex-projects-jaira). Opus markiert einmal, Alex prueft nur die strittigen. laya entscheidet erst echt, wenn die Pruefung bestanden ist und Alex zustimmt.
  Es wird nur gemessen: nichts wird verschickt oder zurueckgehalten.
  Grenze: die Nachrichten sind privat und koennen Namen anderer Projekte enthalten. Sie bleiben auf diesem Rechner ausserhalb des Repos; ins Repo und ans Ticket kommen nur Zahlen und erfundene Beispiele.
definition-of-done: "Beispiele aus alten jaira-Sessions sind gesammelt, doppelte entfernt, und liegen ausserhalb des Repos; Zahl je Klasse steht am Ticket"
tags:
  - cockpit
blocked-by: []
related:
  - 01MAECYV6X7JPTVMR5TYW4KK5T
follows: 01MAECYZV0ETHTYEM3JRXT42NY
commits:
  - f548bc2d0b407edd109643ccf9e0e1832f1f7a05
  - bc7910be084e1e7efdef358ebab7eab01e1b27a9
  - 2471373155225d7597b0cc9a1f42d35e487be666
  - 558561cf99ec29e260f9519cd0b0a95a8c489ad1
created-at: 2026-12-22T08:37:03Z
updated-at: 2026-12-22T09:52:22Z
updated-by: Sascha
claimed-by: NX2CFP-1623447
claimed-at: 2026-12-22T09:22:10Z
question: ""
outcome-what: "docs/WORKER-MESSAGE-EVAL.md: rules, Haiku and laya measured on 260 real worker messages, with a recommendation"
outcome-why: Nobody knew whether a small model misses questions; now there are numbers to decide W4KK5T and XT42NY on
outcome-resolves: "Build the filter with rules and Haiku, no foreman, no laya"
review-summary: "Delta review from 247137315: only docs/WORKER-MESSAGE-EVAL.md changed, by 6 lines. The page now says that laya was told an older rule than Haiku and gives the numbers of a run with the corrected rule. It also separates Haiku's API time from the time of a whole claude call. Both findings of the last review are answered. The whole change is one page: it compares rules, Haiku and laya on 260 old worker messages and recommends a filter that holds a message back only when rules and Haiku both say file it, with no foreman and no laya."
round: 4
back-from: review
back-by: lane
back-count: 1
review-gaps: |-
  note: limit: times vary with load: three whole claude calls here took 4.0 to 6.1 s (the page says 1.6 to 4.3 s in 11 calls) and laya took 0.55 s median (the page says 0.14 to 0.34 s); the recommendation does not rest on them, but W4KK5T should plan for about 6 s per message
  note: limit: the labels come from Opus and the test set is small; the page says so and keeps the cockpit display and the timer as a safety net
  note: limit: the counts of repeated obstacles under "Why no foreman" (11, 5, 2, 22) have no stored script and were not confirmed here
test-verdict: "pass: only two text places in docs/WORKER-MESSAGE-EVAL.md changed since 247137315; go vet RC=0, score.py RC=0; numbers match the bughunt note and 8 timed calls"
hunt-verdict: "pass: stop-after-fix, no hunt in round 4"
review-verdict: "accept: both earlier findings are closed, the result table comes out of the stored data again, and a laya run with a corrected rule leads to the same conclusion (2 missed, 1 waiting, 17 needless; with rules 1, 0, 39)"
review-round: 4
review-verdict-gaps: |-
  note: limit: times vary with load: three whole claude calls here took 4.0 to 6.1 s (the page says 1.6 to 4.3 s in 11 calls) and laya took 0.55 s median (the page says 0.14 to 0.34 s); the recommendation does not rest on them, but W4KK5T should plan for about 6 s per message
  note: limit: the labels come from Opus and the test set is small; the page says so and keeps the cockpit display and the timer as a safety net
  note: limit: the counts of repeated obstacles under "Why no foreman" (11, 5, 2, 22) have no stored script and were not confirmed here
review-check: |-
  1. Run: cd ~/.local/share/jaira-measure/hn9yxe && python3 score.py
  2. Look at the first line: test 260 need 119 waiting 49 questions 36 file 141
  3. Look at the rows rules+haiku-run1, -run2 and -run3: missed 0, 2, 0 and questions 0 in each
  4. Open /home/alex/projects/.worktrees/jaira-hn9yxe/docs/WORKER-MESSAGE-EVAL.md and read only 'Recommendation': it says build the filter, no foreman, no laya
  5. Compare the table 'Result on the 260 test messages' with the output of step 1: the numbers are the same
  6. Decide whether 2 missed of 119 in one of three runs is good enough for the filter W4KK5T
stop-after-fix: "true"
---

# Messen, ob laya, Haiku oder feste Regeln entscheiden koennen, welche Worker-Nachricht den Teamlead braucht

## Definition of Done

- [x] Beispiele aus alten jaira-Sessions sind gesammelt, doppelte entfernt, und liegen ausserhalb des Repos; Zahl je Klasse steht am Ticket
  proof: docs/WORKER-MESSAGE-EVAL.md section Data: 487 messages, 220/0/267; files in ~/.local/share/jaira-measure/hn9yxe
- [x] Opus hat jedes Beispiel markiert: Teamlead noetig, Vorarbeiter reicht, oder nur ablegen; strittige sind getrennt, und Alex hat sie entschieden
  proof: docs/WORKER-MESSAGE-EVAL.md section Data: 73 disputed; note 'decision (Alex 22.12.2026): A2 B1 C1'
- [x] Trainings- und Pruefbeispiele sind getrennt; keine Nachricht desselben Tickets liegt in beiden
  proof: split.py asserts no shared ticket; docs/WORKER-MESSAGE-EVAL.md section Data: 227 train, 260 test
- [x] Regeln, Haiku und laya sind auf denselben Pruefbeispielen gemessen: uebersehene Fragen, unnoetige Weckrufe, Enthaltungen, Zeit, Token
  proof: docs/WORKER-MESSAGE-EVAL.md 'Result on the 260 test messages', both tables; reproduced by score.py
- [x] laya laeuft ueber uv in eigener Umgebung; Installationsschritte, Groesse der Modelldateien und Speicherbedarf stehen am Ticket
  proof: docs/WORKER-MESSAGE-EVAL.md section 'laya setup' and the needs column; ticket note 'laya: uv venv'
- [x] Empfehlung in wenigen Zeilen: welcher Weg, oder keiner; Pflicht ist keine uebersehene Frage, und die Zahl der Pruefbeispiele steht dabei
  proof: docs/WORKER-MESSAGE-EVAL.md section Recommendation; note 'Empfehlung'
- [x] Kein Text aus echten Nachrichten in Commit, Ticket oder Release-Note
  proof: 6-word-overlap check of the doc against all 487 messages: none; no release note, nothing user-visible
- [x] Haiku heisst immer die neueste Haiku-Version (heute 5.5, spaeter die naechste), ueber den Alias statt einer festen Versionsnummer; nie 4.5. Das tatsaechlich benutzte Modell steht im Ergebnis (Entscheidung Alex 22.12.2026)
  proof: haiku.py asks for the alias haiku; modelUsage names claude-haiku-5-5 in all 1040 answers; docs/WORKER-MESSAGE-EVAL.md names it under the time table

## Options

- [ ] brainstorm
- [ ] planning

## Plan

<Steps, in order — filled in by the pre-process step, or by you.>

- [x] collect worker messages from the old main-checkout sessions, drop duplicates, store outside the repo
- [x] write the label rules, let Opus label every message once and flag disputed ones
- [x] split by ticket into train and test, check that no ticket is in both
- [x] Alex decides the disputed messages (question via parent)
- [x] write fixed rules on train only, then freeze them
- [x] install laya with uv in its own environment, read its code for network and remote code first, train on train
- [x] run rules, Haiku (alias, model checked in the answer) and laya on the same test messages
- [x] write numbers and recommendation to docs and ticket, check commit and ticket for private text

## Progress
- **2026-12-22 08:37 · Sascha** — parent session: uds:/run/user/1000/cc-socks/1003991.sock
- **2026-12-22 08:40 · Sascha** — decision: samples = every message another session sent into the teamlead sessions (cross-session-message), incl. full texts read back through cockpit reports in the same session files. task-notifications are left out: background commands and monitors, not workers. Data and scripts with private text live in ~/.local/share/jaira-measure/hn9yxe (mode 700)
- **2026-12-22 08:44 · Sascha** — decision: Gemessen wird binaer mitgelesen: 487 Worker-Nachrichten von 109 Tickets (02.11.-22.12.2026), doppelte raus, liegen in ~/.local/share/jaira-measure/hn9yxe. Opus: 256 Teamlead, 0 Vorarbeiter, 231 ablegen; 73 davon strittig. Split nach Ticket (Hash): 227 Training (51 Tickets), 260 Pruefung (58 Tickets), kein Ticket in beiden.
- **2026-12-22 08:44 · Sascha** — Frage an Alex (73 strittige, drei Muster): A) 36x 'PR ist offen, wartet auf Review/Merge': 1 Teamlead (Recommended, er muss Alex Bescheid sagen und CI beobachten) 2 nur ablegen (Cockpit zeigt PRs selbst). B) 29x 'arbeite weiter, habe aber selbst entschieden / einen alten Fehler gefunden / Umfang gewachsen': 1 nur ablegen (Recommended, steht als Notiz am Ticket, Review prueft es) 2 Teamlead. C) 8x 'warte auf Push/Neustart durch einen Menschen oder komme nicht weiter': 1 Teamlead (Recommended, Worker steht still) 2 Vorarbeiter.
- **2026-12-22 08:44 · Sascha** — waiting: Antwort auf A/B/C (parent) since 09:44; Messlaeufe gehen parallel weiter
- **2026-12-22 08:48 · Sascha** — decision (Alex 22.12.2026): A2 B1 C1. A: 'PR offen, wartet auf Review/Merge' nur ablegen; dem Teamlead gehoert nur, was ein Mensch noch tun oder beantworten muss, PRs und CI zeigt das Cockpit. Enthaelt so eine Nachricht eine Frage, rotes CI oder eine weitere Bitte, geht sie an den Teamlead. B: nur ablegen. C: Teamlead. Auftrag des Teamleads: Opus fand 0 Nachrichten fuer den Vorarbeiter; die Empfehlung sagt, ob es ihn ueberhaupt braucht.
- **2026-12-22 08:59 · Sascha** — Ergebnis (260 Pruefnachrichten, 119 fuer den Teamlead, 49 mit wartender Arbeit, 141 ablegen). Uebersehen/49 wartend/unnoetige Weckrufe/Enthaltungen: Regeln 7/4/26/11; Haiku 5/4/5/0 und im 2. Lauf 7/5/4/0; laya 2/1/16/53; Regeln+Haiku 0/0/29 und 2/1/29. Ausdrueckliche Fragen: keiner uebersah eine (0 von 36). Zeit je Nachricht: Regeln <1 ms, Haiku 0,75 s, laya 0,34 s. Token: Haiku rund 1500 rein, 20 raus, sonst 0. Modell laut Antwort: claude-haiku-5-5 (alle 520 Antworten).
- **2026-12-22 09:00 · Sascha** — Empfehlung: Filter W4KK5T bauen, zurueckhalten nur wenn Regeln UND Haiku 'ablegen' sagen. Vorarbeiter XT42NY nicht bauen: 0 von 487 Nachrichten sind fuer ihn. laya nicht: nicht besser als Haiku, braucht 7,5 GB und GPU. Kein Weg ist nachweislich fehlerfrei (0 von 36 laesst bis 8 % zu), deshalb bleiben Anzeige im Cockpit und Timer Pflicht. Wichtigster Hebel: die Zeile 'needs you:'; seit es sie gibt, 0 von 20 wartenden uebersehen.
- **2026-12-22 09:00 · Sascha** — laya: uv venv --python 3.12 .venv; uv pip install --python .venv/bin/python laya==0.6.0. Umgebung 5,7 GB, Modelldateien 1,8 GB, GPU-Speicher 1,7 GB, RAM 2,4 GB, Training 3,5 min auf 227 Beispielen. Klassen am Ende: 220 Teamlead, 0 Vorarbeiter, 267 ablegen. Einschraenkung: die Regeln schrieb jemand, der beim Sortieren der strittigen auch Pruefnachrichten gesehen hatte.
- **2026-12-22 09:01 · Sascha** — critique: 'needs you:' ist nicht der Hebel (nur 2 von 20 wartenden tragen die Zeile, die Notiz 'Empfehlung' ist darin falsch); 6 der 13 von Regeln oder Haiku uebersehenen Nachrichten stammen von einem Ticket mit Push-Bitten in ein fremdes Repo. laya uebersieht allein weniger als Haiku, Begruendung korrigieren.
- **2026-12-22 09:02 · Sascha** — Korrektur zur Empfehlung: 'needs you:' ist nicht der wichtigste Hebel, nur 2 von 20 wartenden tragen sie. Richtig: spaetere Nachrichten (ab 22.11.) waren leichter, 0 von 20 wartenden uebersehen; wuerde jede Bitte an einen Menschen die Zeile tragen, fingen die Regeln sie immer.
- **2026-12-22 09:02 · Sascha** — waiting: bug hunt (subagent) since 10:02
- **2026-12-22 09:06 · Sascha** — bughunt: change: blocker: docs/WORKER-MESSAGE-EVAL.md:108-111 - class: the listed steps do not repeat the measurement, one step silently returns old results; example: haiku.py skips every id already in haiku.json, so a rerun makes 0 model calls, exits 0 and prints the old claude-haiku-5-5 answers as if the newest Haiku had been measured. Same section: laya_run.py without an argument ends in IndexError (needs 0.8b); score.py ends in FileNotFoundError without haiku-oldrubric.json and haiku-run2.json, and the order names neither haiku2.py nor anything that writes the first; ran: haiku.py with a claude stub in PATH (0 calls, 260 of 260, exit 0), laya_run.py, score.py with each file missing, all in a private copy
- **2026-12-22 09:06 · Sascha** — bughunt: change: blocker: docs/WORKER-MESSAGE-EVAL.md:58,89 - class: a stated number does not match the stored data as the sentence describes it; examples: line 89 says two Haiku runs disagreed on 6 of 260, the files give 7, both by label and by wake/file. Line 58 says from 2026-11-22 on 149 messages, 51 teamlead, 20 waiting, but score.py cuts at 2026-11-22T12:02; the whole day gives 155, 53 and 21. No way misses one of the 21 either, so the conclusion stands, but line 62 (2 of 20) and line 84 (0 in 20) use the same cut; ran: recount over split.json, haiku.json, haiku-run2.json, raw.json; score.py reproduces the result table
- **2026-12-22 09:06 · Sascha** — bughunt: change: docs/WORKER-MESSAGE-EVAL.md:85 - class: a stated condition of the comparison does not match how it was run; example: the doc says Haiku got the same description of the classes as Opus, but labels.json is from 09:42 and rubric.md was changed at 09:53, after the decision on the disputed ones; the reported Haiku runs used the changed text. The doc also leaves out the earlier Haiku run on the same 260 messages with the old text (4 missed, 2 of 49 waiting, 17 needless wakes). Edge: the ranking does not depend on it; read: file times, label.py, haiku.py; ran: score.py (row haiku-oldrubric)
- **2026-12-22 09:06 · Sascha** — hunt report: 3 findings, all change (2 blocker, 1 edge), notes on HN9YXE | docs/WORKER-MESSAGE-EVAL.md read whole, plus the scripts outside the repo that its numbers rest on | not blind: jaira show was run in full before the skill was read, so goal, outcome and notes were seen. Opus labels were not redone, single labels not judged; laya source only searched. laya time is not stable: a second run gave 0.14 s median instead of 0.34 s, cause not checked
- **2026-12-22 09:07 · Sascha** — bughunt: done at bc7910be0 - 3 findings (3 change, 0 pre-existing) in 1 modules, first hunt; concurrency, error paths, input, permissions checked; files: docs/WORKER-MESSAGE-EVAL.md
- **2026-12-22 09:09 · Sascha** — fix after hunt 1: rerun section now two commands that were run (haiku.py refuses an existing file); score.py compares all runs in the folder. Zahlen berichtigt: ab 22.11. ganzer Tag 155/53/21; 3. Haiku-Lauf 4/3/6, mit Regeln 0/0/31; drei Laeufe unterscheiden sich in 6 bis 9 von 260.
- **2026-12-22 09:10 · Sascha** — waiting: bug hunt round 2 (subagent) since 10:10
- **2026-12-22 09:21 · Sascha** — bughunt: change: docs/WORKER-MESSAGE-EVAL.md:87-96 - class: a condition of the comparison that differs between the ways is not stated; example: laya_run.py:7 still tells laya that an open pull request is TEAMLEAD, while the final labels it is trained and scored on say FILE; Haiku's description was updated to that decision, laya's was not, and the doc names only Haiku's. Edge: the conclusion does not depend on it; ran: laya_run.py in a private copy, unchanged (2 missed, 1 of 49 waiting, 16 needless, 53 abstained, as in the doc) and with the corrected description (2, 1, 19, 52; with rules 1, 0, 42)
- **2026-12-22 09:21 · Sascha** — hunt report: 1 finding, change, edge, note on HN9YXE | docs/WORKER-MESSAGE-EVAL.md read as a diff since bc7910be0, plus the scripts outside the repo behind its numbers; result table, late-message counts, run differences and the two rerun commands reproduced (existing file, failed call and is_error refused with exit 1, claude stubbed) | not blind: jaira show was run in full before the skill was read. Haiku itself was not called again; Opus labels not redone. laya median was 0.39 and 0.38 s in my two runs, above the 0.14 to 0.34 s in the doc, cause not checked
- **2026-12-22 09:21 · Sascha** — bughunt: done at 247137315 - 1 findings (1 change, 0 pre-existing) in 1 modules, follow-up hunt; concurrency, error paths, input, permissions checked; files: docs/WORKER-MESSAGE-EVAL.md
- **2026-12-22 09:21 · Sascha** — waiting: review (fresh agent, own tab) since 10:21
- **2026-12-22 09:23 · Sascha** — review: done at 247137315
- **2026-12-22 09:23 · Sascha** — review: fix-now: 1) docs/WORKER-MESSAGE-EVAL.md "How far to trust it" does not say that laya was told the old rule (an open pull request is for the teamlead) while the final labels say file; add one line: only Haiku got the corrected text, a rerun with it gave 2 missed, 1 waiting, 19 needless, and with the rules 1, 0, 42, so the conclusion stands. 2) docs/WORKER-MESSAGE-EVAL.md time table: the 0.75 to 0.81 s for Haiku is only the API time (duration_api_ms in haiku.py); a whole claude -p call took 2.7 to 4.3 s in three calls here; name it API time and add the whole call, W4KK5T pays the whole call
- **2026-12-22 09:24 · Sascha** — fix-now beide geschlossen: laya-Beschreibung und Dauer eines ganzen claude-Aufrufs (selbst gemessen 1,6-2,0 s in 8 Aufrufen, Review 2,7-4,3 s in 3). stop-after-fix gesetzt: nur wenige Zeilen Text, kein Code.
- **2026-12-22 09:25 · Sascha** — waiting: review round 2 (new fresh agent) since 10:25
- **2026-12-22 09:32 · Sascha** — review: laya with my own wording of the corrected rule, in a private copy that is deleted again: 2 missed, 1 waiting, 17 needless, 55 abstained; with rules 1, 0, 39. Same conclusion as the page (19 and 42 with the hunt's wording).
- **2026-12-22 09:32 · Sascha** — review: done at 558561cf9
- **2026-12-22 09:33 · Sascha** — report: docs/WORKER-MESSAGE-EVAL.md: Regeln, Haiku, laya an 260 Nachrichten gemessen; Empfehlung Filter aus Regeln+Haiku, kein Vorarbeiter, kein laya | signoff, context 249k of 1000k, cache warm 60 min after last answer; Branch gepusht, kein PR | offen fuer Alex: reichen 2 uebersehene von 119 in einem von drei Laeufen, und XT42NY streichen
- **2026-12-22 09:49 · Sascha** — Accepted from signoff: angenommen:
- note: limit: times vary with load: three whole claude calls here took 4.0 to 6.1 s (the page says 1.6 to 4.3 s in 11 calls) and laya took 0.55 s median (the page says 0.14 to 0.34 s); the recommendation does not rest on them, but W4KK5T should plan for about 6 s per message
- note: limit: the labels come from Opus and the test set is small; the page says so and keeps the cockpit display and the timer as a safety net
- note: limit: the counts of repeated obstacles under "Why no foreman" (11, 5, 2, 22) have no stored script and were not confirmed here
- **2026-12-22 09:49 · Sascha** — cockpit: accepted by the person, signoff -> done
