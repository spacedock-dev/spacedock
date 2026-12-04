---
title: Paseo dispatch passes only a permission mode the worker's provider supports
status: ideation
source: "CL, 2026-12-04: Pi workers are launched through Paseo with permission mode bypass, which Pi does not support"
started: 2026-12-04T22:39:45Z
completed:
verdict:
score:
sprint: paseo-backend
worktree:
issue:
pr:
mod-block:
id: 22txqb0p0m3mp38br43wz4wp
gates:
    version: 1
    records:
        - id: gate:22txqb0p0m3mp38br43wz4wp:backlog
          stage: backlog
          attempts:
            - id: gate-attempt:22txqb0p0m3mp38br43wz4wp-backlog-1
              briefing:
                id: briefing:22txqb0p0m3mp38br43wz4wp:backlog:attempt-1:revision-1
                digest: sha256:6bd333027efc120f6cf9d7c2f520ddf8e54aa727b3fec01e36998002aebe0b9f
                room-ref: '@review/backlog/briefing-1'
              resolution:
                type: Resolution
                id: resolution:spacedock:22txqb0p0m3mp38br43wz4wp:backlog:1
                briefing: briefing:22txqb0p0m3mp38br43wz4wp:backlog:attempt-1:revision-1
                by: person:captain
                at: "2026-12-04T22:39:19.606714Z"
                decision: approve
                reason: |-
                    Approve backlog: CL said to dispatch it to ideation on Antigravity gemini-4-neon through the Paseo path.
                    Via: CL, direct chat with the first officer, 2026-12-04.
              application:
                target-stage: ideation
                state: consumed
---

A first officer that dispatches through Paseo starts each worker with an unattended mode that its provider actually offers, or with no mode when the provider has none, so a Pi worker starts cleanly.

## Problem

Pi workers launched through Paseo are given the permission mode `bypassPermissions`, and Pi does not support it.

- Modes are per provider. The local daemon's `list_providers` (2026-12-04) shows:
  - `claude` and `safehouse-claude`: `bypassPermissions` is the unattended mode;
  - `codex`, `safehouse-codex` and `antigravity`: `full-access`;
  - `pi` and `safehouse-pi`: no modes at all.
- The binding passes `[--mode "$mode_id"]` to `paseo run` (`skills/first-officer/references/paseo-fo-dispatch.md:60`) but never says where `mode_id` comes from, that it depends on the provider, or to omit it when the provider has no modes. A first officer fills it with the Claude value.
- The worker record keeps requested and returned `mode` (`paseo-fo-dispatch.md:70`), but nothing compares them, so a mode the worker did not get passes unnoticed.

## Proposed approach

{Ideation fills this in. Candidate: before `paseo run`, read the provider's modes (`paseo provider` listing or `inspect_provider`); pass the provider's unattended mode (`isUnattended`, or the documented `dangerous` mode) when one exists and omit `--mode` when the list is empty; after spawn, compare `inspect.Mode` with the request and route a mismatch through the Recovery Matrix. Ideation also records what Paseo does today with an unsupported mode for Pi: refuse with `INVALID_OPTIONS`, or start the worker and ignore it.}

## Risk evidence

Backlog: the provider mode lists above are from the daemon; the binding lines are on `main` (`72d12e19c`). The exact Pi failure (refusal or silent drop) is not yet reproduced.

## Out of scope

Pi's own permission model; non-Paseo Pi dispatch (`--host pi`); which mode a Claude or Codex worker should use beyond "the provider's unattended mode".

## Expected surface and tolerance

Estimate net LOC change: {ideation}, across {M} files.

## Acceptance criteria

Each AC names a property of the finished entity, not a stage action, and how it is verified.

**AC-1 - A Pi worker dispatched through Paseo starts with no `--mode`, and the dispatch reaches a valid stage report.**
Verified by: a live Paseo dispatch with a `pi` (or `safehouse-pi`) provider: the recorded `paseo run` argv has no `--mode`, `inspect` shows the worker running, and the stage completes. Falsifier: passing `--mode bypassPermissions` reproduces today's failure.

**AC-2 - A Claude or Codex worker still gets its provider's unattended mode.**
Verified by: the existing `TestLivePaseoDispatchSmoke` lane (Codex) records `--mode full-access` (or the provider's unattended id) and `inspect.Mode` equal to it.

**AC-3 - A worker whose returned mode differs from the requested one is not treated as a clean spawn.**
Verified by: a fixture of the binding's spawn check fed an `inspect` with a different `Mode`: it routes to the Recovery Matrix instead of waiting.

## Test plan

{Ideation fills this in.}

### Feedback Cycles
