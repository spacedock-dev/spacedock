---
title: Retire worker_key and the spacedock-ensign- worktree prefix
status: ideation
source: "CL, 2026-12-04: worker names went semantic in fe0fe4401 but worktree paths and the worker_key doc did not"
started: 2026-12-04T22:39:41Z
completed:
verdict:
score:
worktree:
issue:
pr:
mod-block:
id: pg0rzafy5htxakrp2wve9fve
gates:
    version: 1
    records:
        - id: gate:pg0rzafy5htxakrp2wve9fve:backlog
          stage: backlog
          attempts:
            - id: gate-attempt:pg0rzafy5htxakrp2wve9fve-backlog-1
              briefing:
                id: briefing:pg0rzafy5htxakrp2wve9fve:backlog:attempt-1:revision-1
                digest: sha256:cf053d0880d87b952371d4e43225b8772a5923786a4184d258dc2160da1d3cce
                room-ref: '@review/backlog/briefing-1'
              resolution:
                type: Resolution
                id: resolution:spacedock:pg0rzafy5htxakrp2wve9fve:backlog:1
                briefing: briefing:pg0rzafy5htxakrp2wve9fve:backlog:attempt-1:revision-1
                by: person:captain
                at: "2026-12-04T22:39:10.781362Z"
                decision: approve
                reason: |-
                    Approve backlog: CL said to dispatch it to ideation on Antigravity gemini-4-neon through the Paseo path.
                    Via: CL, direct chat with the first officer, 2026-12-04.
              application:
                target-stage: ideation
                state: consumed
---

Worktrees are named after their task, the way workers already are, so `.worktrees/` reads as a list of tasks and no code or skill text carries the retired `worker_key` concept.

## Problem

Workers got semantic `{slug}-{stage}` names in `fe0fe4401` (2026-09-15). The worktree path did not follow, and `worker_key` survives in four places on `main` (`72d12e19c`):

- `internal/dispatch/stamp.go:98-99`: `dispatch stamp` derives `workerKey` from the stage's agent (`spacedock:ensign` → `spacedock-ensign`) and creates `.worktrees/spacedock-ensign-{slug}`. This is the only live use.
- `skills/first-officer/references/fo-dispatch-core.md:117` documents `worker_key` as the stem for worktree paths and for branches `{worker_key}/{slug}`. The branch half is wrong: `stamp.go:122` creates a branch named `{slug}` (for example `second-surface-gate-decisions`, in `.worktrees/spacedock-ensign-second-surface-gate-decisions`). `skills/first-officer/references/paseo-fo-dispatch.md:30` also spells out `.worktrees/spacedock-ensign-{slug}`.
- `internal/dispatch/reconcile.go:414`: `decompose` hard-codes the `spacedock-ensign-` prefix, and only tests call it.
- `internal/dispatch/build.go:708` `capWorkerName` and its one production caller `internal/dispatch/names.go:54` build the old `spacedock-ensign-{slug}-{stage}` names, to recognize workers named before `fe0fe4401`.

13 golden files under `internal/dispatch/testdata/golden/` carry the prefix.

## Proposed approach

{Ideation fills this in. Candidate: `dispatch stamp` creates `.worktrees/{slug}`; a task whose frontmatter already records `worktree:` keeps it (`stamp.go:107`), so in-flight tasks need no migration. Remove `worker_key` from the skills and state the real branch name. Delete `decompose`.}

**Captain decision (CL, 2026-12-04):** legacy worker-name recognition is not needed. Remove the `spacedock-ensign-` candidates from `resolveWorker` (`names.go:52-55`) and delete `capWorkerName` with its callers; a worker resolves only by its semantic `{slug}-{stage}` name.

## Risk evidence

Backlog: the citations above are on `main`. Open questions for ideation:
1. A stage with a non-default `agent:` gets its own worktree stem today. Check whether any workflow relies on two agents holding separate worktrees for one task.
2. `.worktrees/{slug}` can collide with a hand-made worktree of the same name. `stamp` already refuses an existing path (`stamp.go:119-121`); confirm the message is clear.
3. Anything that globs `.worktrees/spacedock-ensign-*` (cleanup, status, Compass, docs) must be found and changed.

## Out of scope

Renaming or moving existing worktrees; branch naming, which is already `{slug}`; worker (agent) names.

## Expected surface and tolerance

Estimate net LOC change: {ideation}, across {M} files. Expected net negative.

## Acceptance criteria

Each AC names a property of the finished entity, not a stage action, and how it is verified.

**AC-1 - A fresh worktree stage creates `.worktrees/{slug}` on branch `{slug}`.**
Verified by: a `dispatch stamp` fixture test asserting the recorded `worktree:` field, the directory and the branch. Falsifier: restoring the `workerKey` prefix in `stamp.go`.

**AC-2 - A task whose frontmatter already records a `spacedock-ensign-` worktree keeps using it.**
Verified by: a stamp fixture with a pre-recorded `worktree: .worktrees/spacedock-ensign-{slug}`: the stage resumes there and no second worktree is created.

**AC-3 - No production code or skill text uses `worker_key` or builds the `spacedock-ensign-` worktree stem, and the documented branch name matches the code.**
Verified by: AC-1 and AC-2 for behaviour; the removed symbols (`decompose`, `capWorkerName`) no longer compile in, and a worker named `spacedock-ensign-{slug}-{stage}` no longer resolves to a task. No prose-grep test.

## Test plan

{Ideation fills this in.}

### Feedback Cycles
