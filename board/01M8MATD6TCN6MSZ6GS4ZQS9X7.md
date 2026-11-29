---
id: 01M8MATD6TCN6MSZ6GS4ZQS9X7
title: "Idee: Remote-Coding ueber Nachrichten und Ende-zu-Ende-Verschluesselung der jaira-Nachrichten"
status: ideas
ready: true
creator: Berk
assignee: Berk
goal: "Festhalten, wie eine Nachricht eines Teamkollegen eine Claude-Sitzung ansteuern koennte (Remote-Coding) und wie jaira-Nachrichten verschluesselt wuerden - als Idee, bevor etwas gebaut wird."
context: |-
  Stand 29.11.2026: WQNRQN baut 'jaira msg': Nachrichten liegen auf einem Ref pro Empfaenger (refs/jaira/inbox/<person>) und sind fuer jeden mit Repo-Zugriff lesbar - so entschieden von berkc am 26.11.2026.
  IDEE 1 - Remote-Coding: Eine Nachricht loest per Hook in einer Claude-Sitzung etwas aus, z.B. liest die Sitzung die Nachricht und fuehrt einen Befehl aus. berkc: 'mit pushrechten + commands triggerbar wuerde ich es aufbauen'. Offen: in WELCHE Sitzung die Hook kommt - laufen mehrere, wuerde sonst ueberall Code laufen. Risiko: jeder mit Push-Recht kann Befehle in fremde Sitzungen schicken; also Opt-in, nur festgelegte Befehle, Freigabe je Nachricht.
  IDEE 2 - Verschluesselung (Vorschlag Main-Session 26.11.2026): Go-Bibliothek age (filippo.io/age), verschluesselt an SSH-Public-Keys (ssh-ed25519/ssh-rsa), die jeder fuer git schon hat. Public Keys als .jaira/keys/<alias>.pub im Repo oder von github.com/<user>.keys. Senden: an alle Keys des Empfaengers plus den eigenen (eigener Verlauf lesbar). Lesen: mit ~/.ssh/id_ed25519. Huerden: Key mit Passphrase muss abgefragt werden (age nutzt vermutlich keinen ssh-agent - ungeprueft); neuer Key = alte Nachrichten unlesbar; Empfaenger ohne Key bekommt unverschluesselt mit Warnung; Metadaten (wer, wem, wann) bleiben sichtbar.
definition-of-done: Beide Ideen sind mit berkc besprochen und als Entscheidung (bauen / nicht bauen / spaeter) am Ticket notiert
tags: []
blocked-by: []
related: []
follows: 01M6HZQN4HSDJ55MYC5AWQNRQN
commits: []
created-at: 2026-11-29T18:59:29Z
updated-at: 2026-11-29T18:59:29Z
---

# Idee: Remote-Coding ueber Nachrichten und Ende-zu-Ende-Verschluesselung der jaira-Nachrichten

## Definition of Done

- [ ] Beide Ideen sind mit berkc besprochen und als Entscheidung (bauen / nicht bauen / spaeter) am Ticket notiert

## Options

- [ ] brainstorm
- [ ] planning

## Plan

<Steps, in order — filled in by the pre-process step, or by you.>

## Progress

