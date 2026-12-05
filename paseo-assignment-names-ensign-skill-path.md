---
title: A Paseo assignment tells the worker where the ensign skill is
status: ideation
source: "CL, 2026-12-04: field report from a Pi first officer on another host; Codex workers dispatched through Paseo had no ensign skill and improvised the Stage Report format"
started: 2026-12-05T07:00:21Z
completed:
verdict:
score:
sprint: paseo-backend
worktree:
issue:
pr:
mod-block:
id: z2g8fst91a8ftjyqpxfcnjzc
gates:
    version: 1
    records:
        - id: gate:z2g8fst91a8ftjyqpxfcnjzc:backlog
          stage: backlog
          attempts:
            - id: gate-attempt:z2g8fst91a8ftjyqpxfcnjzc-backlog-1
              briefing:
                id: briefing:z2g8fst91a8ftjyqpxfcnjzc:backlog:attempt-1:revision-1
                digest: sha256:f3690d5e7c170a050514275132bef5b2be3ca1407a94057cbf3f105952a8d38c
                room-ref: '@review/backlog/briefing-1'
              resolution:
                type: Resolution
                id: resolution:spacedock:z2g8fst91a8ftjyqpxfcnjzc:backlog:1
                briefing: briefing:z2g8fst91a8ftjyqpxfcnjzc:backlog:attempt-1:revision-1
                by: agent:first-officer
                at: "2026-12-05T07:00:00.261303Z"
                decision: approve
                reason: Approve backlog under CL's conn for the 0.29.0-pre1 tasks (Paseo-related and Codex install).
                conn:
                    quote: you have the conn for the tasks toward 0.29pre1 (paseo related, worker_key, codex install), when fable-5.2 review the validation
                    source: CL, direct chat with the first officer, 2026-12-04
              application:
                target-stage: ideation
                state: consumed
---

A worker dispatched through Paseo can load the ensign skill on any host, because its assignment names where the skill files are. Its stage report then has the canonical format on the first try.

## Problem

Field report (2026-12-04, from a Pi first officer dispatching through Paseo on another host, split-root dev workflow dispatched through Paseo): the assignment's first instruction says to load the Spacedock `ensign` skill "using your host's skill loader or by reading those files directly", but it never says where the files are. On that host the Codex runtime had no ensign skill installed (see the companion task `codex-install-places-spacedock-skills`), so every Codex worker improvised the Stage Report: `- DONE (AC-1): …`, merged `## Acceptance criteria and test plan` headings, `- AC-1 (offline): …`. The gate's structural reads (`- DONE: <text>` plus an indented evidence line; `**AC-N — …**` under `## Acceptance criteria`) refused them, costing a format-repair round on three tasks. After the first officer added the skill's absolute path and the Stage Report Protocol to every dispatch's scope notes, reports were canonical on the first try.

The same gap showed here: every Paseo dispatch from this seat on 2026-12-04 carried a hand-written note naming `skills/ensign/` because the assignment does not.

On `main` (`519b4d93a`):
- `internal/dispatch/build.go:786` (Paseo dispatch-file first action) and `:874` (the Paseo prompt pointer) name the skill and its references by relative name only.

## Proposed approach

{Ideation fills this in. Candidate: `dispatch build --host paseo` resolves the ensign skill base the binary was installed with (or the plugin root it already knows for `--plugin-dir`/installed plugin) and writes absolute paths into the first-action line; when no base resolves, the build says so instead of emitting a pointer the worker cannot follow. Ideation decides whether to embed the Stage Report Protocol text itself instead, and whether other hosts (Codex, Pi) need the same.}

## Risk evidence

Backlog: field report above; the two builder lines are cited on `main`.

## Out of scope

Installing skills on the host (companion task); the gate's structural readers.

## Expected surface and tolerance

Estimate net LOC change: {ideation}, across {M} files.

## Acceptance criteria

Each AC names a property of the finished entity, not a stage action, and how it is verified.

**AC-1 - A Paseo assignment names absolute paths to the ensign skill files, and those paths exist.**
Verified by: a `dispatch build --host paseo` fixture with a known skill base: the emitted first-action line carries absolute paths, and each named file exists on disk. Falsifier: today's builder emits relative names only.

**AC-2 - A worker with no host skill loader writes a canonical stage report on the first try.**
Verified by: a live Paseo dispatch to a worker whose runtime has no Spacedock skills installed (isolated home): the gate's structural read accepts its Stage Report without repair.

## Test plan

{Ideation fills this in.}

### Feedback Cycles
