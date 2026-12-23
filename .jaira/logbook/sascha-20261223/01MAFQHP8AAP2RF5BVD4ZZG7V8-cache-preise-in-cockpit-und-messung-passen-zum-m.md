---
id: 01MAFQHP8AAP2RF5BVD4ZZG7V8
title: "Cache-Preise in Cockpit und Messung passen zum Modell, das gerade laeuft"
status: done
ready: true
creator: Sascha
assignee: Sascha
goal: "Cockpit und Messskripte rechnen Cache-Kosten mit den Preisen des Modells und der Cache-Laufzeit, die wirklich benutzt werden, statt mit festen Zahlen."
context: |-
  Was falsch ist: die Warnung vor einem kalten Cache nennt zu wenig. Sie rechnet mit 5 Dollar je Million Token und Faktor 1,25 fuers Schreiben. Claude Opus 5.6 kostet 4 Dollar, und ein Eintrag mit einer Stunde Laufzeit kostet Faktor 2: also 8 statt 6,25 Dollar je Million.
  Wo: core/mod/builtin/jaira-cockpit/hooks/cache.ts, guard() ('* 1.25 *'), und .claude-plugin/plugin.json, usdPerMTok, Standard 5.
  Das Zweite: cost_eq in scripts/lane-eval/metrics.sh (Zeilen 28 und 68) nimmt fuers Lesen aus dem Cache Faktor 0,1. Bei Opus 5.6 und 5.5 und Sonnet 5.6 ist es 0,05, bei Fable 5.2 0,025. Lesen erscheint damit doppelt so teuer, und Vergleiche langer gegen kurze Sitzungen sind verzerrt.
  Ausloeser: Durchsicht nach dem Erscheinen von Opus 5.6, 22.12.2026. Modellnamen selbst sind kein Problem, jaira benutzt Aliase.
  Quelle der Preise: die Preis- und Prompt-Caching-Seite von Anthropic; vor dem Bau dort nachsehen, nicht aus diesem Text abschreiben.
  Baut auf 0E2HAS auf, das dieselbe Datei cache.ts aendert.
definition-of-done: "Die Warnung im Cockpit rechnet mit dem Eingabepreis des laufenden Modells und dem Schreibfaktor der erkannten Cache-Laufzeit (5 Minuten 1,25, eine Stunde 2); Test"
tags:
  - cockpit
blocked-by: []
related: []
commits:
  - 792276c839f20331a1a9f6d06bcb2e8e97c52d8e
  - 1fead7211e33b7071044401496c37ae0ce6fc68c
created-at: 2026-12-22T20:37:06Z
updated-at: 2026-12-23T10:59:07Z
updated-by: Sascha
claimed-by: NX2CFP-3170469
claimed-at: 2026-12-23T10:05:21Z
outcome-what: Kalt-Cache-Frage im Cockpit rechnet mit Listenpreis des laufenden Modells und der erkannten Cache-Laufzeit; cost_eq in Cockpit und metrics.sh rechnet Lesen nach Modell und Schreiben nach Laufzeit; beides aus einer Tabelle hooks/prices.ts
outcome-why: "Feste Zahlen (5 Dollar, 1,25, 0,1) passten zu keinem aktuellen Modell: die Warnung nannte zu wenig, Cache-Lesen erschien doppelt so teuer"
outcome-resolves: "DoD 1-7; geprueft: Modellnamen in allen Schreibweisen, unbekanntes Modell, fehlende Laufzeit, alte Zeilen unveraendert, fehlende Tabelle bricht metrics.sh ab"
review-summary: "Das Cockpit fragt vor dem Senden in einen kalten Cache jetzt mit einem Betrag, der zum laufenden Modell passt: Listenpreis des Modells mal 2 bei einer Stunde Cache-Laufzeit, mal 1,25 bei fuenf Minuten. Die Laufzeit meldet Claude Code selbst. Ein selbst gesetztes usdPerMTok geht vor; bei einem unbekannten Modell rechnet es mit 5 Dollar und sagt das dazu. cost_eq in ~/.jaira/metrics.csv und in scripts/lane-eval/metrics.sh zaehlt jede Antwort mit dem Lesefaktor ihres Modells und dem Schreibfaktor ihrer Laufzeit. Alle Zahlen stehen in einer Tabelle, hooks/prices.ts, die beide lesen, und eine gemeinsame Fallliste prueft beide. Alte Zeilen bleiben stehen."
review-gaps: |-
  note: limit: Fast Mode (doppelter Preis) zaehlt nicht mit, weil Claude Code das einem Mod nicht meldet; steht so in hooks/prices.ts
  note: limit: der hoehere Preis von Haiku 5.5 ueber 100.000 Token gilt nur fuer den Betrag in der Warnung, nicht fuer cost_eq; steht so in docs/LANE-EVAL.md
  note: elsewhere: hooks/register.tsx session.end - totals wird nie zurueckgesetzt, nach /clear zaehlt die naechste Zeile in metrics.csv die alte Sitzung noch einmal mit; vor diesem Ticket da, new ticket
  note: elsewhere: hooks/register.tsx writeMetrics - liest und schreibt ~/.jaira/metrics.csv ohne Sperre, und jeder Lesefehler gilt als leere Datei; zwei zugleich endende Sitzungen verlieren eine Zeile, ein Lesefehler die ganze Historie; vor diesem Ticket da, new ticket
