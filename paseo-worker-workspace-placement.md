---
title: Paseo workers run in a workspace chosen by their stage, not by the first matching directory
status: implementation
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
        - id: gate:34b39nrn6nwayradk3c50c8n:ideation
          stage: ideation
          attempts:
            - id: gate-attempt:34b39nrn6nwayradk3c50c8n-ideation-1
              briefing:
                id: briefing:34b39nrn6nwayradk3c50c8n:ideation:attempt-1:revision-1
                digest: sha256:54c20c0db166b770c764a3f696c802a3008d88fb0ff8285b5a6dfe8bcbd83716
                room-ref: '@review/ideation/briefing-1'
              resolution:
                type: Resolution
                id: resolution:spacedock:34b39nrn6nwayradk3c50c8n:ideation:1
                briefing: briefing:34b39nrn6nwayradk3c50c8n:ideation:attempt-1:revision-1
                by: person:captain
                at: "2026-12-05T03:07:28.037677Z"
                decision: revise
                reason: |-
                    Revise ideation for briefing:34b39nrn6nwayradk3c50c8n:ideation:attempt-1:revision-1 (sha256:54c20c0db166b770c764a3f696c802a3008d88fb0ff8285b5a6dfe8bcbd83716). CL: "if we are in sandbox, we launch without specified paseo worktree. make them background agents by default." and "i still want the dispatched work to be in their own paseo workspace, but just not with the worktree specified."
                    Via: CL, direct chat with the first officer, 2026-12-04.
            - id: gate-attempt:34b39nrn6nwayradk3c50c8n-ideation-2
              briefing:
                id: briefing:34b39nrn6nwayradk3c50c8n:ideation:attempt-2:revision-1
                digest: sha256:71901a936567484570f5b0bbdf94fa7222827e2967b287633d7f39e0823345c7
                room-ref: '@review/ideation/briefing-2'
              resolution:
                type: Resolution
                id: resolution:spacedock:34b39nrn6nwayradk3c50c8n:ideation:2
                briefing: briefing:34b39nrn6nwayradk3c50c8n:ideation:attempt-2:revision-1
                by: person:captain
                at: "2026-12-05T03:31:21.188162Z"
                decision: revise
                reason: |-
                    Revise ideation for briefing:34b39nrn6nwayradk3c50c8n:ideation:attempt-2:revision-1 (sha256:71901a936567484570f5b0bbdf94fa7222827e2967b287633d7f39e0823345c7). CL: "Each worker gets its own hidden workspace at the repo root => no, each worker gets their hidden workspace keyed by the task slug. for those without worktree, use the launcher's workspace."
                    Via: CL, direct chat with the first officer, 2026-12-04.
            - id: gate-attempt:34b39nrn6nwayradk3c50c8n-ideation-3
              briefing:
                id: briefing:34b39nrn6nwayradk3c50c8n:ideation:attempt-3:revision-1
                digest: sha256:3dd0a39a20c9ab6641aff18a4abb9c8ae3450ca253bb574b33e24376ed1662d5
                room-ref: '@review/ideation/briefing-3'
              resolution:
                type: Resolution
                id: resolution:spacedock:34b39nrn6nwayradk3c50c8n:ideation:3
                briefing: briefing:34b39nrn6nwayradk3c50c8n:ideation:attempt-3:revision-1
                by: person:captain
                at: "2026-12-05T05:22:13.544905Z"
                decision: approve
                reason: |-
                    Approve ideation: CL said "approve" for briefing:34b39nrn6nwayradk3c50c8n:ideation:attempt-3:revision-1 (sha256:3dd0a39a20c9ab6641aff18a4abb9c8ae3450ca253bb574b33e24376ed1662d5).
                    Via: CL, direct chat with the first officer, 2026-12-04.
              application:
                target-stage: implementation
                state: consumed
---

A first officer that dispatches through Paseo places workers by stage: non-worktree stages run in the dispatching first officer's own workspace (`$PASEO_WORKSPACE_ID`), while worktree stages (and granted ideation prototypes) share one hidden (`--background`) workspace per task rooted at the canonical repository root and keyed by title `spacedock:{slug}`. Workers run as background agents by default, receive any assigned worktree in the dispatch assignment, reconcile strictly by `spacedock.worker` / `spacedock.epoch` labels rather than `Cwd`, and are archived per stage; the task's hidden workspace is archived only when the task's worktree is removed (merge or teardown).

## Problem

- **Verb 1 matches by directory only.** `skills/first-officer/references/paseo-fo-dispatch.md` (Pre-Spawn step 2, Verb 1) reuses the first active `WorkspaceRow` whose canonical `cwd` equals `$code_cwd`. On 2026-12-04, 8 active workspaces in project `prj_d8edf163a62d3477` shared the `spacedock-v1` repository root (`manager`, `pi-ux`, `Harness support`, `OSR 032 readme`, `overlay-contribution ideation`, and others). A dispatching first officer following the binding literally drops a non-worktree worker into whichever unrelated session's workspace matches first.
- **Worktree-rooted Paseo workspaces break split-root writes under sandboxes.** Adopting `.worktrees/spacedock-ensign-{slug}` as the Paseo workspace path confines a sandboxed agent (under `paseo-safehouse` or a provider-native workspace sandbox such as `codex/*` `workspace-write`) to that linked worktree, leaving the sibling `{workflow_dir}/.spacedock-state` checkout and `.git` common dir read-only.
- **Dispatched worktree tasks clutter visible workspaces and lack task-workspace teardown.** Verb 1 creates visible workspaces (`background: false`) without a task key, spawns visible agents, and Verb 5 never archives the task workspace when the worktree is removed.
- **Reconciliation filters by `Cwd`.** `## Roster Reconciliation` currently rejects any worker whose `inspect.Cwd != expected_cwd`, where `expected_cwd` is the task worktree path. When a worktree-stage worker's Paseo workspace is rooted at the repository root while its assignment names the worktree, `Cwd` filtering drops the live worker and triggers duplicate spawns.
- **Ideation prototypes lack a concise grant boundary.** An ideation worker has no worktree; without a brief rule in the binding and ensign adapter, it has no defined boundary against editing repo-root code or creating an unrequested worktree.

## Proposed approach

Replace first-match directory lookup and worktree-rooted workspaces in `skills/first-officer/references/paseo-fo-dispatch.md` with a **stage-based workspace placement rule**, paired with a one-bullet ideation prototype rule in `skills/ensign/references/paseo-ensign-runtime.md`. Every rule is worded around **the dispatching first officer** with no role names, and requires zero Go production code changes (`spacedock dispatch build --host paseo --stamp` already names the assigned worktree path and branch in the emitted assignment).

### 1. Stage-based placement rule, slug key storage/matching, and lifecycle

1. **Stage without a worktree — dispatching first officer's own workspace (`$PASEO_WORKSPACE_ID`):**
   When `frontmatter.worktree` is empty (and this is not a granted ideation prototype), the worker runs directly inside `$PASEO_WORKSPACE_ID` (if unset, resolve `.workspaceId` for `$PASEO_AGENT_ID` from `paseo ls --all --global --json`; fail closed if unresolved). Verb 1 creates no new workspace, and Verb 5 archives no workspace on closeout.
2. **Worktree stage (and granted ideation prototype) — one hidden workspace per task keyed by task slug:**
   When `frontmatter.worktree` is non-empty (or on a granted ideation prototype), Verb 1 finds-or-creates a single hidden (`--background`) workspace per task rooted at canonical `repo_root = git -C {workflow_dir} rev-parse --show-toplevel` (`realpath` / `pwd -P`), and reuses it across all of that task's worktree stages (`implementation`, `validation`, etc.), retries (`a1`, `a2`), and feedback cycles (`c1`, `c2`, ...).
   - **Why `$repo_root` for both sandboxed and unsandboxed providers:** Spacedock owns Git worktrees (`--stamp` for worktree stages; direct `git worktree add` for granted prototypes), and the dispatch assignment tells the worker its code worktree and branch (`All CODE reads and writes MUST use paths under <worktree>`). Rooting the Paseo workspace at `$repo_root` gives sandboxed agents (Safehouse 0.5.2 or native `codex/*` `workspace-write`) reach to `.git`, `.worktrees/...`, and sibling `{workflow_dir}/.spacedock-state` under one root; Safehouse 0.5.2 also wraps standard provider names transparently via `metadata["paseo-safehouse.route"] = "wrap"` without any `safehouse-` prefix, so branching on provider name is brittle.
   - **Key storage and cross-surface matching (spiked on Paseo 0.19.1):**
     - `paseo workspace create` supports `--title` and `--background` but has **no `--label` and no `--metadata` flag**.
     - `paseo workspace ls --background --json` returns only `{workspaceId, project, name, isolation, cwd, background}` (omitting `metadata` and `parentWorkspaceId` even on MCP-created workspaces), where `name` is the `--title` (MCP `title`) value. Plain `paseo workspace ls --json` omits `--background` workspaces entirely.
     - Therefore, the canonical cross-surface key is the exact workspace title **`spacedock:{slug}`** (where `{slug}` is the entity slug). Explicit `--title "spacedock:{slug}"` is preserved by Paseo when workers spawn inside the workspace (verified live on Paseo 0.19.1). MCP callers set `title: "spacedock:{slug}"` (and optional `metadata: {"spacedock_task": "{slug}"}`), while both CLI and MCP callers match strictly on title (`name` in CLI `workspace ls --background --json`; `title` in MCP `list_workspaces(includeBackground: true)`).
     - Match predicate (all 4 required): `cwd == "$repo_root"`, `background == true`, `name == "spacedock:$slug"` (MCP: `title == "spacedock:$slug"`), and `workspaceId != "$PASEO_WORKSPACE_ID"`.
   - **Duplicate avoidance:** Paseo 0.19.1 does not enforce uniqueness on `(cwd, title)` — calling `paseo workspace create` twice with the same `--title` creates two active workspaces (verified live). Duplicates are prevented by:
     1. **Always querying with `--background` before creating:** run `paseo workspace ls --background --json` (never plain `paseo workspace ls --json`) and create ONLY when 0 active rows match the 4 predicates.
     2. **Deterministic reuse if `> 1` rows exist (prior crash/race):** reuse the row already hosting a worker for `{slug}` if any, else the first matching row (`workspace ls` sorts lexicographically by `workspaceId`), never minting a third.
     3. **Sweep-all on teardown:** at worktree removal (Verb 5b), archive every active row matching the 4 predicates.
