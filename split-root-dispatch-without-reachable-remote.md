---
title: Split-root dispatch does not depend on a reachable remote
status: ideation
source: "CL, 2026-12-04: field finding from another project's split-root dev workflow (Spacedock 0.29.0-pre1+dev from main 0799f8490)"
started: 2026-12-04T23:20:06Z
completed:
verdict:
score:
worktree:
issue:
pr:
mod-block:
id: d2pn0fdrrkzmk94q7q4twsdv
gates:
    version: 1
    records:
        - id: gate:d2pn0fdrrkzmk94q7q4twsdv:backlog
          stage: backlog
          attempts:
            - id: gate-attempt:d2pn0fdrrkzmk94q7q4twsdv-backlog-1
              briefing:
                id: briefing:d2pn0fdrrkzmk94q7q4twsdv:backlog:attempt-1:revision-1
                digest: sha256:492f245cf83a7443587db990c4ed8cef578cc1ea7a681b3c4921356d389ebb82
                room-ref: '@review/backlog/briefing-1'
              resolution:
                type: Resolution
                id: resolution:spacedock:d2pn0fdrrkzmk94q7q4twsdv:backlog:1
                briefing: briefing:d2pn0fdrrkzmk94q7q4twsdv:backlog:attempt-1:revision-1
                by: person:captain
                at: "2026-12-04T23:19:58.652201Z"
                decision: approve
                reason: |-
                    Approve backlog: CL said "file and dispatch" for this finding.
                    Via: CL, direct chat with the first officer, 2026-12-04.
              application:
                target-stage: ideation
                state: consumed
---

A first officer on a split-root workflow can record gates and dispatch workers when the state branch cannot be published: on an offline host, in a repository with no remote, or under a no-push policy. Publication is attempted and reported, and never blocks dispatch.

## Problem

Field finding (2026-12-04, another project's split-root dev workflow, Spacedock 0.29.0-pre1+dev built from `main` 0799f8490). After the workflow moved its state to the orphan branch `spacedock-state/dev`, every `spacedock dispatch build --stamp` and every `gate record --consume` tried to publish the state branch to `origin`, and failed when it could not:
1. `couldn't find remote ref` (branch not yet pushed);
2. `could not read Username` (no credential);
3. `Permission denied (publickey)` (wrong key).

Each time the local write was durable, and the tool says so ("the stamp is already durable locally"). But no envelope was emitted, so no worker could be dispatched. Two approved tasks sat at implementation until an SSH agent with write access to the GitHub remote was supplied, the branch was pushed once, and the identical `--stamp` builds were re-run.

On `main` (`519b4d93a`):
- `internal/dispatch/stamp.go:206-221` (`stampSync`): `statesync.ResultFailed` returns exit 1 with "state publication failed; the stamp is already durable locally", so `dispatch build` emits no envelope.
- `internal/cli/gate_ceremony.go:52-55`: the same result prints `sync=failed phase=...` and exits 1.
- `statesync.ResultHalted` (a same-entity rebase conflict with a peer's commit on `origin`) is a different case: the local and remote state disagree, and halting there is correct.

Publication is a sync, not a precondition for authority. The gate was recorded, the consume wrote its successor, and the stamp wrote `started` and `worktree`. Nothing in the dispatch decision needs the remote. Today the only workaround is to run the stamp's steps by hand, a deviation from the dispatch contract at every stage entry.

## Proposed approach

{Ideation fills this in. Candidate: on `--stamp` and on `gate record`/`gate consume`, a publication failure after a durable local write emits the envelope (or the normal result line), reports `sync=failed phase=... (local-only)` on a stable line, and exits 0, or a distinct non-fatal exit code that ideation chooses. A later `state commit` or the next sync publishes the unpushed commits. A failed local write, and a halted rebase conflict, still fail hard. Ideation decides whether "unsynced" needs any record beyond "the branch is ahead of its upstream", and how a repository with no remote, or no upstream for the state branch, is reported.}

## Risk evidence

Backlog: the failure sequence is from the field report above; the code paths are cited on `main`. Not yet reproduced in this repository.

## Out of scope

Credentials and SSH setup; the rebase-conflict halt; choosing a remote for a workflow that has none.

## Expected surface and tolerance

Estimate net LOC change: {ideation}, across {M} files.

## Acceptance criteria

Each AC names a property of the finished entity, not a stage action, and how it is verified.

**AC-1 - On a split-root workflow whose state branch cannot be published, `dispatch build --stamp` emits its envelope, reports the failed publication, and leaves the stamp committed locally.**
Verified by: a behaviour fixture driving the binary in a split-root repo whose `origin` is unreachable (and one with no `origin`): exit status is non-fatal, stdout carries the envelope, the sync line reports the failure, and the state branch holds the stamp commit ahead of its upstream. Falsifier: today's `stampSync` fails the fixture with exit 1 and no envelope.

**AC-2 - `gate record --consume` on the same repository records and consumes the decision without a fatal exit, and a later successful sync publishes all held commits.**
Verified by: a fixture that consumes a gate with `origin` unreachable, then restores `origin` and runs `state commit` (or the next sync): `origin` then holds every held commit.

**AC-3 - A failed local write and a same-entity rebase conflict still stop dispatch.**
Verified by: the existing halt fixtures stay green, plus a fixture where the local commit fails: exit is fatal and no envelope is emitted.

## Test plan

{Ideation fills this in.}

### Feedback Cycles