test-verdict: "pass: Runde 2: claude plugin test 1168 gruen (RC=0), go test scripts, core/mod, core/shipped gruen, Runde 1 voller go test -race gruen (RC=0); DoD 1-7 im Baum geprueft; metrics.sh auf echtem Opus-5.6-Transkript 162840 wie von Hand gerechnet, ohne oder mit leerer Preistabelle Exit 1 und alte metrics.csv unveraendert; turn.step live mit claude -p: zwei Antworten, Summe gleich dem Zug; das Schreiben von metrics.csv selbst ist nicht geaendert"
hunt-verdict: "pass: bughunt done at 1fead7211, 0 change, 0 pre-existing; aus Runde 1 bleiben 2 pre-existing als Notiz fuer die Person (/clear zaehlt doppelt, gleichzeitiges Schreiben von metrics.csv)"
round: 2
back-from: testing
back-by: lane
back-count: 1
review-verdict: "accept: DoD 1-7 erfuellt, kein Defekt in der Aenderung gefunden; alle Preise am 23.12.2026 gegen die Preisseite geprueft"
review-round: 2
review-check: |-
  1. cd /home/alex/projects/.worktrees/jaira-zzg7v8
  2. claude plugin test core/mod/builtin/jaira-cockpit 2>&1 | grep -E "names what the write costs|pass$|fail$" - vier Zeilen (pass) "names what the write costs", darunter 0 fail. Dauert gut eine Minute. Die Tests vergleichen den Text der Frage: 400.000 Token auf Opus 5.6 kosten 3,20 Dollar bei einer Stunde und 2,00 Dollar bei fuenf Minuten.
  3. go test -count=1 ./scripts -run TestLaneEvalCostEq - Ausgabe beginnt mit ok: metrics.sh rechnet jeden Fall wie das Cockpit.
  4. https://platform.claude.com/docs/en/about-claude/pricing oeffnen und die Zeile Opus 5.6 ansehen: Input 4 Dollar, 1h Cache Write 8 Dollar. Dieselbe 4 steht bei claude-opus-5-6 in core/mod/builtin/jaira-cockpit/hooks/prices.ts.
  Die Frage selbst laesst sich nicht schnell von Hand ausloesen: der Cache muss auf einem Abo erst eine Stunde kalt werden.
review-verdict-gaps: |-
  note: limit: Fast Mode (doppelter Preis) zaehlt nicht mit, weil Claude Code das einem Mod nicht meldet; steht so in hooks/prices.ts
  note: limit: der hoehere Preis von Haiku 5.5 ueber 100.000 Token gilt nur fuer den Betrag in der Warnung, nicht fuer cost_eq; steht so in docs/LANE-EVAL.md
  note: elsewhere: hooks/register.tsx session.end - totals wird nie zurueckgesetzt, nach /clear zaehlt die naechste Zeile in metrics.csv die alte Sitzung noch einmal mit; vor diesem Ticket da, new ticket
  note: elsewhere: hooks/register.tsx writeMetrics - liest und schreibt ~/.jaira/metrics.csv ohne Sperre, und jeder Lesefehler gilt als leere Datei; zwei zugleich endende Sitzungen verlieren eine Zeile, ein Lesefehler die ganze Historie; vor diesem Ticket da, new ticket
