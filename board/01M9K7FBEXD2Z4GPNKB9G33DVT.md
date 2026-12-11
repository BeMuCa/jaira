---
id: 01M9K7FBEXD2Z4GPNKB9G33DVT
title: jaira zieht von BeMuCa/jaira in die Organisation um
status: backlog
ready: false
creator: Sascha
goal: "Das Repository gehoert der Organisation, damit alle Maintainer die gleichen Rechte haben."
context: |-
  Heute liegt das Repo unter Berks Account: BeMuCa/jaira. Nur Berk hat Owner-Rechte.
  Entschieden am 2026-12-11 (Alex): GitHub Transfer, kein neues Repo. Transfer nimmt refs/jaira/*, PRs, Issues und Releases mit; alte URLs leiten weiter.
  Offen, vor dem Start klaeren: Name der Ziel-Organisation (Alex/Berk).
  Was im Code am Repo-Namen haengt:
  - Go-Modulpfad github.com/BeMuCa/jaira in go.mod und ~323 .go-Dateien
  - core/selfupdate/selfupdate.go:34 const repo = "BeMuCa/jaira" (self upgrade laedt Releases von dort)
  - core/selfupdate Installationshinweis 'go install github.com/BeMuCa/jaira/cmd/jaira@latest'
  - README/docs, .github/workflows, goreleaser
  Pro Rechner: git remote upstream und ~/.jaira/settings.json {"remote":"upstream"} zeigen auf BeMuCa.
  Unabhaengig vom neuen Tool-Namen; kann vor der Umbenennung laufen.
definition-of-done: "Repo liegt unter <org>/jaira; BeMuCa/jaira leitet weiter"
tags:
  - release
blocked-by: []
related: []
commits: []
created-at: 2026-12-11T18:57:29Z
updated-at: 2026-12-11T18:57:29Z
---

# jaira zieht von BeMuCa/jaira in die Organisation um

## Definition of Done

- [ ] Repo liegt unter <org>/jaira; BeMuCa/jaira leitet weiter
- [ ] go.mod und alle Imports nutzen den neuen Modulpfad; go build ./... und go test ./... gruen
- [ ] jaira self upgrade --check eines alten Binaries (0.6.9) findet das naechste Release unter der Organisation
- [ ] refs/jaira/* sind nach dem Transfer unter dem neuen Remote vollstaendig (Anzahl vorher/nachher gleich)
- [ ] Release-Note in core/release/notes/<ID>.md: neue Install-URL

## Options

- [ ] brainstorm
- [ ] planning

## Plan

<Steps, in order — filled in by the pre-process step, or by you.>

## Progress

