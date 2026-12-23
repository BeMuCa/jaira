---
id: 01MAFQHP8AAP2RF5BVD4ZZG7V8
title: "Cache-Preise in Cockpit und Messung passen zum Modell, das gerade laeuft"
status: critique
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
commits: []
created-at: 2026-12-22T20:37:06Z
updated-at: 2026-12-23T09:43:44Z
updated-by: Sascha
claimed-by: NX2CFP-2049175
claimed-at: 2026-12-23T09:30:20Z
outcome-what: Kalt-Cache-Frage im Cockpit rechnet mit Listenpreis des laufenden Modells und der erkannten Cache-Laufzeit; cost_eq in Cockpit und metrics.sh rechnet Lesen nach Modell und Schreiben nach Laufzeit; beides aus einer Tabelle hooks/prices.ts
outcome-why: "Feste Zahlen (5 Dollar, 1,25, 0,1) passten zu keinem aktuellen Modell: die Warnung nannte zu wenig, Cache-Lesen erschien doppelt so teuer"
outcome-resolves: "DoD 1-7; geprueft: Modellnamen in allen Schreibweisen, unbekanntes Modell, fehlende Laufzeit, alte Zeilen unveraendert, fehlende Tabelle bricht metrics.sh ab"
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
  proof: prices.test.ts 'finds each of its own keys' und 'does not know'; TestLaneEvalCostEq ueber tests/cost-cases.ts
- [x] cost_eq rechnet auch das Schreiben nach Laufzeit (5 Minuten 1,25, eine Stunde 2; ohne Angabe 1,25), pro Antwort mit deren Modell, im Cockpit und in metrics.sh gleich; Test
  proof: hooks/prices.ts costEq, metrics.sh cost_eq; prices.test.ts 'a session on several models', TestLaneEvalCostEq letzter Lauf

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

## After done

- [ ] Von 0E2HAS uebernommen: die Person sieht im installierten Cockpit bei 'Held back:' den Zusatz 'by Haiku'. Die andere Haelfte ist belegt: /cockpit report FYHJ39 nannte am 23.12.2026 claude-haiku-5-5
