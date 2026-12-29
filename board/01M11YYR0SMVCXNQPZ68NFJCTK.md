---
id: 01M11YYR0SMVCXNQPZ68NFJCTK
title: "Ein Schema sagt, was eine Lane-Datei setzen darf"
status: backlog
ready: false
creator: BeMuCa
goal: "Wer eine Lane schreibt, hat eine Stelle, die jedes Feld nennt, was es bedeutet, was erlaubt ist und was fehlt"
context: |-
  Berk am 27.08.: ein Schema fuer die Lane-Erstellung - Eingabe, Ausgabe, Beschreibung fuer das Modell, wann die Lane aufgerufen wird ('wenn das Modell eine Frage an den Nutzer hat'), was danach kommt (critique -> in-progress bei Kritik), der Prompt zusaetzlich zur Eingabe.

  Was heute da ist, verstreut: core/lane/lane.go parse() liest ~20 Frontmatter-Felder (id, name, after, precedence, agentic, model-tier, input-requires, output-produces, requires-question, requires-outcome, requires-human-exit, requires-option, rejects-to, requires-specified, terminal, description, creator ...) und der Markdown-Body ist der Prompt. 'jaira lanes template' druckt ein kommentiertes Skelett. 'jaira lanes show' zeigt den Vertrag einer Lane. Validierung: nur ein Teil (agentic braucht model-tier, rejects-to muss aufloesen).

  Was fehlt: eine einzige, vollstaendige Beschreibung - welche Felder es gibt, Typ, Pflicht/optional, Wechselwirkungen (requires-question ist heute nur ein Eingangs-Gate, kein Ausgangs-Gate: siehe die Luecke bei human). Ein unbekanntes Feld wird still ignoriert - ein Tippfehler in 'output-produces' faellt nicht auf.

  Vorschlag: das Schema als Tabelle in docs/LANES.md plus 'jaira lanes template' daraus erzeugt, und validate warnt bei unbekannten Feldern. Kein JSON-Schema-Werkzeug - kein Leser dafuer.
definition-of-done: "docs/LANES.md nennt jedes Frontmatter-Feld mit Typ, Pflicht und Bedeutung; 'jaira lanes template' und die Tabelle stimmen ueberein (Test); 'jaira validate' warnt bei einem unbekannten Feld in einer Lane-Datei"
blocked-by: []
commits:
  - 6c5d81b28e18049c24bafd21a1d639c263474a32
created-at: 2026-08-27T15:55:56Z
updated-at: 2026-12-29T03:49:54Z
updated-by: Sascha
rejected-kind: duplicate
rejected-why: "geht in BGZ0SW auf: das Ticket-Schema dort deckt ab, was eine Lane-Datei setzen darf. Abgelehnt auf Berks Wort (30.11.)."
rejected-by: Berk
rejected-at: "2026-11-30T11:44:31Z"
rejected-duplicate-of: 01M4X5J1QRR70AM2B2JPBGZ0SW
rejected-linked: "true"
related:
  - 01M4X5J1QRR70AM2B2JPBGZ0SW
---

# Ein Schema sagt, was eine Lane-Datei setzen darf

## Definition of Done

- [ ] docs/LANES.md nennt jedes Frontmatter-Feld mit Typ, Pflicht und Bedeutung; 'jaira lanes template' und die Tabelle stimmen ueberein (Test); 'jaira validate' warnt bei einem unbekannten Feld in einer Lane-Datei

## Options

- [ ] brainstorm
- [ ] planning

## Plan

<Steps, in order — filled in by the pre-process step, or by you.>

## Progress
- **2026-12-29 03:49 · Sascha** — jaira update found a ticket file in the checkout jaira that says something else, and left this ticket as it is.
  A copy of the file: ~/.jaira/state/jaira-ed66db56/outbox/refused/01M11YYR0SMVCXNQPZ68NFJCTK-20261229T034954.119389703.md
  '-' is only here, '+' only in the file; notes like this one that only stand here are left out:
  > @@ -15,19 +15,9 @@ context: |-
  >    Vorschlag: das Schema als Tabelle in docs/LANES.md plus 'jaira lanes template' daraus erzeugt, und validate warnt bei unbekannten Feldern. Kein JSON-Schema-Werkzeug - kein Leser dafuer.
  >  definition-of-done: "docs/LANES.md nennt jedes Frontmatter-Feld mit Typ, Pflicht und Bedeutung; 'jaira lanes template' und die Tabelle stimmen ueberein (Test); 'jaira validate' warnt bei einem unbekannten Feld in einer Lane-Datei"
  >  blocked-by: []
  > -commits:
  > -  - 6c5d81b28e18049c24bafd21a1d639c263474a32
  > +commits: []
  >  created-at: 2026-08-27T15:55:56Z
  > -updated-at: 2026-11-30T11:44:31Z
  > -updated-by: Berk
  > -rejected-kind: duplicate
  > -rejected-why: "geht in BGZ0SW auf: das Ticket-Schema dort deckt ab, was eine Lane-Datei setzen darf. Abgelehnt auf Berks Wort (30.11.)."
  > -rejected-by: Berk
  > -rejected-at: "2026-11-30T11:44:31Z"
  > -rejected-duplicate-of: 01M4X5J1QRR70AM2B2JPBGZ0SW
  > -rejected-linked: "true"
  > -related:
  > -  - 01M4X5J1QRR70AM2B2JPBGZ0SW
  > +updated-at: 2026-08-27T15:55:56Z
  >  ---
  >  
  >  # Ein Schema sagt, was eine Lane-Datei setzen darf
