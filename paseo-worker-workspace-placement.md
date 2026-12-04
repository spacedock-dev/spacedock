---
title: Paseo workers run in a workspace chosen by their stage, not by the first matching directory
status: ideation
source: "CL, 2026-12-04: the binding's find-or-create matches any workspace with the repo root as cwd; a sprint driver's workers belong in its own workspace; a granted ideation prototype belongs in its own worktree"
started: 2026-12-04T23:09:11Z
completed:
verdict:
score:
sprint: paseo-backend
worktree:
issue:
pr:
mod-block:
id: 34b39nrn6nwayradk3c50c8n
gates:
    version: 1
    records:
        - id: gate:34b39nrn6nwayradk3c50c8n:backlog
          stage: backlog
          attempts:
            - id: gate-attempt:34b39nrn6nwayradk3c50c8n-backlog-1
              briefing:
                id: briefing:34b39nrn6nwayradk3c50c8n:backlog:attempt-1:revision-1
                digest: sha256:126d44ea16672dc75142f812ddc4e69806df080c256eb8c40b7bb11a8006ccb4
                room-ref: '@review/backlog/briefing-1'
              resolution:
                type: Resolution
                id: resolution:spacedock:34b39nrn6nwayradk3c50c8n:backlog:1
                briefing: briefing:34b39nrn6nwayradk3c50c8n:backlog:attempt-1:revision-1
                by: person:captain
                at: "2026-12-04T23:08:52.696182Z"
                decision: approve
                reason: |-
                    Approve backlog: CL said "approve paseo-worker-workspace-placement".
                    Via: CL, direct chat with the first officer, 2026-12-04.
              application:
                target-stage: ideation
                state: consumed
---

A first officer that dispatches through Paseo puts each worker in a predictable workspace: the dispatching first officer's own workspace for a stage without a worktree, and a separate hidden workspace for a worktree. Two first officers working in the same repository, for example a project first officer and one driving a sprint, never place workers in each other's workspaces.

## Problem

- **Verb 1 matches by directory only.** `skills/first-officer/references/paseo-fo-dispatch.md` (Pre-Spawn step 2, Verb 1) sets `code_cwd` to the repository root for a stage without a worktree, then reuses "an active `WorkspaceRow` whose canonical `cwd` equals `$code_cwd`". On 2026-12-04, 8 active workspaces in project `prj_d8edf163a62d3477` had the `spacedock-v1` root as `cwd` (`manager`, `pi-ux`, `Harness support`, `OSR 032 readme`, `overlay-contribution ideation` and others). A first officer following the binding literally puts its ideation worker in whichever one matches first, possibly another session's.
- **The binding already depends on a shared workspace without choosing it.** Its cascade-archive guard (`paseo-fo-dispatch.md:105`) says "all non-worktree stages share the repo-root workspace" and that archiving a parent kills every child in the same workspace. With an arbitrary match, the parent whose archive kills the worker can be an unrelated session.
- **The intended placement is written down only in a roadmap note.** `_roadmap/paseo-backend/workspace-role-topology.md:26,32` recommends: ensigns in a stage without a worktree share the first officer's workspace, and a worktree is adopted with `workspace create --isolation local --background` and archived at teardown. Neither rule reached the binding.
- **A first officer driving a sprint in its own workspace** (the "Commander" of `_roadmap/paseo-backend/dispatch-sprint-execution.md`, a convention, not a Spacedock primitive) should get its workers in its own workspace too. The rule must follow from "the dispatching first officer's workspace", with no special role.
- **Ideation sometimes needs a prototype.** The ideation stage has no worktree, and its spike rule (`docs/dev/README.md:153`, scratch naming at `:307`) assumes a throwaway checkout. When an ideation worker needs a prototype that edits code, it has no defined place to do it: not the repo root it shares with the first officer, and not an unrequested worktree.

## Proposed approach

{Ideation fills this in. Candidate, worded without naming any role:
1. **Stage without a worktree:** the worker runs in the dispatching first officer's own workspace, the workspace of the agent in `$PASEO_AGENT_ID` (from `paseo inspect "$PASEO_AGENT_ID"`). Match by directory only when the first officer is not itself a Paseo agent.
2. **Worktree stage:** adopt the worktree with `--isolation local --background`, and archive that workspace when the worktree is removed.
3. **Prototype during ideation:** the worker proposes a prototype, with its purpose and its throwaway status, in its report or as a question to the first officer, and stops. The first officer grants it or refuses. On a grant, the first officer creates a prototype worktree and a background workspace for it, with the same lifecycle as rule 2. The prototype's result goes into the task body, and the worktree and workspace are removed before the ideation gate. Ideation decides whether the grant needs the captain or is the first officer's call, and whether `dispatch stamp` gets a prototype mode or the first officer uses `git worktree` directly.}

## Risk evidence

Backlog: the workspace list is from the daemon on 2026-12-04; the binding lines are on `main` (`519b4d93a`). Not yet checked: that `paseo inspect "$PASEO_AGENT_ID"` returns the caller's own `workspaceId` inside a `paseo-access=workspace` session.

## Out of scope

Roles above the first officer (manager, sprint driver) as Spacedock concepts; workspace naming and sidebar layout beyond `--background`; non-Paseo hosts.

## Expected surface and tolerance

Estimate net LOC change: {ideation}, across {M} files.

## Acceptance criteria

Each AC names a property of the finished entity, not a stage action, and how it is verified.

**AC-1 - A worker in a stage without a worktree lands in the dispatching first officer's own workspace, even when other active workspaces share the repo root.**
Verified by: a live Paseo dispatch where a decoy workspace with the same `cwd` is created first: `inspect` of the worker shows the first officer's `workspaceId`, not the decoy's. Falsifier: today's first-match rule picks the decoy.

**AC-2 - A worktree-stage worker runs in a hidden workspace for that worktree, and the workspace is archived when the worktree is removed.**
Verified by: the same live lane through an implementation stage and teardown: the worker's workspace has `background: true` and is archived after teardown.

**AC-3 - An ideation prototype edits code only in a granted prototype worktree, and nothing of it remains at the ideation gate.**
Verified by: a live or fixture-driven ideation run whose worker proposes a prototype: before the grant there is no new worktree or code edit; after it the edits land only in the prototype worktree; at the gate the worktree, its branch and its workspace are gone, and the task body records the result.

## Test plan

{Ideation fills this in.}

### Feedback Cycles
