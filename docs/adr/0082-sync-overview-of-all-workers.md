---
id: "0082"
title: Each listening computer tells the person's others which workers it has
status: proposed
date: 27.12.2026
deciders: []
affects: core/remote/overview.go, core/remote/listener.go, internal/cli/workers_overview.go, core/web/workers.go
---

# 0082 — Each listening computer tells the person's others which workers it has

## Context

The news of ADR 0081 goes to the computer that started a worker, about that worker only. The person
wants one look at everything that runs, on every computer, and at what waits for them.

## Decision

1. **The listener sends a list**, not an event per worker: all workers of its clone, over the control
   refs of ADR 0081, encrypted and signed. It goes to every confirmed computer of the person, also to
   one that may not start workers here: seeing is less than starting.
2. **One line.** A new list replaces the one before on the ref. It is sent when a lane, a question, a
   dialog or the set of workers changes. A change only between working and resting, which comes with
   every turn, waits ten minutes.
3. **No heartbeat.** A computer that wrote nothing for 30 minutes is shown as last heard at that time.
   A long lane therefore looks quiet although its worker runs: that is the lesser mistake.
4. **The project name does not travel.** The reader names a project after its own clone of it.
5. **The page needs a phone's signature**, as the Summary does: the list covers all projects, and
   anybody who reaches the proxy can read the boards.

## Known limits

- A computer without `jaira worker listen` is listed as never heard; a project without a clone on the
  reading computer is not shown.
- `jaira web` fetches a project nobody looks at every ten minutes, so its news can be that late there.
  `jaira worker overview` asks the remotes itself.
- That two computers write to each other, and when, is visible to everybody with the repository.