---

# Cache-Preise in Cockpit und Messung passen zum Modell, das gerade laeuft

## Definition of Done

- [x] Die Warnung im Cockpit rechnet mit dem Eingabepreis des laufenden Modells und dem Schreibfaktor der erkannten Cache-Laufzeit (5 Minuten 1,25, eine Stunde 2); Test
  proof: hooks/cache.ts guard + hooks/prices.ts writeCost; board.test.ts 'names what the write costs: the running model, an hour|five minutes'
- [x] Ein von der Person gesetztes usdPerMTok gilt weiter vor der Tabelle; ein unbekanntes Modell zeigt keinen falschen Betrag, sondern faellt auf einen dokumentierten Standard zurueck; Test
  proof: hooks/prices.ts writeCost, plugin.json ohne default; board.test.ts 'names what the write costs: the person's own price|a model it does not know'
- [x] Die Preise stehen an einer Stelle mit Quelle und Datum, das Messskript und das Cockpit widersprechen sich nicht; Test
  proof: hooks/prices.ts PRICES (source, checked); metrics.sh liest dieselbe Tabelle; tests/cost-cases.ts gilt fuer prices.test.ts und TestLaneEvalCostEq
- [x] cost_eq in scripts/lane-eval rechnet das Lesen aus dem Cache nach Modell; alte Zeilen in metrics.csv werden nicht umgeschrieben, und die Doku sagt, ab wann die neue Rechnung gilt; Test
  proof: scripts/lane-eval/metrics.sh cost_eq; TestLaneEvalCostEq; board.test.ts 'a new row leaves the rows before it as they were'; docs/LANE-EVAL.md 'since 2026-12-23 (ZZG7V8)'
- [x] Release-Note in core/release/notes/<ID>.md
  proof: core/release/notes/ZZG7V8.md
- [x] Modellnamen in allen Schreibweisen (Datum am Ende, [1m], Bedrock-Vorsatz, unbekannt, leer) werden im Cockpit und in metrics.sh gleich aufgeloest; Test
  proof: prices.test.ts 'finds each of its own keys' (auch 5.6 mit Punkt) und 'does not know'; TestLaneEvalCostEq ueber tests/cost-cases.ts
- [x] cost_eq rechnet auch das Schreiben nach Laufzeit (5 Minuten 1,25, eine Stunde 2; ohne Angabe 1,25), pro Antwort mit deren Modell, im Cockpit und in metrics.sh gleich; Test
  proof: hooks/register.tsx turn.step -> prices.ts costEq, metrics.sh cost_eq; board.test.ts 'a turn that changes models counts each answer at its own', TestLaneEvalCostEq letzter Lauf

## Options

- [ ] brainstorm
- [ ] planning

## Plan

<Steps, in order — filled in by the pre-process step, or by you.>

- [x] prices.ts: eine Tabelle mit Quelle und Datum, Modellmuster, Schreib- und Lesefaktoren
- [x] cache.ts/register.tsx: guard mit laufendem Modell und erkannter Laufzeit, usdPerMTok ohne Vorgabewert
- [x] metrics.ts und metrics.sh: cost_eq pro Antwort aus derselben Tabelle
- [x] Tests im Mod und Go-Test fuer metrics.sh
- [x] Doku (README, LANE-EVAL) und Release-Note