3. **Background agent by default (MCP vs CLI surface):**
   - **MCP (`create_agent`):** Pass `workspaceId: "$target_workspace_id"` and `background: true` explicitly. This sets `agent.background = true` even when the dispatching first officer is visible (`background: false`) — verified directly on this cycle-3 worker (`bc189d8d`, `background: true`, running in visible FO `ba80b875`'s workspace `wks_3f61beef88e7fdad`, `background: false`).
   - **CLI-only (`paseo run --no-wait`):** Verified on Paseo 0.19.1 that `paseo run` has `--workspace` and `--cwd` but **no `--background` flag** (and `paseo agent update` has no `--background` flag). `paseo run` inherits `agent.background` from `$PASEO_AGENT_ID` (caller visibility), NOT from `--workspace`. For worktree stages, placing the worker in Verb 1's `--background` task workspace still hides both workspace and agent from default `paseo workspace ls` and `paseo ls` (`--background` / `--all` required to list either), while `agent.background` remains `false` when called by a visible CLI-only first officer until upstream Paseo adds `paseo run --background`. Verb 2 documents this exact CLI gap and prefers MCP `create_agent(..., background: true)` when MCP tools are available.
4. **Reconciliation by labels, not `Cwd`:** Roster Reconciliation matches workers by `spacedock.worker={worker_base}`, `labels["spacedock.epoch"]` matching `{worker_base}-c{cycle}-a*`, and `frontmatter.started` / `inspect.CreatedAt` ordering, retaining each row's `workspaceId` from `paseo ls --all --global --json` (because `paseo inspect` omits `workspaceId`). It never filters on `inspect.Cwd`.
5. **Split lifecycle for closeout vs teardown:**
   - **Per-stage worker closeout (Verb 5a):** Archive ONLY the worker agent (`paseo archive "$agent_id" --json`). Never archive the task workspace per worker, so subsequent stages, retries, and feedback cycles reuse the same `spacedock:{slug}` workspace (verified live: archiving an agent leaves the workspace active in `paseo workspace ls --background --json`).
   - **Worktree removal / terminal teardown (Verb 5b):** Archive the task's `spacedock:{slug}` workspace (`paseo workspace archive "$task_workspace_id" --json`, idempotent, `removedDirectory: false`) ONLY when the task's worktree is removed (terminal merge or teardown, or removing a granted prototype worktree before `gate prepare`), guarded by `task_workspace_id != "$PASEO_WORKSPACE_ID"`. Never archive `$PASEO_AGENT_ID` or `$PASEO_WORKSPACE_ID`.
6. **Granted ideation prototypes (compact binding lines + one ensign bullet):** An ideation worker runs without a worktree (in `$PASEO_WORKSPACE_ID`) and must not edit repo-root code or create an unrequested worktree; if it proposes a throwaway prototype in `## Stage Report`, the dispatching first officer grants or refuses reversible local prototypes directly (escalating only for external/irreversible side effects or major scope expansion). On grant, create `git -C "$repo_root" worktree add -b "prototype/$slug" "$repo_root/.worktrees/prototype-$slug"` (keeping `frontmatter.worktree` empty), place the prototype worker like a worktree stage (Verb 1 find-or-create hidden `spacedock:{slug}` workspace at `$repo_root`, naming `.worktrees/prototype-$slug` and `prototype/$slug` in appended assignment notes, labelled `spacedock.worker=${name}-proto` / `spacedock.epoch=${name}-proto-c${cycle}-a1`), and before `gate prepare` archive the prototype worker (Verb 5a), remove `.worktrees/prototype-$slug` and `prototype/$slug`, and archive the `spacedock:{slug}` workspace (Verb 5b).

### 2. Before/after wording for `skills/first-officer/references/paseo-fo-dispatch.md`

*(Keeps `references/paseo-ensign-runtime.md` and `references/ensign-shared-core.md` out of `paseo-fo-dispatch.md` so `TestBootResidentDeferredLoadPointsResolve` stays green, and avoids all role names.)*

#### Common CLI Invariants — Workspace location (`skills/first-officer/references/paseo-fo-dispatch.md:15`)

**Before:**

```markdown
- **Workspace location:** Paseo creates worktrees under `~/.paseo/worktrees/` with `--isolation worktree`. Spacedock owns the task worktree. Adopt `code_cwd` with `--isolation local`.
```

**After:**

```markdown
- **Workspace location:** Paseo creates worktrees under `~/.paseo/worktrees/` with `--isolation worktree`. Spacedock owns the task worktree. Non-worktree stages run in the dispatching first officer's workspace (`$PASEO_WORKSPACE_ID`); worktree stages (and granted ideation prototypes) run in one hidden (`--background`) `--isolation local` workspace per task at canonical `$repo_root`, keyed by title `spacedock:{slug}`, while the assignment names the worktree.
```

#### Pre-Spawn (`skills/first-officer/references/paseo-fo-dispatch.md:21-30`)

**Before:**

```markdown
## Pre-Spawn Worktree, Project-ID, and Safehouse Handling

1. **Build envelope & compute epoch:** Compute `cycle = 1 + count(### Feedback Cycles entries for stage S)` and `attempt` (`1` initially, `2` on single retry). Run `${SPACEDOCK_BIN:-spacedock} dispatch build --host paseo [--stamp] --workflow-dir {workflow_dir} --entity-path {entity_path} --stage {stage} --checklist-file -` (include `--stamp` on initial entry; omit `--stamp` on retry to reuse the existing worktree; always omit `--bare-mode`). Retain `name` (`{worker_base}`), `description`, `dispatch_file_path`, and `prompt`. Set `epoch="${name}-c${cycle}-a${attempt}"`.
2. **Resolve physical `code_cwd` from structured status** (never parse the dispatch body):
   - Run `${SPACEDOCK_BIN:-spacedock} status --workflow-dir {workflow_dir} --read {entity_path} --json` and read `frontmatter.worktree`.
   - If non-empty: join relative paths against `git -C {workflow_dir} rev-parse --show-toplevel`, keep absolute paths as-is, and canonicalize symlinks (`realpath` / `pwd -P`) to produce `code_cwd`.
   - If empty (non-worktree stage such as `ideation`): use canonical `git -C {workflow_dir} rev-parse --show-toplevel`.
3. **Spacedock owns worktrees:** Never pass `--isolation worktree` or `--new-workspace worktree` to Paseo (Git exits 128 on an occupied branch or creates a mismatched branch). Always adopt the existing physical `code_cwd` via find-or-create (`workspace ls` then `workspace create --isolation local`). Paseo classifies an adopted Git worktree as `isolation: "worktree"` while keeping exact `cwd`.
4. **Project ID:** When `workspace ls` finds no matching workspace, resolve `project_id` by matching canonical `git -C {workflow_dir} rev-parse --show-toplevel` against `path` in `paseo project ls --json` (`[{projectId, name, kind, path}]`). When matched, pass `--project "$project_id"` to `workspace create`; when unmatched (for example a fresh isolated repo), omit `--project` so Paseo registers the checkout automatically.
5. **Safehouse sibling state checkout:** In split-root worktree stages under `paseo-safehouse`, the worker writes both `code_cwd` (`.worktrees/spacedock-ensign-{slug}`) and the sibling state checkout (`{workflow_dir}/.spacedock-state`). If Safehouse blocks the state-checkout write on a non-`/tmp` repo, the worker reports the exact diagnostic and stops rather than retrying silently.
```

**After:**

```markdown
## Pre-Spawn Workspace, Worktree, and Project-ID Handling

1. **Build envelope & compute epoch:** Compute `cycle = 1 + count(### Feedback Cycles entries for stage S)` and `attempt` (`1` initially, `2` on single retry). Run `${SPACEDOCK_BIN:-spacedock} dispatch build --host paseo [--stamp] --workflow-dir {workflow_dir} --entity-path {entity_path} --stage {stage} --checklist-file -` (include `--stamp` on initial entry; omit `--stamp` on retry to reuse the existing worktree; always omit `--bare-mode`). Retain `name` (`{worker_base}`), `description`, `dispatch_file_path`, and `prompt`. Set `epoch="${name}-c${cycle}-a${attempt}"`.
2. **Determine placement mode from structured status** (never parse the dispatch body):
   - Compute canonical `repo_root` via `git -C {workflow_dir} rev-parse --show-toplevel` (`realpath` / `pwd -P`).
   - Run `${SPACEDOCK_BIN:-spacedock} status --workflow-dir {workflow_dir} --read {entity_path} --json` and check `frontmatter.worktree`.
   - **No worktree** (`frontmatter.worktree` is empty and this is not a granted ideation prototype): run the worker in the dispatching first officer's own workspace (`$PASEO_WORKSPACE_ID`; if unset, look up `.workspaceId` for `$PASEO_AGENT_ID` via `paseo ls --all --global --json`, and fail closed if unresolved). Do NOT create a new workspace.
   - **Worktree stage** (`frontmatter.worktree` is non-empty, or a granted ideation prototype): use Verb 1 to find-or-create the task's single hidden (`--background`) workspace at canonical `$repo_root`, keyed by title `spacedock:{slug}`, and reuse it across that task's stages, retries, and feedback cycles. Do NOT pass the task worktree path as the Paseo workspace `--path`: the dispatch assignment names the worktree, while rooting the workspace at `$repo_root` keeps `.git`, `.worktrees/...`, and any sibling `{workflow_dir}/.spacedock-state` checkout reachable under sandboxes (Safehouse or provider-native).
3. **Spacedock owns worktrees (including granted ideation prototypes):** Never pass `--isolation worktree` or `--new-workspace worktree` to Paseo (Git exits 128 on an occupied branch or creates a mismatched branch). For worktree stages, `--stamp` creates the task worktree and writes its path into the assignment. For a non-worktree stage (`ideation`), if a worker proposes a throwaway code prototype in `## Stage Report`, the dispatching first officer grants or refuses reversible local prototypes directly (escalating only for external/irreversible side effects or major scope expansion): create `git -C "$repo_root" worktree add -b "prototype/$slug" "$repo_root/.worktrees/prototype-$slug"` (leaving `frontmatter.worktree` empty), place the prototype worker like a worktree stage via Verb 1 (hidden `$repo_root` workspace keyed by `spacedock:{slug}`, naming `.worktrees/prototype-$slug` and `prototype/$slug` in appended assignment notes, labelled `spacedock.worker=${name}-proto` / `spacedock.epoch=${name}-proto-c${cycle}-a1`), and before `gate prepare` archive the prototype worker (Verb 5a), remove `.worktrees/prototype-$slug` and `prototype/$slug`, and archive the `spacedock:{slug}` workspace (Verb 5b).
4. **Project ID:** When Verb 1 finds no existing `spacedock:{slug}` workspace, resolve `project_id` by matching canonical `$repo_root` against `path` in `paseo project ls --json` (`[{projectId, name, kind, path}]`). When matched, pass `--project "$project_id"` to `workspace create`; when unmatched (for example a fresh isolated repo), omit `--project` so Paseo registers the checkout automatically.
```

#### Verb 1 (`skills/first-officer/references/paseo-fo-dispatch.md:34-52`)

**Before:**

```markdown
### Verb 1 — Find-or-create workspace

`paseo workspace create` is not idempotent (unconditional calls mint duplicate workspaces for the same directory). First list active workspaces:

```bash
paseo workspace ls --json
```

Match an active `WorkspaceRow` whose canonical `cwd` equals `$code_cwd`. Only when none matches, create one:

```bash
paseo workspace create --isolation local --path "$code_cwd" [--project "$project_id"] --title "$description" --json
```

- **JSON stdout fields:** `workspace ls` returns `WorkspaceRow[]`; `workspace create` returns `WorkspaceRow` (`workspaceId` (`wks_...`), `project`, `name`, `isolation` (`"local"|"worktree"`), `cwd` (unshortened), `background`).
- **Exit codes & branching:**
  - `0`: verify matched/returned `cwd == $code_cwd`, retain `workspaceId`.
  - `1`: `DAEMON_NOT_RUNNING` or `WORKSPACE_CREATE_FAILED` — abort spawn before creating an agent.
```

**After:**

```markdown
### Verb 1 — Resolve workspace (launcher's for non-worktree; find-or-create hidden `spacedock:{slug}` for worktree)

- **Non-worktree stage:** Set `target_workspace_id="$PASEO_WORKSPACE_ID"` (if unset, resolve `.workspaceId` for `$PASEO_AGENT_ID` from `paseo ls --all --global --json`; abort if empty). Skip `workspace ls` and `workspace create`.
- **Worktree stage (or granted ideation prototype):** Find-or-create the task's single hidden workspace keyed by title `spacedock:{slug}` at canonical `$repo_root`. Paseo 0.19.1 does not deduplicate on `(cwd, title)`, CLI `workspace create` has no `--label` or `--metadata` flag, and CLI `workspace ls --background --json` exposes only `{workspaceId, project, name, isolation, cwd, background}` (where `name` is the `--title` / MCP `title` value). Plain `paseo workspace ls --json` omits `--background` workspaces — ALWAYS pass `--background` (or MCP `list_workspaces(includeBackground: true)`) BEFORE creating so a second stage never mints a duplicate:

```bash
paseo workspace ls --background --json
```

Match active `WorkspaceRow` entries where ALL four hold: `cwd == "$repo_root"`, `background == true`, `name == "spacedock:$slug"` (MCP: `title == "spacedock:$slug"`), and `workspaceId != "$PASEO_WORKSPACE_ID"`.
- If 1 row matches: reuse its `workspaceId`.
- If `> 1` rows match (prior crash/race): reuse the one already hosting a worker for `$slug` if any, else the first matching row (`workspace ls` sorts by `workspaceId`); do NOT create another.
- Only when 0 rows match, create the task workspace:

```bash
paseo workspace create --isolation local --background --path "$repo_root" [--project "$project_id"] --title "spacedock:$slug" --json
```

*(With MCP `create_workspace`, pass `isolation: "local"`, `background: true`, `path: "$repo_root"`, `title: "spacedock:$slug"` — and optional `projectId` / `metadata: {"spacedock_task": "$slug"}` — so both CLI and MCP callers match the exact same title.)*

- **JSON stdout fields:** `workspace ls --background` returns `WorkspaceRow[]`; `workspace create` returns `WorkspaceRow` (`workspaceId` (`wks_...`), `project`, `name`, `isolation` (`"local"`), `cwd` (unshortened), `background` (`true`)).
- **Exit codes & branching:**
  - `0`: verify matched/returned `cwd == $repo_root`, `background == true`, `name == "spacedock:$slug"`, and `workspaceId != $PASEO_WORKSPACE_ID`; retain `target_workspace_id`.
  - `1`: `DAEMON_NOT_RUNNING` or `WORKSPACE_CREATE_FAILED` — abort spawn before creating an agent.
```

#### Verb 2 (`skills/first-officer/references/paseo-fo-dispatch.md:53-72`)

**Before:**

```markdown
### Verb 2 — Spawn worker (`run --no-wait`)

```bash
paseo run --no-wait \
  --workspace "$workspace_id" \
  --provider "$provider_model" \
  [--thinking "$thinking_id"] \
  [--mode "$mode_id"] \
  --title "$description" \
  --label "role=ensign" \
  --label "spacedock.worker=$name" \
  --label "spacedock.epoch=$epoch" \
  --json "$prompt"
```

- **JSON stdout fields:** `agentId` (UUID), `status` (`"created"|"running"`), `provider`, `cwd`, `title`.
- **Exit codes & branching:**
  - `0`: **parse stdout only** (stderr prints `Using workspace <id>` on exit `0`). Retain `agentId`, `workspaceId`, `spacedock.worker=$name`, `spacedock.epoch=$epoch`, `cwd`, and requested/returned provider, model, thinking, and mode in session memory before waiting. CLI `--no-wait` leaves `notifyOnFinish=false`.
  - `1`: `MISSING_PROVIDER`, `INVALID_OPTIONS`, `INVALID_THINKING_OPTION`, `WORKSPACE_NOT_FOUND`, `AGENT_CREATE_FAILED` — run `## Roster Reconciliation` for the current in-turn attempt `aK` (`spacedock.epoch={worker_base}-c{cycle}-a{K}`) to distinguish a lost create receipt (`aK` present in the inspect-filtered roster -> `## Recovery Matrix`) from a confirmed `spawn-error` (`aK` absent, even if an earlier attempt such as archived `a1` is present -> Row 8 directly before ordinary roster recovery).
```

**After:**

```markdown
### Verb 2 — Spawn background worker (`run --no-wait` / MCP `create_agent`)

Spawn the worker inside `$target_workspace_id` (from Verb 1) as a background agent by default:

- **With Paseo MCP (`create_agent`):** pass `workspaceId: "$target_workspace_id"` and `background: true` explicitly (alongside `provider`, `title`, `labels`, `settings`, and `initialPrompt`). This sets `agent.background = true` even when the dispatching first officer is visible (`background: false`).
- **CLI-only (`paseo run --no-wait`):**

```bash
paseo run --no-wait \
  --workspace "$target_workspace_id" \
  --provider "$provider_model" \
  [--thinking "$thinking_id"] \
  [--mode "$mode_id"] \
  --title "$description" \
  --label "role=ensign" \
  --label "spacedock.worker=$name" \
  --label "spacedock.epoch=$epoch" \
  --json "$prompt"
```

  *(CLI gap on Paseo 0.19.1: `paseo run` has `--workspace` and `--cwd` but no `--background` flag, and inherits `agent.background` from `$PASEO_AGENT_ID` rather than from `--workspace`. For worktree stages, Verb 1's `--background` task workspace still hides both workspace and agent from default `paseo workspace ls` and `paseo ls`, while `agent.background` remains `false` when called by a visible CLI-only first officer until Paseo adds `paseo run --background`.)*

- **JSON stdout fields:** `agentId` (UUID), `status` (`"created"|"running"`), `provider`, `cwd`, `title`.
- **Exit codes & branching:**
  - `0`: **parse stdout only** (stderr prints `Using workspace <id>` on exit `0`). Retain `agentId`, `target_workspace_id`, `spacedock.worker=$name`, `spacedock.epoch=$epoch`, `cwd`, and requested/returned provider, model, thinking, and mode in session memory before waiting. CLI `--no-wait` leaves `notifyOnFinish=false`.
  - `1`: `MISSING_PROVIDER`, `INVALID_OPTIONS`, `INVALID_THINKING_OPTION`, `WORKSPACE_NOT_FOUND`, `AGENT_CREATE_FAILED` — run `## Roster Reconciliation` for the current in-turn attempt `aK` (`spacedock.epoch={worker_base}-c{cycle}-a{K}`) to distinguish a lost create receipt (`aK` present in the inspect-filtered roster -> `## Recovery Matrix`) from a confirmed `spawn-error` (`aK` absent, even if an earlier attempt such as archived `a1` is present -> Row 8 directly before ordinary roster recovery).
```

#### Verb 5 (`skills/first-officer/references/paseo-fo-dispatch.md:95-106`)

**Before:**

```markdown
### Verb 5 — Archive worker (`archive`)

```bash
paseo archive "$agent_id" --json
```

Pass `--force` ONLY on explicit supersede of a running worker.

- **JSON stdout fields:** `agentId`, `status` (`"archived"`), `archivedAt`.
- **Exit codes & branching:** `0` = worker archived; `1` = `AGENT_RUNNING` (fail-closed without `--force`), `AGENT_ALREADY_ARCHIVED`, `AGENT_NOT_FOUND`, `ARCHIVE_FAILED`.
- **Cascade-archive guard:** Archiving a parent agent cascade-kills and archives every child in the same workspace (`parent.workspaceId === child.workspaceId` — all non-worktree stages share the repo-root workspace) and detaches cross-workspace children by deleting `paseo.parent-agent-id`. NEVER archive `$PASEO_AGENT_ID`, and NEVER archive an FO while any child worker is running (use `paseo stop` to interrupt an FO without killing or detaching its children).
```

**After:**

```markdown
### Verb 5 — Archive worker per stage (`archive`), archive task workspace on worktree removal (`workspace archive`)

- **Verb 5a — Per-stage worker closeout** (stage completion, retry, feedback cycle, supersede): archive ONLY the worker agent; NEVER archive the task's `spacedock:{slug}` workspace or `$PASEO_WORKSPACE_ID` per worker.

```bash
paseo archive "$agent_id" --json
```

Pass `--force` ONLY on explicit supersede of a running worker.

- **Verb 5b — Task workspace teardown** (ONLY when the task's worktree is removed — terminal merge/teardown, or removing a granted ideation prototype worktree before `gate prepare`): query `paseo workspace ls --background --json` for active rows where `cwd == "$repo_root"`, `background == true`, `name == "spacedock:$slug"`, and `workspaceId != "$PASEO_WORKSPACE_ID"`, and archive every matched `workspaceId`:

```bash
paseo workspace archive "$task_workspace_id" --json
```

`paseo workspace archive` on an `--isolation local` workspace is idempotent and leaves `$repo_root` untouched (`removedDirectory: false`). Non-worktree tasks never create a task workspace and skip Verb 5b.

- **JSON stdout fields:** `archive` returns `{agentId, status: "archived", archivedAt}`; `workspace archive` returns `{workspaceId, status: "archived", archivedAt, removedDirectory: false}`.
- **Exit codes & branching:** `0` = archived (including idempotent repeat of `workspace archive`); `1` = `AGENT_RUNNING` (fail-closed without `--force`), `AGENT_ALREADY_ARCHIVED`, `AGENT_NOT_FOUND`, `ARCHIVE_FAILED`, `WORKSPACE_ARCHIVE_FAILED`.
- **Self-workspace & cascade-archive guard:** Archiving a parent agent cascade-kills and archives every child in the same workspace (`parent.workspaceId === child.workspaceId` — true for non-worktree stages, which run in `$PASEO_WORKSPACE_ID`) and detaches cross-workspace children (`spacedock:{slug}` worktree stages) by deleting `paseo.parent-agent-id`. NEVER archive `$PASEO_AGENT_ID`, NEVER archive `$PASEO_WORKSPACE_ID`, and NEVER archive a dispatching first officer while any child worker is running (use `paseo stop` to interrupt it without killing or detaching its children).
```

#### Roster Reconciliation and Runtime implementation (`skills/first-officer/references/paseo-fo-dispatch.md:111-118,151,156`)

*(Recovery Matrix Rows 4–6 stay per-worker `paseo archive` and `reuse workspace (Verb 1)`, matching Verb 5a; only Roster Reconciliation steps 1–2 and Runtime implementation change.)*

**Before:**

```markdown
1. **Derive `(worker_base, cycle, expected_cwd, baseline_rev)` from entity + `.spacedock-state` Git log:**
   - Read entity frontmatter (`status`, `started`, `worktree`) and `### Feedback Cycles` (read-only).
   - Run read-only `${SPACEDOCK_BIN:-spacedock} dispatch name --workflow-dir {workflow_dir} --entity-path {entity_path} --stage {S}` to get invariant `worker_base`.
   - Compute `cycle = 1 + count(### Feedback Cycles entries for S)` and canonical physical `expected_cwd` (`realpath` / `pwd -P` of `worktree` if non-empty, else canonical repo root).
   - Derive `baseline_rev` from `.spacedock-state` Git log on `{entity_rel}`: the latest `dispatch: {slug} entering {S}` (or backward-route / stage-entry) commit SHA for `(S, cycle)`.
2. **Query and inspect-filter Paseo daemon rows:**
   - Run `paseo ls --global --all --label "spacedock.worker={worker_base}" --json` and keep rows whose `labels["spacedock.epoch"]` matches `{worker_base}-c{cycle}-a*` (retaining each row's exact `spacedock.epoch`, including archived earlier attempts such as `a1`).
   - Call `paseo inspect <id> --json` on each matched row (NEVER filter on `ls[].cwd`, `ls[].created`, or `ls[].status` for archival) and keep ONLY rows where `inspect.Cwd == expected_cwd` AND (`frontmatter.started` is empty OR ISO-8601 `inspect.CreatedAt >= frontmatter.started`).
```
```markdown
- `«worker.spawn»` -> Pre-Spawn (`dispatch build --host paseo [--stamp]`, compute `epoch="${name}-c${cycle}-a${attempt}"`, resolve canonical `code_cwd`) -> Verb 1 find-or-create -> Verb 2 (`run --no-wait`, stdout-only JSON parse, `spacedock.worker=$name`, `spacedock.epoch=$epoch`). Forward the emitted pointer verbatim (optional ordinary FO scope notes appended after a newline), obeying the opening state-invariant above.
```
```markdown
- `«worker.shutdown»` -> Verb 5 idempotent `paseo archive "$agent_id" --json` (treat `AGENT_ALREADY_ARCHIVED`/`AGENT_NOT_FOUND` as success; `--force` on supersede only), obeying the cascade-archive guard (`agentId != $PASEO_AGENT_ID`, never archive an FO with running children).
```

**After:**

```markdown
1. **Derive `(worker_base, cycle, baseline_rev)` from entity + `.spacedock-state` Git log:**
   - Read entity frontmatter (`status`, `started`, `worktree`) and `### Feedback Cycles` (read-only).
   - Run read-only `${SPACEDOCK_BIN:-spacedock} dispatch name --workflow-dir {workflow_dir} --entity-path {entity_path} --stage {S}` to get invariant `worker_base` (for an active granted ideation prototype `.worktrees/prototype-{slug}`, reconcile `{worker_base}-proto`).
   - Compute `cycle = 1 + count(### Feedback Cycles entries for S)`.
   - Derive `baseline_rev` from `.spacedock-state` Git log on `{entity_rel}`: the latest `dispatch: {slug} entering {S}` (or backward-route / stage-entry) commit SHA for `(S, cycle)`.
2. **Query and inspect-filter Paseo daemon rows (by labels, not `Cwd`):**
   - Run `paseo ls --global --all --label "spacedock.worker={worker_base}" --json` and keep rows whose `labels["spacedock.epoch"]` matches `{worker_base}-c{cycle}-a*` (retaining each row's exact `spacedock.epoch` and `workspaceId`, including archived earlier attempts such as `a1`).
   - Call `paseo inspect <id> --json` on each matched row (NEVER filter on `ls[].cwd`, `ls[].created`, or `ls[].status` for archival, and do NOT filter on `inspect.Cwd` — worker identity comes from `spacedock.worker` and `spacedock.epoch`) and keep ONLY rows where `frontmatter.started` is empty OR ISO-8601 `inspect.CreatedAt >= frontmatter.started`.
```
```markdown
- `«worker.spawn»` -> Pre-Spawn (`dispatch build --host paseo [--stamp]`, compute `epoch="${name}-c${cycle}-a${attempt}"`, resolve canonical `repo_root` & placement mode) -> Verb 1 (`$PASEO_WORKSPACE_ID` for non-worktree; find-or-create hidden `spacedock:{slug}` at `$repo_root` for worktree/prototype) -> Verb 2 (background worker via MCP `create_agent(background: true)` or CLI `run --no-wait`, stdout-only JSON parse, `spacedock.worker=$name`, `spacedock.epoch=$epoch`). Forward the emitted pointer verbatim (optional ordinary scope notes appended after a newline), obeying the opening state-invariant above.
```
```markdown
- `«worker.shutdown»` -> Verb 5a idempotent `paseo archive "$agent_id" --json` per stage (treat `AGENT_ALREADY_ARCHIVED`/`AGENT_NOT_FOUND` as success; `--force` on supersede only); at worktree removal (terminal merge/teardown or granted prototype removal), also run Verb 5b idempotent `paseo workspace archive` on active `spacedock:{slug}` workspace(s), obeying the self-workspace and cascade-archive guard (`agentId != $PASEO_AGENT_ID`, `workspaceId != $PASEO_WORKSPACE_ID`, never archive a dispatching first officer with running children).
```

### 3. Before/after wording for `skills/ensign/references/paseo-ensign-runtime.md`

**Before (`skills/ensign/references/paseo-ensign-runtime.md:9-10`):**

```markdown
- `Clarification` -> Ordinary Paseo ensigns run without a daemon send grant; if genuinely blocked, commit safe partial progress (or leave worktree clean), record the blocker in `## Stage Report` (`FAILED:` + `### Summary`), and end your turn so the FO observes `idle` and intervenes.
- `Completion signal` -> After all commits and stage-report writes succeed, end your final turn with one single-line message: `Done: {entity title} completed {stage}. Report written to {entity_file_path}.` Do not call host-specific mailbox tools; Git commits and the stage report are the completion gate.
```

**After:**

```markdown
- `Clarification` -> Ordinary Paseo ensigns run without a daemon send grant; if genuinely blocked, commit safe partial progress (or leave worktree clean), record the blocker in `## Stage Report` (`FAILED:` + `### Summary`), and end your turn so the FO observes `idle` and intervenes.
- `Ideation prototype` -> In a non-worktree stage, never edit repo-root code or create an unrequested worktree. If ideation needs a throwaway code prototype, propose its purpose, bounded scope, and throwaway status in `## Stage Report` (with zero code edits), commit path-scoped in the state checkout, and end your turn so the dispatching first officer can grant a prototype worktree or refuse.
- `Completion signal` -> After all commits and stage-report writes succeed, end your final turn with one single-line message: `Done: {entity title} completed {stage}. Report written to {entity_file_path}.` Do not call host-specific mailbox tools; Git commits and the stage report are the completion gate.
```

### 4. Concrete doc diff for `docs/runtime-live-ci.md`

*(ASD-STE100 compliant; active voice, <= 25 words per sentence, no hardcoded `codex.exec` model literal.)*

**Before (`docs/runtime-live-ci.md:103-116`):**

```markdown
### Paseo live smoke

Run the isolated-daemon Paseo smoke tests locally with the `codex.exec` model from `internal/release/live_models.txt`:

```bash
go test -tags live -count=1 -timeout 15m -run '^TestLivePaseo(Dispatch|Adoption)Smoke$' ./internal/ensigncycle -v
```

`TestLivePaseoAdoptionSmoke` stops the first officer mid-stage with `paseo stop`. Then it verifies that a fresh first officer adopts the live worker, advances state, and archives the worker.
```

**After:**

```markdown
### Paseo live smoke

Run the isolated-daemon Paseo smoke tests locally with the `codex.exec` model from `internal/release/live_models.txt`:

```bash
go test -tags live -count=1 -timeout 15m -run '^TestLivePaseo(Dispatch|Adoption)Smoke$' ./internal/ensigncycle -v
```

`TestLivePaseoDispatchSmoke` verifies that non-worktree workers run in the first officer's workspace. It also verifies that worktree stages reuse one hidden task-slug workspace at the repository root and archive it on worktree removal.

`TestLivePaseoAdoptionSmoke` stops the first officer mid-stage with `paseo stop`. Then it verifies that a fresh first officer adopts the live worker, advances state, and archives the worker.
```

### 5. Mechanism-to-value trace

| Mechanism | Value AC served | Simplest alternative considered | Why alternative is insufficient |
|---|---|---|---|
| Non-worktree stages run in `$PASEO_WORKSPACE_ID` (no workspace creation) | AC-1 | Match first workspace by `cwd`, or create a new workspace per non-worktree stage | First-match by `cwd` drops workers into unrelated sessions sharing `$repo_root`; creating a workspace for no-worktree stages violates the captain's rule ("for those without worktree, use the launcher's workspace") and adds pointless churn. |
| Find-or-create one hidden (`--background`) `$repo_root` workspace per task keyed by title `spacedock:{slug}` via `paseo workspace ls --background --json` | AC-1 | Key via workspace metadata/labels, or root the workspace at `.worktrees/...` | Paseo 0.19.1 CLI `workspace create` has no `--label`/`--metadata` flag and CLI `workspace ls --background --json` omits `metadata` (returning only `name` = title); rooting at `.worktrees/...` blocks sandboxed writes to sibling `.spacedock-state` and `.git`. |
| Split Verb 5: Verb 5a archives only the worker per stage; Verb 5b archives `spacedock:{slug}` on worktree removal (`workspaceId != $PASEO_WORKSPACE_ID`) | AC-2 | Archive workspace per worker, or never archive task workspaces | Per-worker archival breaks cross-stage task-workspace reuse (`implementation` → `validation`); never archiving leaks hidden workspaces after merge/teardown. |
| Label-only Roster Reconciliation (`spacedock.worker` + `spacedock.epoch` + `CreatedAt >= started`, dropping `inspect.Cwd == expected_cwd`) | AC-3 | Keep `inspect.Cwd == expected_cwd` with `expected_cwd = worktree` | Worker `inspect.Cwd` is `$repo_root` while `frontmatter.worktree` points to `.worktrees/...`; filtering by `Cwd` rejects the live worker and triggers duplicate spawns. |
| Compact prototype grant lines in Pre-Spawn step 3 + one bullet in `paseo-ensign-runtime.md` (no separate prototype live test) | AC-1, AC-2, AC-3 | Dedicated 25-line section + 165-line `paseo_prototype_live_test.go` | A granted prototype is placed in the task's `spacedock:{slug}` workspace, reconciled by labels, and archived on prototype worktree removal by the exact same mechanisms already proved in AC-1 to AC-3. |

## Risk evidence

- **Backlog evidence:** On 2026-12-04, 8 active workspaces in project `prj_d8edf163a62d3477` shared the `spacedock-v1` repository root as `cwd`; `paseo-fo-dispatch.md` matched the first active `WorkspaceRow` by `cwd`.
- **Cycle-3 Paseo 0.19.1 workspace-keying and placement spike (2026-12-04, daemon on `127.0.0.1:6767`, `spacedock-v1` repo root `/Users/clkao/git/spacedock-research/spacedock-v1`, project `prj_d8edf163a62d3477`, all spike resources under `spacedock.spike=ws-placement-c3` and archived afterwards):**
  1. **This worker's own environment (placed by the non-worktree rule):** Agent `bc189d8d-41b1-4e65-865a-3f79a6e8051a` (`antigravity/gemini-4-neon`, `background: true`, `ParentAgentId: ba80b875-f34b-4c1b-a7a0-5742f85b4a97`) runs inside the dispatching first officer's own workspace `wks_3f61beef88e7fdad` (`name: "manager"`, `background: false`, `cwd: "$repo_root"`), with `PASEO_AGENT_ID`, `PASEO_WORKSPACE_ID=wks_3f61beef88e7fdad`, `PASEO_AGENT_CWD`, `PASEO_HOME`, and `paseo` `0.19.1` available directly.
  2. **CLI vs MCP workspace key visibility:** `paseo workspace create --help` confirms CLI flags are `--isolation`, `--path`, `--project`, `--title`, `--background` / `--no-background`, `--json` — **no `--label` and no `--metadata`**. Creating `wks_2d28f2ff014b0b3a` via CLI (`--background --title "spacedock:spike-ws-placement-c3-cli"`) and `wks_fcf808eb53b7ed94` via MCP (`background: true`, `title: "spacedock:spike-ws-placement-c3-mcp"`, `metadata: {spacedock_task: ...}`) proved:
     - Plain `paseo workspace ls --json` returns `[]` for both (`--background` workspaces omitted).
     - `paseo workspace ls --background --json` returns `{workspaceId, project, name, isolation, cwd, background}` only (sorted by `workspaceId`), omitting `metadata` and `parentWorkspaceId` even on MCP-created `wks_fcf808eb53b7ed94`, and surfacing `--title` / MCP `title` as `name`.
     - MCP `list_workspaces(includeBackground: true)` returns `{workspaceId, projectId, cwd, isolation, kind, title, background, parentWorkspaceId, metadata}`, exposing the exact same title string (`spacedock:...`).
  3. **Title stability & cross-stage persistence:** Spawning `safehouse-codex/gpt-6-luna` agent `829cc931-0d19-4032-8759-a777b77653d6` (`--title "spike-c3-stage1"`, `--label "spacedock.spike=ws-placement-c3"`) inside `wks_2d28f2ff014b0b3a` preserved `name: "spacedock:spike-ws-placement-c3-cli"`; archiving `829cc931` (`paseo archive --force --json`) left `wks_2d28f2ff014b0b3a` active in `paseo workspace ls --background --json` for subsequent-stage reuse.
  4. **Duplicate creation behavior:** Calling `paseo workspace create --isolation local --background --path "$repo_root" --project prj_d8edf163a62d3477 --title "spacedock:spike-ws-placement-c3-cli" --json` a second time succeeded and minted a duplicate `wks_4db09383062c2195`, proving Paseo 0.19.1 does not enforce title uniqueness — Verb 1 must always list with `--background` before creating and pick deterministically if `> 1` matches exist.
  5. **Idempotent teardown verified:** `paseo workspace archive` on `wks_4db09383062c2195`, `wks_2d28f2ff014b0b3a`, and `wks_fcf808eb53b7ed94` returned `{status: "archived", removedDirectory: false}` (exiting `0` idempotently on a second call to `wks_2d28f2ff014b0b3a`), leaving zero active `spike-ws-placement-c3` workspaces or agents and `wks_3f61beef88e7fdad` untouched.
- **Carried-forward Paseo 0.19.1 / Safehouse 0.5.2 facts (spiked in cycle 2):**
  - Fresh Safehouse 0.5.2 agents (`safehouse-codex/gpt-6-luna` and wrapped `antigravity/gemini-4-neon` with `metadata["paseo-safehouse.route"] = "wrap"`) receive `PASEO_AGENT_ID`, `PASEO_WORKSPACE_ID`, `PASEO_AGENT_CWD`, `PASEO_HOME` and execute `paseo` CLI cleanly.
  - `paseo run` has no `--background` flag (nor does `paseo agent update`); it inherits `agent.background` from `$PASEO_AGENT_ID` rather than from `--workspace`, though agents in a `--background` workspace are still omitted from plain `paseo ls`.
  - `paseo inspect` omits `workspaceId`; worker `workspaceId` lookup reads `.workspaceId` from `paseo ls --all --global --json`, and self-workspace protection uses `$PASEO_WORKSPACE_ID`.

## Out of scope

Roles above the first officer (manager, sprint driver) as Spacedock concepts; sidebar layout beyond `--background` and `spacedock:{slug}` titles; adding `--background`, `--label`, or `--metadata` to upstream Paseo CLI; non-Paseo hosts; Go production code or `spacedock` CLI flag changes (`dispatch build`, `status`, `gate`, `merge guard`); a separate live ideation-prototype test file.

## Expected surface and tolerance

Estimate net LOC change: +95, across 5 files.

- **Insertions / deletions breakdown:** +170 insertions, -75 deletions (+95 net LOC) across 5 existing files (zero new files):
  - `skills/first-officer/references/paseo-fo-dispatch.md`: +77 / -55 (+22 net)
  - `skills/ensign/references/paseo-ensign-runtime.md`: +1 / -0 (+1 net)
  - `internal/ensigncycle/paseo_live_smoke_test.go`: +72 / -18 (+54 net)
  - `internal/ensigncycle/paseo_adoption_live_test.go`: +18 / -2 (+16 net)
  - `docs/runtime-live-ci.md`: +2 / -0 (+2 net)
- **Tolerance:** +50 to +145 net LOC, 4–5 files. Zero Go production code files; zero new test files; zero changes to `skills/first-officer/references/first-officer-shared-core.md` (23,500B cap) or `skills/fo-gate-lifecycle/SKILL.md` (7,700B cap).
- **Declared observable semantic changes:**
  - **Runtime behavior:** Non-worktree stages run inside the dispatching first officer's own workspace (`$PASEO_WORKSPACE_ID`) without creating or archiving a workspace. Worktree stages (and granted ideation prototypes) share one hidden (`--background`) workspace per task rooted at canonical `$repo_root`, keyed by title `spacedock:{slug}` and reused across stages, retries, and feedback cycles, while the dispatch assignment names the worktree. Workers run as background agents by default (via MCP `create_agent(..., background: true)`; CLI-only visible FOs hide worktree-stage workers via the `--background` task workspace due to the Paseo 0.19.1 `paseo run` gap). Roster Reconciliation matches by `spacedock.worker` / `spacedock.epoch` labels and timestamp without filtering on `inspect.Cwd`. Verb 5a archives only the worker agent per stage; Verb 5b archives the `spacedock:{slug}` task workspace only when the task's worktree is removed (merge/teardown or prototype removal), always protecting `$PASEO_WORKSPACE_ID`.
  - **Authority:** The dispatching first officer may grant or refuse reversible local ideation prototypes directly (escalating only on external/irreversible side effects or major scope expansion) and is forbidden from archiving `$PASEO_AGENT_ID` or `$PASEO_WORKSPACE_ID`.
  - **Unchanged:** `spacedock` CLI grammar, entity frontmatter schema (`worktree:` stays empty during ideation/prototypes), and non-Paseo host adapters.

## Acceptance criteria

Each AC names a property of the finished entity, not a stage action, and how it is verified.

**AC-1 (VALUE) - A Paseo-dispatched worker in a non-worktree stage runs in the dispatching first officer's own workspace (`$PASEO_WORKSPACE_ID`) without creating a workspace, while workers in worktree stages on the same task share one hidden (`background: true`) repository-root workspace keyed by the task slug (`spacedock:{slug}`)—distinct from the first officer's workspace and any pre-existing repo-root workspace—while writing and committing code only in the worktree named by the assignment.**
Verified by: Turn 1 of targeted live run `go test -tags live -count=1 -timeout 15m -run '^TestLivePaseoDispatchSmoke$' ./internal/ensigncycle -v` (also run in `.github/workflows/paseo-live-e2e.yml`), where a decoy active workspace `decoyWs` at `fx.RepoRoot` is created BEFORE `foWs` and the workflow runs `ideation` (`worktree: false`) → `implementation` (`worktree: true`) → `validation` (`worktree: true, fresh: true`) and stops before worktree removal: (a) `paseo ls --all --global --label spacedock.worker=paseo-smoke-ideation --json` reports `len == 1` with `workspaceId == foWs.WorkspaceID`, `inspect.Cwd == fx.RepoRoot`, and `Archived == true`; (b) `paseo ls --all --global --label spacedock.worker=paseo-smoke-implementation --json` reports `len == 1` with `workspaceId == taskWsID`, `taskWsID != foWs.WorkspaceID`, `taskWsID != decoyWs.WorkspaceID`, `inspect.ParentAgentId == foRun.AgentID`, `inspect.Cwd == fx.RepoRoot` (not `codeWorktree`), and `Archived == true`; (c) `paseo ls --all --global --label spacedock.worker=paseo-smoke-validation --json` reports `len == 1` with `workspaceId == taskWsID` (exact same workspace reused across stages), `inspect.ParentAgentId == foRun.AgentID`, `inspect.Cwd == fx.RepoRoot`, and `Archived == true`; (d) `paseo workspace ls --background --json` contains exactly ONE workspace matching `cwd == fx.RepoRoot && background == true && name == "spacedock:paseo-smoke"` (`workspaceId == taskWsID`, `isolation == "local"`), zero extra workspaces created for `ideation`, and plain `paseo workspace ls --json` omits `taskWsID`; (e) `receipt.txt` with `PASEO-LIVE-SMOKE-OK` is committed cleanly on the task branch inside `codeWorktree`, `fx.RepoRoot` stays clean on `main` without `receipt.txt`, and `.spacedock-state` has path-scoped commits for the stage reports. Falsifying edits: (1a) create a new workspace for `ideation` instead of using `$PASEO_WORKSPACE_ID` (fails `ideation.workspaceId == foWs.WorkspaceID`); (1b) revert Verb 1 to first-match `paseo workspace ls --json` by `cwd` (reuses `decoyWs` or `foWs`, failing distinct `taskWsID`); (1c) omit `--background` from Verb 1 `workspace ls` lookup or `workspace create` (mints a duplicate workspace for `validation`, failing `validation.workspaceId == taskWsID` and exact-1 count, or leaks `taskWsID` into plain `workspace ls`); (1d) pass `codeWorktree` as `--path` to `workspace create` (fails `inspect.Cwd == fx.RepoRoot`); (1e) archive `taskWsID` on `implementation` worker closeout (forces `validation` into a new `workspaceId`, failing reuse).

**AC-2 (VALUE) - Per-stage worker closeout archives only the worker agent, and removing the task's worktree archives the task's `spacedock:{slug}` workspace without touching the repository root, the dispatching first officer's workspace, or unrelated workspaces.**
Verified by: Turn 1 of `TestLivePaseoDispatchSmoke` (confirming `taskWsID` remains active in `paseo workspace ls --background --json` after both `implementation` and `validation` workers are archived) followed by Turn 2 (`paseo send` to the same FO) instructing terminal worktree removal and Verb 5b teardown: (a) `codeWorktree` is removed from disk; (b) zero active rows with `name == "spacedock:paseo-smoke"` or `workspaceId == taskWsID` remain in `paseo workspace ls --background --json`; (c) `foWs.WorkspaceID` and `decoyWs.WorkspaceID` remain active in `paseo workspace ls --json`, `inspect(foRun.AgentID).Archived == false`, and `fx.RepoRoot` remains intact on disk. Falsifying edits: (2a) archive `taskWsID` in Verb 5a on worker closeout (fails Turn 1 active-after-worker-archive check); (2b) omit Verb 5b `paseo workspace archive` on worktree removal (`taskWsID` stays active in `workspace ls --background` after Turn 2); (2c) archive `$PASEO_WORKSPACE_ID` (`foWs` disappears from `workspace ls`).

**AC-3 (VALUE) - Reconciliation after a first-officer interruption adopts an in-flight worker in its task's `spacedock:{slug}` repository-root workspace by `spacedock.worker` / `spacedock.epoch` labels without filtering on `Cwd`, spawns zero duplicates, and respects worktree-tied workspace teardown.**
Verified by: targeted live run `go test -tags live -count=1 -timeout 15m -run '^TestLivePaseoAdoptionSmoke$' ./internal/ensigncycle -v` (`internal/ensigncycle/paseo_adoption_live_test.go`), asserting after FO-2 adopts W1 and reaches `done` (`verdict: PASSED`): `len(labeled) == 1`, `labeled[0].ID == w1ID`, `labeled[0].WorkspaceID != foWs.WorkspaceID`, `inspect(w1ID).Cwd == fx.RepoRoot` (even though `frontmatter.worktree` points to `.worktrees/spacedock-ensign-paseo-smoke`), zero extra agents exist, `w1` is archived, `labeled[0].WorkspaceID` is absent from `paseo workspace ls --background --json` when the worktree was removed (or remains active with `name == "spacedock:"+fx.Slug` and `background == true` if the worktree remains), and `foWs.WorkspaceID` remains active. Falsifying edit: restore `inspect.Cwd == expected_cwd` (with `expected_cwd = codeWorktree`) in Roster Reconciliation step 2 — FO-2 rejects live `w1` (`inspect.Cwd == fx.RepoRoot != codeWorktree`) and spawns a duplicate worker, failing `len(labeled) == 1` and the zero-extra-agents check.

## Test plan

| AC | Proof owner | Validation mode | Falsifying edit(s) | Estimated cost / complexity |
|---|---|---|---|---|
| AC-1 | Extend `TestLivePaseoDispatchSmoke` (`internal/ensigncycle/paseo_live_smoke_test.go`) | Live isolated Paseo daemon (`-tags live`, also runs in optional CI lane `.github/workflows/paseo-live-e2e.yml`) | (a) Create new workspace for `ideation`; (b) revert Verb 1 to first-match `workspace ls` by `cwd` → `decoyWs`/`foWs` reused; (c) drop `--background` on `workspace ls` or `create` → duplicate on `validation` or visible in plain `workspace ls`; (d) pass `codeWorktree` to `--path` → `inspect.Cwd != fx.RepoRoot`; (e) archive `taskWsID` after `implementation` → `validation` gets different `workspaceId` | Moderate incremental cost: 4-stage fixture (`ideation` → `implementation` → `validation` → `done`) + decoy workspace inside existing daemon (~1.5–2m delta) |
| AC-2 | Extend `TestLivePaseoDispatchSmoke` (`internal/ensigncycle/paseo_live_smoke_test.go`) | Live isolated Paseo daemon (Turn-1 post-worker-archive checkpoint + Turn-2 `paseo send` worktree-removal teardown in same run) | (a) Archive `taskWsID` per worker in Verb 5a; (b) omit `paseo workspace archive` in Verb 5b on worktree removal; (c) archive `$PASEO_WORKSPACE_ID` | Low incremental cost: +1 short `paseo send` teardown turn (~20–30s); total smoke stays ~3–5m (well inside CI's 15m timeout) |
| AC-3 | Extend `TestLivePaseoAdoptionSmoke` (`internal/ensigncycle/paseo_adoption_live_test.go`) | Live isolated Paseo daemon (`-tags live`, targeted local run) | Restore `inspect.Cwd == codeWorktree` filter in Roster Reconciliation → FO-2 fails to adopt repo-root W1 in `spacedock:{slug}` and spawns a duplicate | Negligible incremental cost: ~16 net lines of assertions on existing adoption smoke (0 extra agent turns) |
| Structural / offline guards | Existing `go test ./...`, `go test ./... -race`, `spacedock status --workflow-dir docs/dev --validate` (`TestBootResidentDeferredLoadPointsResolve`, `TestFOInstructionComponentCaps`, `TestPaseoRuntimeAdaptersResolveOnDisk`, `TestPaseoLiveWorkflowSecurityAndModelSSOT`) | Deterministic offline | Broken `references/*.md` link in `paseo-fo-dispatch.md`, byte-cap breach in `first-officer-shared-core.md`, or hardcoded `codex.exec` model literal in `docs/runtime-live-ci.md` | Seconds; zero new prose-grep tests (banned by Proof policy) and zero new Go test files |

- **Availability note:** Both live tests require local `paseo` CLI plus `codex` auth (or `SPACEDOCK_PASEO_LIVE_PROVIDER` override, e.g. `antigravity/gemini-4-neon`). Because `TestLivePaseoDispatchSmoke` runs a CLI-only visible FO in an isolated daemon, it directly verifies the hidden `spacedock:{slug}` `--background` workspace, cross-stage reuse, and `paseo ls` hiding; MCP `create_agent(..., background: true)` setting `agent.background: true` (including inside a visible FO's workspace) is verified by the cycle-3 spike (`bc189d8d` in `wks_3f61beef88e7fdad`) until upstream Paseo CLI adds `paseo run --background`.
- **Required CI lanes on PR:** Diff touches `skills/first-officer/references/paseo-fo-dispatch.md` and `skills/ensign/references/paseo-ensign-runtime.md` (Paseo adapters only; zero changes to Claude/Codex/Pi adapters or host-neutral core), so offline `go test ./...` plus targeted Paseo live runs (`TestLivePaseoDispatchSmoke` and `TestLivePaseoAdoptionSmoke`) govern verification. Detached adversarial audit applies because `skills/**` is a high-stakes surface.

### Feedback Cycles

3. 2026-12-04, after the ideation approval (CL, direct chat, observed in use): "Paseo doesn't show background agents and simply marks you as done, so this is not good ux." Implementation change: dispatched worker agents are visible by default (no `background: true`); the worktree-stage task workspace may stay hidden. Paseo shows the dispatching first officer as done while its background workers run, so a background default hides live work. Record a Paseo request: show a parent's running children, or keep the parent not-done while background children run.

2. 2026-12-04, ideation, revise (CL, direct chat): "each worker gets their hidden workspace keyed by the task slug. for those without worktree, use the launcher's workspace." Worktree stages: one hidden workspace per task, keyed by its slug and reused across that task's stages and retries (path still the repo root); stages without a worktree: the dispatching first officer's own workspace (PASEO_WORKSPACE_ID).

1. 2026-12-04, ideation, revise (CL, direct chat). Direction: each dispatched worker gets its own Paseo workspace, hidden (background), whose path is the repository root rather than the task worktree, at least when the worker is sandboxed; the agent is a background agent by default; the assignment names the worktree. First-officer findings carried with it: cut the prototype procedure and its 165-line live test to a few binding lines plus the ensign bullet; drop the three-condition Safehouse rule, which this direction replaces; the spike's environment findings came from a Safehouse plugin older than 0.5.0 — on 0.5.2 a Paseo agent has PASEO_AGENT_ID, PASEO_WORKSPACE_ID and PASEO_AGENT_CWD and can run the paseo CLI, so re-check and use PASEO_WORKSPACE_ID; reconciliation matches workers by spacedock.worker/epoch labels, not cwd.

## Stage Report: ideation

- DONE: A spike showing what `paseo inspect "$PASEO_AGENT_ID"` (or the MCP equivalent) returns for the caller's own workspace, from inside a Paseo agent, so rule 1 rests on an observed field.
  Exercised Paseo 0.19.1 under `/private/tmp/spike-paseo-worker-workspace-placement` (2 workspaces, 2 `spacedock.spike=ws-placement` agents, all archived and removed): `paseo inspect` omits `workspaceId`; `paseo ls --all --global --json` and MCP `get_agent_status` return `workspaceId`; `paseo workspace ls` omits `--background` workspaces; `paseo workspace archive` is idempotent with `removedDirectory: false`; `paseo-access=workspace` exits 126 (`Operation not permitted`) with `PASEO_AGENT_ID` unset.
- DONE: Before/after wording for paseo-fo-dispatch.md Pre-Spawn step 2, Verb 1 and the cascade-archive guard, worded around "the dispatching first officer" with no role names, plus the prototype grant procedure and who grants it.
  Recorded exact before/after wording in `## Proposed approach` §4–§6 for `paseo-fo-dispatch.md` (Pre-Spawn steps 2/3/5 including the self-retiring Safehouse interim rule, Verb 1 Mode A/B + teardown, Verb 5 cascade-archive guard, `## Ideation Prototype Grant and Teardown` with FO grant authority and direct `git worktree`, Roster Reconciliation, Runtime implementation), `paseo-ensign-runtime.md`, and ASD-STE100 `docs/runtime-live-ci.md`.
- DONE: A test plan for AC-1 to AC-3 naming the proof owner (extend TestLivePaseoDispatchSmoke or justify another), each with its falsifying edit and cost, and a net LOC estimate.
  Recorded `## Expected surface and tolerance` (+291 net LOC, +341/-50 across 5 files; tolerance +200 to +380, 4–6 files), entity-level `## Acceptance criteria`, and `## Test plan` extending `TestLivePaseoDispatchSmoke` for AC-1/AC-2 and justifying `TestLivePaseoIdeationPrototypeSmoke` for AC-3 with concrete falsifying edits and cost estimates.

### Summary

Spiked Paseo 0.19.1 workspace/agent CLI and MCP responses, uncovering two load-bearing facts that reshaped the design: `paseo inspect` omits `workspaceId` (so Rule 1 reads `workspaceId` from `paseo ls --all --global --json` or MCP `get_agent_status` and verifies `.Cwd` via `paseo inspect`), and plain `paseo workspace ls` omits `--background` workspaces (so Mode B find-or-create and teardown must pass `--background`). Authored exact before/after wording for `paseo-fo-dispatch.md`, `paseo-ensign-runtime.md`, and `docs/runtime-live-ci.md` (including a condition-gated, self-retiring Safehouse interim rule for split-root worktree stages and direct `git worktree` FO-granted ideation prototypes), plus the live test plan and net LOC surface estimate.

## Stage Report: ideation (cycle 2)

- DONE: A placement rule matching the captain's direction (own hidden workspace per worker at the repository root, background agent by default, worktree named in the assignment), with the unsandboxed case decided and justified, and before/after wording for paseo-fo-dispatch.md Pre-Spawn, Verb 1, Verb 2, Verb 5 and Roster Reconciliation.
  Revised the task body in place with one uniform rule (dedicated `--background` repo-root workspace per worker for both sandboxed and unsandboxed providers, justified by native Codex sandboxes and transparent Safehouse 0.5.2 plugin wrapping), dropped the three-condition Safehouse rule, stated the Paseo 0.19.1 CLI `--background` gap vs MCP `create_agent`, and wrote exact before/after wording for Pre-Spawn, Verb 1, Verb 2, Verb 5, Roster Reconciliation, Recovery Matrix, Runtime implementation, `paseo-ensign-runtime.md`, and `docs/runtime-live-ci.md`.
- DONE: A spike on Safehouse 0.5.2: environment variables of a fresh agent, a background workspace created at the repo root twice (duplicates allowed?), and a background agent in it, all labelled spacedock.spike=ws-placement-c2 and archived after.
  Verified on Paseo 0.19.1 + Safehouse 0.5.2 (this wrapped agent `2b697815` in `wks_4b9624ba7ceac57d` plus spike workspaces `wks_e8e999481aedc38d`/`wks_189420d40154612a` and `safehouse-codex/gpt-6-luna` agents `97f7ae34`/`675f06b2`, all archived afterwards with zero active leftovers): fresh agents have `PASEO_AGENT_ID`, `PASEO_WORKSPACE_ID`, `PASEO_AGENT_CWD`, `PASEO_HOME` and run `paseo` CLI; duplicate `--background` workspaces at `$repo_root` succeed with distinct IDs; `paseo run` inherits `agent.background` from caller (not `--workspace`) and lacks `--background`, though `--background` workspaces still hide agents from plain `paseo ls`.
- DONE: ACs and a test plan rewritten for the new rule, with the prototype part reduced, and a net LOC estimate.
  Rewrote `## Acceptance criteria` (AC-1, AC-2, AC-3) and `## Test plan` extending only existing `TestLivePaseoDispatchSmoke` and `TestLivePaseoAdoptionSmoke` (cut the 165-line prototype test and reduced prototype handling to 4 binding lines + 1 ensign bullet), bringing the estimate down from +291 to +62 net LOC (+129/-67 across 5 existing files, tolerance +20 to +110).

### Summary

Rewrote the ideation spec in place around the captain's direction: every dispatched worker gets its own dedicated hidden (`--background`) Paseo workspace at canonical `$repo_root` and runs as a background agent by default, with the assignment naming any worktree, reconciliation matching strictly by `spacedock.worker` / `spacedock.epoch` labels, and Verb 5 archiving both agent and workspace while guarding `$PASEO_WORKSPACE_ID`. Live spiking on Safehouse 0.5.2 + Paseo 0.19.1 confirmed `PASEO_WORKSPACE_ID` and `paseo` CLI availability inside fresh agents, proved duplicate `--background` repo-root workspaces are allowed and idempotently archivable (`removedDirectory: false`), and surfaced the CLI `paseo run` `--background` gap relative to MCP `create_agent`. Cutting the standalone prototype section and 165-line prototype test reduced the expected surface to +62 net LOC across 5 existing files.

## Stage Report: ideation (cycle 3)

- DONE: The placement rule as the captain stated it (no-worktree stage in the dispatching first officer's workspace; worktree stage in one hidden workspace per task keyed by its slug, reused across stages and archived with the worktree), with the key's storage and matching spiked on Paseo 0.19.1.
  Revised the task body in place with zero remnants of the dropped per-worker-workspace design: non-worktree stages run in `$PASEO_WORKSPACE_ID` (observed live on this background worker `bc189d8d` in FO workspace `wks_3f61beef88e7fdad`); worktree stages and granted ideation prototypes reuse one hidden `--background` `$repo_root` workspace keyed by exact title `spacedock:{slug}` (spiked on Paseo 0.19.1 with CLI `wks_2d28f2ff014b0b3a`, MCP `wks_fcf808eb53b7ed94`, duplicate `wks_4db09383062c2195`, and `safehouse-codex/gpt-6-luna` agent `829cc931` under `spacedock.spike=ws-placement-c3`, all archived cleanly afterwards), proving CLI `workspace create` has no `--label`/`--metadata`, CLI `workspace ls --background --json` exposes `name` (`--title` / MCP `title`) only, Paseo preserves explicit titles across worker spawns and keeps workspaces active after `paseo archive`, and duplicate avoidance requires always querying with `--background` before creating plus deterministic pick and sweep-all on worktree removal.
- DONE: Before/after wording for paseo-fo-dispatch.md updated to that rule, and the ACs and test plan rewritten, with a net LOC estimate.
  Updated before/after wording for `skills/first-officer/references/paseo-fo-dispatch.md` (Workspace location, Pre-Spawn, Verb 1, Verb 2, Verb 5a/5b split + updated cascade-archive guard, Roster Reconciliation, Runtime implementation), kept the compact `skills/ensign/references/paseo-ensign-runtime.md` prototype bullet, updated the ASD-STE100 `docs/runtime-live-ci.md` diff, rewrote AC-1..AC-3 and `## Test plan` so `TestLivePaseoDispatchSmoke` verifies both no-worktree placement in `$PASEO_WORKSPACE_ID` and cross-stage reuse (`implementation` → `validation`) + worktree-removal archival of `spacedock:paseo-smoke`, and updated `## Expected surface and tolerance` to +95 net LOC (+170/-75 across 5 existing files, tolerance +50 to +145).

### Summary

Revised the ideation spec in place for the captain's cycle-2 ruling: non-worktree stages run in the dispatching first officer's workspace (`$PASEO_WORKSPACE_ID`), while worktree stages and granted ideation prototypes share one hidden (`--background`) repository-root workspace per task keyed by title `spacedock:{slug}`, archived only when the task worktree is removed. Spiking Paseo 0.19.1 CLI and MCP workspace APIs confirmed title (`name` in `workspace ls --background --json`, `title` in MCP `list_workspaces`) is the only cross-surface key, verified title stability and workspace persistence across worker archival, proved Paseo does not deduplicate `(cwd, title)`, and archived all `spacedock.spike=ws-placement-c3` test resources cleanly. Rewrote the `paseo-fo-dispatch.md` before/after wording, `docs/runtime-live-ci.md` diff, AC-1..AC-3, test plan, and expected surface (+95 net LOC across 5 files).
