---
id: 01M96TWSNTCYRND7R98XFAAV50
title: "jaira audit: nachweisen, wer was wann abgenommen hat - und entscheidbar machen, ob abgelegte Tickets ins Logbook oder nur auf dem Ref bleiben"
status: ideas
ready: false
creator: Berk
goal: "Sammeln, was ein 'jaira audit' koennen sollte, und klaeren, ob ein Board abgelegte Tickets als Dateien ins Logbook schreibt oder nur auf ihrem Ref haelt."
context: |-
  Anlass: berkc 07.12 - das Logbook (.jaira/logbook/, 260 Dateien) wird von keinem Menschen gelesen; Fable (Note auf HJ25KS, 01.12) fand, dass fast jeder Nutzen auch refs-only geht, weil 'jaira logbook' den Endstand auch auf den Ref schreibt (core/refsync/refsync.go RecordFiled). Echter Mehrwert von Dateien: Unveraenderlichkeit in master (Audit), PR-Diff, normaler Klon ohne refs/jaira.
  Moegliche Inhalte von 'jaira audit' (Ideen, nichts entschieden):
  - wer hat ein Ticket angenommen (accept/--force), wann, mit welchen DoD-Proofs, Review- und Test-Verdict
  - welche Tickets gingen ohne Review, ohne Bughunt, mit --force oder mit offenem DoD durch
  - Commits eines Zeitraums ohne Ticket-ID; Tickets ohne Commits
  - Rueckgaben aus signoff pro Ticket und Person; Ablehnungen mit Grund
  - Export als Bericht (Markdown/CSV) fuer Kunde oder Compliance, pro Milestone oder Zeitraum
  - Integritaet: ein Ref wurde force-gepusht oder geloescht (Vergleich mit snapshot)
  Entscheidung, die das Ticket herbeifuehren soll: Einstellung pro Board, z.B. 'logbook: files | ref', mit Default und Migrationsweg in beide Richtungen.
  Verwandt: HJ25KS (Wissensgraph, Fable-Urteil), N71NVG (Milestones ins Logbook), jaira snapshot.
definition-of-done: "Eine Note listet die Audit-Fragen, die jemand wirklich stellt, mit Quelle der Daten (Ref, Logbook, git log) fuer jede"
tags:
  - cli
blocked-by: []
related: []
commits: []
created-at: 2026-12-06T23:26:44Z
updated-at: 2026-12-06T23:26:44Z
---

# jaira audit: nachweisen, wer was wann abgenommen hat - und entscheidbar machen, ob abgelegte Tickets ins Logbook oder nur auf dem Ref bleiben

## Definition of Done

- [ ] Eine Note listet die Audit-Fragen, die jemand wirklich stellt, mit Quelle der Daten (Ref, Logbook, git log) fuer jede
- [ ] berkc hat entschieden: Board-Einstellung Logbook-Dateien oder nur Ref, mit Default

## Options

- [ ] brainstorm
- [ ] planning

## Plan

<Steps, in order — filled in by the pre-process step, or by you.>

## Progress

