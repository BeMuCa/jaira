---
id: 01M8MB3RBZ8V1501SDG0VWPFJ8
title: "Lektionen v1: vorschlagen, von Hand annehmen, veraltete markieren, begrenzt einspeisen"
status: backlog
ready: true
creator: Berk
assignee: Berk
goal: "Ein angenommener Satz aus einem fertigen Ticket erreicht spaetere Lanes als gerahmter Hinweis, ohne dass ein Agent ihn selbst in Kraft setzt."
context: |-
  Was fehlt: Was ein Ticket gelehrt hat, geht heute mit der Sitzung verloren; jaira hat keinen lesson-Befehl.
  Ausloeser: Wunsch von berkc 26.11. und 29.11.2026 - Lernerfolge aus einem Chat global speichern und in jeder neuen Sitzung haben, wie beim Hermes-Agenten, der Skills schreibt; spaeter auch Skripte, Skills, Lane- und Board-Verbesserungen und globale Code-Bausteine.
  Herleitung: Recherche (Downloads/jaira-selbstverbesserung-recherche.md), 3 Haiku-Vorschlaege und eine Opus-Synthese (Downloads/jaira-selbstverbesserung-empfehlung.md, auch ~/.claude/jaira-agent/selfimprove-opus.md). v1 ist nur der kleinste Schritt; Skills/Lanes/Boards/globale Bausteine sind v2/v3, jeweils als Ticket mit menschlichem Ja.
  Risiken laut Recherche: Veralten, falsche Lektionen, Prompt-Aufblaehen, Vergiftung ueber committete Dateien. Schutz in v1: Agent setzt nur 'proposed'; 'accept' braucht --force (Konvention wie jaira reject, exit 3) und die Lektionsdatei steht im PR-Diff.
  Lane-Eingaben werden ueber input-requires gewaehlt (internal/cli/flow.go showForLane); dort haengt 'lessons' an.
  Schon da: ~/.jaira/metrics.csv zaehlt Tokens/Kosten/Dauer je Sitzung (Spalte ticket leer - eigenes Ticket), scripts/lane-eval kann Lektionen an/aus vergleichen.
  Bewusst nicht drin: globale Ebene, Skill-Erzeugung, Wiederholungszaehler, Embeddings.
definition-of-done: "jaira lesson add schreibt .jaira/lessons/<ID>.md mit status: proposed; ueber 300 Zeichen oder Geheimnis-Muster -> Fehler, keine Datei; Test"
tags:
  - gates
blocked-by: []
related:
  - 01M8MV5YBGW40HQ4EFHXE27ZQC
commits: []
created-at: 2026-11-29T19:04:35Z
updated-at: 2026-12-01T00:35:17Z
updated-by: Berk
---

# Lektionen v1: vorschlagen, von Hand annehmen, veraltete markieren, begrenzt einspeisen

## Definition of Done

- [ ] jaira lesson add schreibt .jaira/lessons/<ID>.md mit status: proposed; ueber 300 Zeichen oder Geheimnis-Muster -> Fehler, keine Datei; Test
- [ ] lesson accept|reject ohne --force -> Exit 3; mit --force neuer Status, accept setzt confirmed; retire und ls funktionieren; Test
- [ ] lesson check setzt accepted auf stale bei fehlendem Pfad oder confirmed aelter als 90 Tage, proposed aelter als 30 Tage auf retired; zweiter Lauf aendert nichts; Test
- [ ] show --for-lane liefert bei 'lessons' in input-requires hoechstens 3 accepted, nicht stale Lektionen, Pfad vor Tag, gerahmt mit Quelle und Datum, hoechstens 1 KB; Lanes ohne die Angabe bekommen keine; Test
- [ ] "lessons": "off" in ~/.jaira/settings.json -> keine Lektion in irgendeiner Lane-Eingabe; Test
- [ ] Builtin pre-process und critique nennen lessons; der critique-Prompt fordert zu lesson add auf; Release-Note core/release/notes/<ID>.md
- [ ] Ein lane-eval-Lauf vergleicht mindestens 3 alte Tickets mit und ohne Lektionen: Tokens, Rueckgaben und Richter-Urteil als Note; erst danach werden Lektionen standardmaessig eingespeist

## Options

- [ ] brainstorm
- [ ] planning

## Plan

<Steps, in order — filled in by the pre-process step, or by you.>

## Progress
- **2026-11-29 23:46 · Berk** — Ideen berkc 30.11: (1) Nach jedem Einsatz einer Lektion bewertet der Agent in einer Zeile, ob sie geholfen hat (hilfreich/neutral/falsch); aus den Bewertungen folgt laufend: behalten, ueberarbeiten, entfernen. (2) Bei jedem jaira-Update werden die Lektionen gegen die neue Version geprueft: eine Lektion, die das Update selbst schon loest oder die einem neuen Lane-Prompt widerspricht, wird markiert - damit wir nicht 'verbessern', was eine Lektion schon behoben hat, und keine doppelten Regeln entstehen.
- **2026-11-30 23:12 · Berk** — berkc 01.12: Keine Selbstbewertung des Modells. Eine Lektion wird am Ergebnis gemessen: (a) verschwindet das Problem, fuer das sie geschrieben wurde (weniger Rueckgaben aus critique/testing/signoff zum selben Thema), (b) sinken Tokens pro Lane (braucht E27ZQC), (c) steigt die Qualitaet (weniger Funde in review/bughunt). Messen per lane-eval: dasselbe alte Ticket mit und ohne Lektionen, Kosten (Tokens fuer das Einspeisen) gegen Ersparnis.