## Progress
- **2026-12-23 09:29 · Sascha** — teamlead 2026-12-23: 0E2HAS ist gemergt (PR #297), der Branch geht von upstream/master ab. TTL und Ablauf kommen seit 0E2HAS aus $.session.usage().promptCache, darauf aufbauen. Fuer die Pruefung nach done: kein Test im Weg, die Person sieht nur nach. Volle Testlaeufe einzeln: flock -o -w 1200 -E 75 /tmp/claude-1000/locks/heavy-tests.lock nice -n 10 <befehl>.
- **2026-12-23 09:30 · Sascha** — parent session: uds:/run/user/1000/cc-socks/4072.sock
- **2026-12-23 09:37 · Sascha** — Entscheidungen (aus Code und Quelle geklaert, keine offene Frage an die Person):
- Preise am 23.12.2026 auf platform.claude.com/docs/en/about-claude/pricing und .../prompt-caching nachgesehen; Zahlen im Kontext stimmen. Haiku 5.5 kostet ueber 100.000 Token Prompt das Fuenffache, das kommt mit in die Tabelle.
- Die Tabelle liegt in hooks/prices.ts: ein Mod darf kein .json importieren (claude plugin validate lehnt es ab). Ihr Rumpf ist gueltiges JSON, metrics.sh schneidet ihn heraus.
- usdPerMTok verliert den Vorgabewert 5 im Manifest: sonst kommt immer 5 an, und gesetzt ist von nicht gesetzt nicht zu unterscheiden. Ohne Wert liefert Claude Code '' (geprueft mit 2.1.357).
- Unbekanntes Modell: 5 Dollar je Million wie bisher, und die Frage sagt dazu, dass der Preis des Modells unbekannt ist. Lesefaktor dort 0,1, die Regel von Anthropic fuer alle uebrigen Modelle.
- $.session.model() liefert die volle Id (claude-haiku-5-5), auch bei Alias.
- Laufzeit kommt aus usage().promptCache.ttl, sonst wie bisher aus rateLimits.
- Bekannte Grenze: Fast Mode (doppelter Preis) sagt Claude Code einem Mod nicht.
- **2026-12-23 09:44 · Sascha** — waiting: full go test -race and the bug hunt (subagent) since 10:44
- **2026-12-23 09:52 · Sascha** — bughunt: change: blocker: core/mod/builtin/jaira-cockpit/hooks/prices.ts:22 (PRICES.model, used by priceOf and by scripts/lane-eval/metrics.sh cost_eq) - class: a model id whose minor version is not joined by "-" matches the key of the major version, because the lookahead (?![0-9]) only forbids a digit; it is then priced as a KNOWN model (isGuess false), not as an unknown one. Example: gateway spellings "claude-opus-5.6" and "anthropic/claude-opus-5.6" resolve to claude-opus-5 (5 dollars, read 0.1 instead of 4 and 0.05); "claude-opus-4.6" resolves to claude-opus-4 (15 instead of 5 dollars). The guard says "about $12.00" for 400k tokens on claude-opus-4.6 with an hour cache, right is $4.00, without the "price is not known" words; metrics.sh counts 10000 instead of 5000 for 100k cache reads on claude-opus-5.6. ran: scratch copy of the mod, guard test with w.runs = claude-opus-4.6; bash scripts/lane-eval/metrics.sh on a made transcript. Not checked: which gateways really hand such an id to Claude Code
- **2026-12-23 09:52 · Sascha** — bughunt: change: blocker: core/mod/builtin/jaira-cockpit/hooks/register.tsx:3296 with hooks/metrics.ts:34 - class: a turn whose answers came from more than one model is counted whole at the last one; cost_eq in ~/.jaira/metrics.csv then differs from metrics.sh, which counts every answer at its own model. The usage of turn.complete is the sum of all responses of the turn, its model is the last response only (doc of TurnUsage in the claude-code types, 2.1.357: "A turn's counts are its responses' summed; its model is the last response's"). Example: a turn reads 10M cached tokens on claude-fable-5-2 and its last response falls back to claude-opus-5: 1000000 instead of about 250000. Only with a model change inside a turn (fallback, /model while it runs), so rare. The test "a session on several models" gives one model per turn and does not see it. read: types and call path, no live turn with a fallback run
- **2026-12-23 09:52 · Sascha** — bughunt: pre-existing: core/mod/builtin/jaira-cockpit/hooks/metrics.ts:35 - class: peak_context takes the usage of a whole turn, summed over all its responses, for the context of the last response; every turn with more than one response is too high. Example: 1584 of 3388 rows in a real ~/.jaira/metrics.csv have a peak above 1000000, more than any context window; the ticket pane shows it as "peak ...k", and metrics.sh counts the last answer alone, so the two columns do not compare. blame: 86da7c4354 (before the ticket); ran: awk over metrics.csv, types of TurnUsage read
- **2026-12-23 09:52 · Sascha** — bughunt: pre-existing: core/mod/builtin/jaira-cockpit/hooks/register.tsx:3078-3098 (writeMetrics), session.end at 3330 - class: totals and startedAt are never reset when a session ends but the process goes on; example: /clear raises session.end with reason clear, no session.start follows, and the row of the next session holds the tokens, cost_eq, tools and time of the one before again. blame: 86da7c4354 (before the ticket); ran: scratch test, one turn, end(clear), one turn, end(other): second row 200,4000,1000,40 instead of 100,2000,500,20
- **2026-12-23 09:52 · Sascha** — bughunt: pre-existing: core/mod/builtin/jaira-cockpit/hooks/register.tsx:3081-3098 (writeMetrics) - class: read-modify-write of ~/.jaira/metrics.csv without a lock, and any failed read is taken for "no file yet". Examples: two sessions that end at once both read the same file and the later write drops the other row; a file $.fs.read refuses (over 4 MiB by its doc, or an I/O error) is overwritten with the header and one row, the whole history gone. blame: 86da7c4354 (before the ticket); read: code and the FsRead doc in the claude-code types, not run
- **2026-12-23 09:52 · Sascha** — hunt report: 5 findings, 2 of them change (both blocker by the rule: a wrong result), all as notes on ZZG7V8 | read whole: prices.ts, cache.ts, metrics.ts, register.tsx, plugin.json, metrics.sh, lane_eval_metrics_test.go, cost-cases.ts, prices.test.ts, the release note; read as a diff only: README.md, docs/LANE-EVAL.md, texts.ts, board.test.ts, shipped.sha256 (by its test). Price table compared with the pricing page of 23.12.2026: every row matches. claude plugin test 1157 pass, TestLaneEvalCostEq ok | not checked: a live turn with a model fallback, a live gateway with a dotted model id, two sessions ending at once. The hunter saw the ticket text (jaira show in full) before the role was loaded, so this was not a hunt blind to the story
- **2026-12-23 09:53 · Sascha** — bughunt: done at 792276c83 - 5 findings (2 change, 3 pre-existing) in 15 files, first hunt; concurrency, error paths, input, permissions checked; files: README.md core/mod/builtin/jaira-cockpit/.claude-plugin/plugin.json core/mod/builtin/jaira-cockpit/hooks/cache.ts core/mod/builtin/jaira-cockpit/hooks/metrics.ts core/mod/builtin/jaira-cockpit/hooks/prices.ts core/mod/builtin/jaira-cockpit/hooks/register.tsx core/mod/builtin/jaira-cockpit/hooks/texts.ts core/mod/builtin/jaira-cockpit/tests/board.test.ts core/mod/builtin/jaira-cockpit/tests/cost-cases.ts core/mod/builtin/jaira-cockpit/tests/prices.test.ts core/release/notes/ZZG7V8.md core/shipped/shipped.sha256 docs/LANE-EVAL.md scripts/lane-eval/metrics.sh scripts/lane_eval_metrics_test.go
- **2026-12-23 09:57 · Sascha** — Runde 2, beide change-Funde der Bug-Suche behoben: (1) Modell-Id: Version auch mit Punkt; nach dem Schluessel sind nur bekannte Endungen erlaubt (Datum, [1m], @, :, -v1, -latest), alles andere gilt als unbekannt und die Frage sagt es. (2) Verbrauch zaehlt jetzt pro Antwort (turn.step) statt pro Zug. Live mit claude -p geprueft: zwei Antworten, je eigenes Modell und eigene Laufzeit-Aufteilung, Summe gleich dem Zug. Nebenbei behoben: peak_context (Fund pre-existing metrics.ts:35), der Wert ist jetzt die letzte Antwort allein. Offen fuer die Person: /clear zaehlt die alte Sitzung noch einmal, und zwei gleichzeitig endende Sitzungen koennen eine Zeile in metrics.csv verlieren - beides vor diesem Ticket da.
- **2026-12-23 09:58 · Sascha** — waiting: second bug hunt (subagent) since 10:58
- **2026-12-23 10:04 · Sascha** — hunt report: 0 findings in the changes since 792276c83 | no file read whole this round (no new file); read as a diff: metrics.ts, prices.ts, register.tsx (turn.step, turn.complete), board.test.ts, cost-cases.ts, prices.test.ts, the release note, metrics.sh; shipped.sha256 only by its test. claude plugin test 1168 pass, go tests of scripts (LaneEval), core/shipped, core/mod, core/release ok; 14 model ids resolve the same in the table's pattern under node and jq | not checked: a live turn with a model fallback or an interrupted answer (only the claude-code types 2.1.357 read), a live gateway with a dotted id. The hunter saw the ticket text (jaira show in full) before the role was loaded, so this was not a hunt blind to the story
- **2026-12-23 10:04 · Sascha** — bughunt: done at 1fead7211 - 0 findings (0 change, 0 pre-existing) in 8 files read as a diff, follow-up hunt since 792276c83; concurrency, error paths, input, permissions checked; files: README.md core/mod/builtin/jaira-cockpit/.claude-plugin/plugin.json core/mod/builtin/jaira-cockpit/hooks/cache.ts core/mod/builtin/jaira-cockpit/hooks/metrics.ts core/mod/builtin/jaira-cockpit/hooks/prices.ts core/mod/builtin/jaira-cockpit/hooks/register.tsx core/mod/builtin/jaira-cockpit/hooks/texts.ts core/mod/builtin/jaira-cockpit/tests/board.test.ts core/mod/builtin/jaira-cockpit/tests/cost-cases.ts core/mod/builtin/jaira-cockpit/tests/prices.test.ts core/release/notes/ZZG7V8.md core/shipped/shipped.sha256 docs/LANE-EVAL.md scripts/lane-eval/metrics.sh scripts/lane_eval_metrics_test.go
- **2026-12-23 10:04 · Sascha** — waiting: review (fresh agent) since 11:04
- **2026-12-23 10:10 · Sascha** — review: done at 1fead7211
- **2026-12-23 10:10 · Sascha** — report: Kalt-Cache-Warnung und cost_eq rechnen mit Modell und Cache-Laufzeit aus einer Tabelle (hooks/prices.ts); peak_context stimmt jetzt auch | signoff, context 245k of 1000k, cache warm 60 min | offen: Annahme durch die Person; 2 Notizen vor diesem Ticket da (/clear zaehlt doppelt, metrics.csv ohne Sperre), kein Ticket angelegt; After-done-Punkt 'by Haiku' ansehen
- **2026-12-23 10:50 · Sascha** — Accepted from signoff: angenommen:
- note: limit: Fast Mode (doppelter Preis) zaehlt nicht mit, weil Claude Code das einem Mod nicht meldet; steht so in hooks/prices.ts
- note: limit: der hoehere Preis von Haiku 5.5 ueber 100.000 Token gilt nur fuer den Betrag in der Warnung, nicht fuer cost_eq; steht so in docs/LANE-EVAL.md
- note: elsewhere: hooks/register.tsx session.end - totals wird nie zurueckgesetzt, nach /clear zaehlt die naechste Zeile in metrics.csv die alte Sitzung noch einmal mit; vor diesem Ticket da, new ticket
- note: elsewhere: hooks/register.tsx writeMetrics - liest und schreibt ~/.jaira/metrics.csv ohne Sperre, und jeder Lesefehler gilt als leere Datei; zwei zugleich endende Sitzungen verlieren eine Zeile, ein Lesefehler die ganze Historie; vor diesem Ticket da, new ticket
- **2026-12-23 10:50 · Sascha** — cockpit: accepted by the person, signoff -> done

## After done

- [-] Von 0E2HAS uebernommen: die Person sieht im installierten Cockpit bei 'Held back:' den Zusatz 'by Haiku'. Die andere Haelfte ist belegt: /cockpit report FYHJ39 nannte am 23.12.2026 claude-haiku-5-5
  proof: uebergeben an DY4JXP, das dieselbe Anzeige umbaut; der Blick der Person steht noch aus
