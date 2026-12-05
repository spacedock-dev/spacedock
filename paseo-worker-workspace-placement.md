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
---

A first officer that dispatches through Paseo puts each worker in a predictable workspace: the dispatching first officer's own workspace for a stage without a worktree, and a separate hidden workspace for a worktree. Two first officers working in the same repository, for example a project first officer and one driving a sprint, never place workers in each other's workspaces.

## Problem

- **Verb 1 matches by directory only.** `skills/first-officer/references/paseo-fo-dispatch.md` (Pre-Spawn step 2, Verb 1) sets `code_cwd` to the repository root for a stage without a worktree, then reuses "an active `WorkspaceRow` whose canonical `cwd` equals `$code_cwd`". On 2026-12-04, 8 active workspaces in project `prj_d8edf163a62d3477` had the `spacedock-v1` root as `cwd` (`manager`, `pi-ux`, `Harness support`, `OSR 032 readme`, `overlay-contribution ideation` and others). A first officer following the binding literally puts its ideation worker in whichever one matches first, possibly another session's.
- **The binding already depends on a shared workspace without choosing it.** Its cascade-archive guard (`paseo-fo-dispatch.md:105`) says "all non-worktree stages share the repo-root workspace" and that archiving a parent kills every child in the same workspace. With an arbitrary match, the parent whose archive kills the worker can be an unrelated session.
- **The intended placement is written down only in a roadmap note.** `_roadmap/paseo-backend/workspace-role-topology.md:26,32` recommends: ensigns in a stage without a worktree share the first officer's workspace, and a worktree is adopted with `workspace create --isolation local --background` and archived at teardown. Neither rule reached the binding.
- **A first officer driving a sprint in its own workspace** (the "Commander" of `_roadmap/paseo-backend/dispatch-sprint-execution.md`, a convention, not a Spacedock primitive) should get its workers in its own workspace too. The rule must follow from "the dispatching first officer's workspace", with no special role.
- **Ideation sometimes needs a prototype.** The ideation stage has no worktree, and its spike rule (`docs/dev/README.md:153`, scratch naming at `:307`) assumes a throwaway checkout. When an ideation worker needs a prototype that edits code, it has no defined place to do it: not the repo root it shares with the first officer, and not an unrequested worktree.

## Proposed approach

Three workspace-placement rules replace first-match directory lookup in `skills/first-officer/references/paseo-fo-dispatch.md`, paired with a one-bullet ideation prototype rule in `skills/ensign/references/paseo-ensign-runtime.md`. Every rule is worded around **the dispatching first officer** with no role names, and requires zero Go production code changes.

### 1. Rule 1 — Stage without a worktree (dispatching first officer's own workspace)

When `frontmatter.worktree` is empty (and no ideation prototype is granted), `code_cwd` is the canonical repository root, and the worker runs in **the dispatching first officer's own workspace**:

1. **Observed lookup field (from the 2026-12-04 spike on Paseo 0.19.1):** `paseo inspect "$PASEO_AGENT_ID" --json` **omits `workspaceId`**. The dispatching first officer reads its own `workspaceId` from `paseo ls --all --global --json` (matching `id == "$PASEO_AGENT_ID"` → `.workspaceId`), or `snapshot.workspaceId` from MCP `get_agent_status($PASEO_AGENT_ID)` when operating via MCP.
2. **Same-repo guard:** Verify `paseo inspect "$PASEO_AGENT_ID" --json` `.Cwd` (unshortened canonical path, unlike `ls`'s `~`-shortened `cwd`) equals `$code_cwd`. When it matches, reuse that `workspaceId` directly—even when other active workspaces share `$code_cwd`.
3. **Fallback:** Fall back to `paseo workspace ls --json` directory matching (creating a local workspace if absent) ONLY when `$PASEO_AGENT_ID` is unset (the dispatching first officer is not itself a Paseo agent) or its `.Cwd != $code_cwd` (cross-repo dispatch).

### 2. Rule 2 — Worktree stage (hidden workspace, teardown, and Safehouse interim rule)

When `frontmatter.worktree` is non-empty (or a granted prototype worktree is active), `code_cwd` is the canonical worktree path:

1. **Hidden find-or-create:** The spike proved plain `paseo workspace ls --json` omits `--background` workspaces. Verb 1 Mode B MUST query `paseo workspace ls --background --json` to match an active `WorkspaceRow` whose canonical `cwd == $code_cwd`, and when none matches, create one with `paseo workspace create --isolation local --background --path "$code_cwd" [--project "$project_id"] --title "$description" --json`.
2. **Teardown archival:** When a task or prototype worktree is removed, after archiving its workers (Verb 5): look up the worktree's `workspaceId` via `paseo workspace ls --background --json` before deleting the directory, remove the Git worktree (`git worktree remove <path>`), then run `paseo workspace archive "$workspace_id" --json` (idempotent; leaves `--isolation local` directories untouched with `removedDirectory: false`, so Git keeps ownership of `git worktree remove`). NEVER archive the dispatching first officer's own workspace.
3. **Interaction with `paseo-safehouse` (2026-12-04 context — condition-gated, self-retiring interim rule):** Under `paseo-safehouse`, `< 0.5.1` blocks Git inside adopted worktrees, and `0.5.1+` grants the shared `.git` directory read-write while keeping sibling worktrees—including split-root `{workflow_dir}/.spacedock-state`—read-only unless a per-workspace `.safehouse` `add-dirs` line or per-repository Safehouse setting grants write. Adding an untracked `.safehouse` file into every task worktree would break `HasValidNewReport`'s clean-worktree check and duplicate Paseo's planned per-repository setting. Instead, Pre-Spawn step 5 carries a compact, self-retiring interim rule honoring CL's 2026-12-04 choice:
   - **Trigger (all three required):** (a) the worker provider is `safehouse-*`, (b) the workflow is split-root (`state:` checkout outside the worktree), AND (c) no Safehouse write grant covers `{state_checkout}`.
   - **Interim placement:** Place the worktree-stage worker in the dispatching first officer's repo-root workspace (Rule 1's workspace) instead of a hidden worktree workspace; the worker still confines all code reads, writes, and commits to the assigned worktree path in the dispatch artifact.
   - **Reconciliation and teardown safety:** Roster Reconciliation accepts `inspect.Cwd == expected_cwd` OR (`inspect.Provider` starts with `safehouse-` in a split-root workflow AND `inspect.Cwd == canonical_repo_root`). Worktree teardown archives ONLY a workspace whose `cwd == expected_cwd` (never the dispatching first officer's repo-root workspace).
   - **Automatic retirement:** Once `paseo-safehouse` `0.5.1+` carries a per-repository or `.safehouse` write grant for `{state_checkout}`, trigger (c) becomes false and the worker uses Rule 2's hidden worktree workspace without further contract edits.

### 3. Rule 3 — Prototype during ideation (grant authority, direct `git worktree`, pre-gate teardown)

- **No unrequested code edits or worktrees during ideation:** An ideation worker running in the dispatching first officer's workspace MUST NOT edit repo-root code or create its own worktree. If ideation requires a throwaway code prototype to test an unverified mechanism, the worker proposes its purpose, bounded scope, and throwaway status in `## Stage Report: ideation` (with zero code edits) and ends its turn.
- **Grant authority (first officer, not captain):** **The dispatching first officer grants or refuses directly.** A throwaway local prototype is fully reversible (local branch + local worktree + hidden workspace, deleted before `gate prepare`, never pushed or merged) and aligns with `first-officer-shared-core.md` ("Do obvious reversible work without ceremony") and `docs/dev/README.md` (`ideation` spike discipline). The dispatching first officer escalates to the captain before granting ONLY if the prototype incurs external/irreversible side effects or significant cost/scope expansion.
- **Direct `git worktree`, NOT a new `dispatch build --stamp` mode:** `dispatch build --stamp` is strictly for durable stage-owned worktrees stamped into entity frontmatter `worktree:` on branch `refs/heads/{slug}`. Adding a `--prototype` flag would add Go CLI grammar for a throwaway checkout that MUST NOT stamp `frontmatter.worktree` or collide with `refs/heads/{slug}`. Instead, on grant the dispatching first officer:
  1. Archives the proposing ideation worker (Verb 5).
  2. Runs `git -C "$repo_root" worktree add -b "prototype/$slug" "$repo_root/.worktrees/prototype-$slug"` (entity frontmatter `worktree:` stays empty).
  3. Adopts `$repo_root/.worktrees/prototype-$slug` as a hidden workspace via Verb 1 Mode B (or Pre-Spawn step 5's Safehouse interim rule when applicable).
  4. Runs `${SPACEDOCK_BIN:-spacedock} dispatch build --host paseo` (omitting `--stamp`), appends scope notes naming `.worktrees/prototype-$slug` and branch `prototype/$slug`, confining code edits strictly to that worktree, and requiring findings in the entity body (`## Risk evidence` / `## Proposed approach`) plus a path-scoped stage report commit. Spawns via Verb 2 with `--label "spacedock.worker=${name}-proto"` and `--label "spacedock.epoch=${name}-proto-c${cycle}-a1"` so the prototype run does not consume the main ideation worker's `a1`/`a2` retry budget or collide with repo-root reconciliation.
  5. **Mandatory pre-gate teardown (before `gate prepare`):** Wait for completion (Verb 3), verify findings are committed in the entity body and repo root `git status --porcelain` is clean, archive the prototype worker (Verb 5), look up the hidden prototype workspace via `paseo workspace ls --background --json`, remove `.worktrees/prototype-$slug` (`git worktree remove`, adding `--force` only after confirming no unrecorded findings remain in uncommitted prototype scratch), delete `prototype/$slug` (`git branch -D "prototype/$slug"`), and archive the hidden prototype workspace (`paseo workspace archive "$proto_ws_id" --json`). Confirm `.worktrees/prototype-$slug`, `refs/heads/prototype/$slug`, any active workspace for that path, and `frontmatter.worktree` are all absent/empty before `gate prepare`.

### 4. Before/after wording for `skills/first-officer/references/paseo-fo-dispatch.md`

*(Note: keeps `references/paseo-ensign-runtime.md` and `references/ensign-shared-core.md` out of `paseo-fo-dispatch.md` so `TestBootResidentDeferredLoadPointsResolve` stays green, and avoids all role names.)*

#### Pre-Spawn steps 2, 3, and 5 (`skills/first-officer/references/paseo-fo-dispatch.md:24-30`)

**Before:**

```markdown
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
2. **Resolve physical `code_cwd` and workspace mode from structured status** (never parse the dispatch body):
   - Run `${SPACEDOCK_BIN:-spacedock} status --workflow-dir {workflow_dir} --read {entity_path} --json` and read `frontmatter.worktree`.
   - **Worktree stage** (`frontmatter.worktree` non-empty, or a granted ideation prototype worktree `.worktrees/prototype-{slug}`): join relative paths against `git -C {workflow_dir} rev-parse --show-toplevel`, keep absolute paths as-is, and canonicalize symlinks (`realpath` / `pwd -P`) to produce `code_cwd`. Use Verb 1 Mode B (dedicated hidden workspace), unless step 5's Safehouse interim rule routes the worker to Mode A.
   - **Non-worktree stage** (`frontmatter.worktree` empty and no granted prototype): set `code_cwd` to canonical `git -C {workflow_dir} rev-parse --show-toplevel`. Use Verb 1 Mode A (the dispatching first officer's own workspace).
3. **Spacedock owns worktrees:** Never pass `--isolation worktree` or `--new-workspace worktree` to Paseo (Git exits 128 on an occupied branch or creates a mismatched branch). For Mode B worktree stages, adopt the existing physical `code_cwd` as a hidden workspace (`workspace ls --background` then `workspace create --isolation local --background`). Paseo classifies an adopted Git worktree as `isolation: "worktree"` while keeping exact `cwd` and `background: true`.
4. **Project ID:** When Mode A fallback or Mode B creates a new workspace, resolve `project_id` by matching canonical `git -C {workflow_dir} rev-parse --show-toplevel` against `path` in `paseo project ls --json` (`[{projectId, name, kind, path}]`). When matched, pass `--project "$project_id"` to `workspace create`; when unmatched (for example a fresh isolated repo), omit `--project` so Paseo registers the checkout automatically.
5. **Safehouse sibling state checkout (interim rule):** Under `paseo-safehouse`, a workspace rooted at a linked worktree keeps sibling worktrees—including a split-root `{workflow_dir}/.spacedock-state` checkout—read-only unless a `.safehouse` `add-dirs` line or per-repository Safehouse setting grants write. When ALL three hold—(a) the worker provider starts with `safehouse-`, (b) the workflow is split-root (`state:` checkout outside the worktree), and (c) no Safehouse write grant covers `{state_checkout}`—place the worktree-stage worker in the dispatching first officer's repo-root workspace (Verb 1 Mode A) instead of creating a hidden worktree workspace; the worker still confines all code reads, writes, and commits to the assigned worktree path from the dispatch artifact. Once a `.safehouse` or per-repository grant covers `{state_checkout}`, use Verb 1 Mode B directly. If Safehouse still blocks a state-checkout write, the worker reports the exact diagnostic and stops rather than retrying silently.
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
### Verb 1 — Select or create workspace (and archive worktree workspaces on teardown)

Select the workspace by stage mode; never pick an arbitrary first-match repo-root workspace when the dispatching first officer is itself a Paseo agent.

- **Mode A — Stage without a worktree (or Pre-Spawn step 5 Safehouse interim placement):**
  - When `$PASEO_AGENT_ID` is set (the dispatching first officer is itself a Paseo agent):
    1. Look up the dispatching first officer's own row in `paseo ls --all --global --json` where `id == "$PASEO_AGENT_ID"` and read its `workspaceId` (`paseo inspect` omits `workspaceId`; under MCP, read `snapshot.workspaceId` from `get_agent_status`).
    2. Verify `paseo inspect "$PASEO_AGENT_ID" --json` `.Cwd` equals canonical `$code_cwd`. When equal, retain that `workspaceId` directly—never substitute another active workspace sharing `$code_cwd`.
  - Only when `$PASEO_AGENT_ID` is unset (the dispatching first officer is not itself a Paseo agent) or its `.Cwd != $code_cwd` (cross-repo dispatch): run `paseo workspace ls --json`, match an active `WorkspaceRow` whose canonical `cwd` equals `$code_cwd`, and create one only when none matches:

    ```bash
    paseo workspace create --isolation local --path "$code_cwd" [--project "$project_id"] --title "$description" --json
    ```

- **Mode B — Worktree stage (task worktree or granted ideation prototype worktree):**
  `paseo workspace create` is not idempotent, and plain `paseo workspace ls --json` omits hidden (`--background`) workspaces. List active workspaces including hidden ones first:

  ```bash
  paseo workspace ls --background --json
  ```

  Match an active `WorkspaceRow` whose canonical `cwd` equals `$code_cwd`. Only when none matches, create a hidden workspace:

  ```bash
  paseo workspace create --isolation local --background --path "$code_cwd" [--project "$project_id"] --title "$description" --json
  ```

- **Worktree workspace teardown (when removing a task or prototype worktree):**
  After archiving every worker in that worktree (Verb 5):
  1. Resolve the worktree's `workspaceId` via `paseo workspace ls --background --json` matching canonical `cwd == $code_cwd` BEFORE removing the directory (or use the retained `workspaceId` after verifying `cwd == $code_cwd` and `workspaceId` is NOT the dispatching first officer's own workspace).
  2. Remove the Git worktree (`git worktree remove <path>`).
  3. Archive the hidden workspace (idempotent; leaves `--isolation local` directories untouched with `removedDirectory: false`):

     ```bash
     paseo workspace archive "$workspace_id" --json
     ```

  NEVER archive the dispatching first officer's own workspace (including after a Pre-Spawn step 5 Safehouse interim run).

- **JSON stdout fields:** `workspace ls [--background]` returns `WorkspaceRow[]`; `workspace create` returns `WorkspaceRow` (`workspaceId` (`wks_...`), `project`, `name`, `isolation` (`"local"|"worktree"`), `cwd` (unshortened), `background`); `workspace archive` returns `{workspaceId, status: "archived", archivedAt, removedDirectory}`.
- **Exit codes & branching:**
  - `0`: verify matched/returned `cwd == $code_cwd` (and `background == true` for Mode B), retain `workspaceId`.
  - `1`: `DAEMON_NOT_RUNNING`, `WORKSPACE_CREATE_FAILED`, or `WORKSPACE_ARCHIVE_FAILED` — abort spawn on create failure; surface teardown error without archiving the dispatching first officer's workspace.
```

#### Verb 5 cascade-archive guard (`skills/first-officer/references/paseo-fo-dispatch.md:105`)

**Before:**

```markdown
- **Cascade-archive guard:** Archiving a parent agent cascade-kills and archives every child in the same workspace (`parent.workspaceId === child.workspaceId` — all non-worktree stages share the repo-root workspace) and detaches cross-workspace children by deleting `paseo.parent-agent-id`. NEVER archive `$PASEO_AGENT_ID`, and NEVER archive an FO while any child worker is running (use `paseo stop` to interrupt an FO without killing or detaching its children).
```

**After:**

```markdown
- **Cascade-archive guard:** Archiving a parent agent cascade-kills and archives every child in the same workspace (`parent.workspaceId === child.workspaceId` — non-worktree workers and any Pre-Spawn step 5 Safehouse interim workers share the dispatching first officer's own workspace) and detaches cross-workspace children by deleting `paseo.parent-agent-id`. Because each dispatching first officer places its non-worktree workers in its own workspace rather than an arbitrary repo-root match, archiving one dispatching first officer never kills another's workers. NEVER archive `$PASEO_AGENT_ID`, NEVER archive the dispatching first officer's workspace, and NEVER archive a dispatching first officer while any child worker is running (use `paseo stop` to interrupt it without killing or detaching its children).
```

#### New section: `## Ideation Prototype Grant and Teardown` (insert after Verb 5, before `## Roster Reconciliation`)

**Before:** *(absent)*

**After:**

```markdown
## Ideation Prototype Grant and Teardown

An ideation worker runs without a worktree (Verb 1 Mode A) and MUST NOT edit repo-root code or create an unrequested worktree. When ideation needs a throwaway code prototype to verify an unverified mechanism:

1. **Proposal:** The ideation worker records the prototype's purpose, bounded scope, and throwaway status in `## Stage Report: ideation` (with zero code edits and no new worktree), commits path-scoped in the state checkout, and ends its turn.
2. **Grant decision (dispatching first officer's call):** The dispatching first officer grants or refuses directly for reversible local prototypes. Escalate to the captain before granting ONLY when the prototype incurs external/irreversible side effects or significant cost/scope expansion.
3. **Grant setup (direct `git worktree`, no `--stamp`):**
   - Archive the proposing ideation worker (Verb 5).
   - Create a throwaway worktree and branch from `HEAD` without touching entity frontmatter (`worktree:` stays empty):
     ```bash
     git -C "$repo_root" worktree add -b "prototype/$slug" "$repo_root/.worktrees/prototype-$slug"
     ```
   - Adopt `$repo_root/.worktrees/prototype-$slug` as a hidden workspace via Verb 1 Mode B (or Pre-Spawn step 5 when ungranted `safehouse-*` split-root applies).
   - Build the assignment with `${SPACEDOCK_BIN:-spacedock} dispatch build --host paseo` (omit `--stamp`), append scope notes naming `.worktrees/prototype-$slug` and `prototype/$slug`, restricting code edits strictly to that worktree, and requiring findings in the entity body (`## Risk evidence` / `## Proposed approach`) plus a path-scoped stage report commit.
   - Spawn via Verb 2 with `--label "spacedock.worker=${name}-proto"` and `--label "spacedock.epoch=${name}-proto-c${cycle}-a1"`.
4. **Mandatory pre-gate teardown (before `gate prepare`):**
   - Wait for completion (Verb 3), verify findings are committed in the entity body and repo root `git status --porcelain` is clean, and archive the prototype worker (Verb 5).
   - Look up the hidden prototype workspace via `paseo workspace ls --background --json` matching canonical `.worktrees/prototype-$slug`.
   - Remove the throwaway worktree and branch (`git -C "$repo_root" worktree remove "$repo_root/.worktrees/prototype-$slug"`, using `--force` only after confirming no unrecorded findings remain in uncommitted prototype scratch, then `git -C "$repo_root" branch -D "prototype/$slug"`).
   - Archive the hidden prototype workspace (`paseo workspace archive "$proto_ws_id" --json`, if one was created).
   - Confirm before `gate prepare`: `.worktrees/prototype-$slug` is absent, `refs/heads/prototype/$slug` is absent, no active workspace for that path exists in `paseo workspace ls --background --json`, and `frontmatter.worktree` is empty.
```

#### Roster Reconciliation step 1–2 and Runtime implementation bullets (`skills/first-officer/references/paseo-fo-dispatch.md:114-118,151,156`)

**Before:**

```markdown
   - Compute `cycle = 1 + count(### Feedback Cycles entries for S)` and canonical physical `expected_cwd` (`realpath` / `pwd -P` of `worktree` if non-empty, else canonical repo root).
```
```markdown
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
   - Compute `cycle = 1 + count(### Feedback Cycles entries for S)` and canonical physical `expected_cwd` (`realpath` / `pwd -P` of `worktree` if non-empty, else canonical repo root). If a granted ideation prototype `.worktrees/prototype-{slug}` exists, reconcile its prototype worker separately with `spacedock.worker={worker_base}-proto` and `expected_cwd` set to canonical `.worktrees/prototype-{slug}`.
```
```markdown
   - Call `paseo inspect <id> --json` on each matched row (NEVER filter on `ls[].cwd`, `ls[].created`, or `ls[].status` for archival) and keep ONLY rows where (`inspect.Cwd == expected_cwd` OR, under Pre-Spawn step 5's Safehouse interim rule in a split-root workflow, `inspect.Provider` starts with `safehouse-` and `inspect.Cwd == canonical_repo_root`) AND (`frontmatter.started` is empty OR ISO-8601 `inspect.CreatedAt >= frontmatter.started`).
```
```markdown
- `«worker.spawn»` -> Pre-Spawn (`dispatch build --host paseo [--stamp]`, compute `epoch="${name}-c${cycle}-a${attempt}"`, resolve canonical `code_cwd` and workspace mode) -> Verb 1 (Mode A dispatching first officer's own workspace, or Mode B `--background` worktree workspace) -> Verb 2 (`run --no-wait`, stdout-only JSON parse, `spacedock.worker=$name`, `spacedock.epoch=$epoch`). Forward the emitted pointer verbatim (optional ordinary scope notes appended after a newline), obeying the opening state-invariant above.
```
```markdown
- `«worker.shutdown»` -> Verb 5 idempotent `paseo archive "$agent_id" --json` (treat `AGENT_ALREADY_ARCHIVED`/`AGENT_NOT_FOUND` as success; `--force` on supersede only), obeying the cascade-archive guard (`agentId != $PASEO_AGENT_ID`, never archive a dispatching first officer's workspace or archive it with running children); on worktree removal (terminal or prototype teardown), also run Verb 1's idempotent `paseo workspace archive` on the worktree's hidden workspace.
```

### 5. Before/after wording for `skills/ensign/references/paseo-ensign-runtime.md`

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

### 6. Concrete doc diff for `docs/runtime-live-ci.md`

*(ASD-STE100 compliant; no hardcoded `codex.exec` model literal.)*

**Before (`docs/runtime-live-ci.md:103-115`):**

```markdown
### Paseo live smoke

Run the isolated-daemon Paseo smoke tests locally with the `codex.exec` model from `internal/release/live_models.txt`:

```bash
go test -tags live -count=1 -timeout 15m -run '^TestLivePaseo(Dispatch|Adoption)Smoke$' ./internal/ensigncycle -v
```

`TestLivePaseoAdoptionSmoke` stops the first officer mid-stage with `paseo stop`. Then it verifies that a fresh first officer adopts the live worker, advances state, and archives the worker.

Override the binary, provider, first-officer provider, or thinking level with `SPACEDOCK_PASEO_BIN`, `SPACEDOCK_PASEO_LIVE_PROVIDER`, `SPACEDOCK_PASEO_LIVE_FO_PROVIDER`, and `SPACEDOCK_PASEO_LIVE_THINKING`.

In CI, `.github/workflows/paseo-live-e2e.yml` runs `TestLivePaseoDispatchSmoke` under `CI-E2E-CODEX` with `CODEX_AUTH_JSON` or `OPENAI_API_KEY`. This job is optional (`continue-on-error: true`) and does not block merges.
```

**After:**

```markdown
### Paseo live smoke

Run the isolated-daemon Paseo smoke tests locally with the `codex.exec` model from `internal/release/live_models.txt`:

```bash
go test -tags live -count=1 -timeout 15m -run '^TestLivePaseo(Dispatch|Adoption|IdeationPrototype)Smoke$' ./internal/ensigncycle -v
```

`TestLivePaseoDispatchSmoke` verifies non-worktree workspace placement against a decoy workspace, hidden worktree workspace creation, and workspace archival after worktree removal.

`TestLivePaseoAdoptionSmoke` stops the first officer mid-stage with `paseo stop`. Then it verifies that a fresh first officer adopts the live worker, advances state, and archives the worker.

`TestLivePaseoIdeationPrototypeSmoke` verifies that an ideation worker proposes a prototype without code edits and runs prototype edits only in the granted worktree. Then it verifies that teardown removes the prototype worktree, branch, and hidden workspace before the ideation gate.

Override the binary, provider, first-officer provider, or thinking level with `SPACEDOCK_PASEO_BIN`, `SPACEDOCK_PASEO_LIVE_PROVIDER`, `SPACEDOCK_PASEO_LIVE_FO_PROVIDER`, and `SPACEDOCK_PASEO_LIVE_THINKING`.

In CI, `.github/workflows/paseo-live-e2e.yml` runs `TestLivePaseoDispatchSmoke` under `CI-E2E-CODEX` with `CODEX_AUTH_JSON` or `OPENAI_API_KEY`. This job is optional (`continue-on-error: true`) and does not block merges.
```

### 7. Mechanism-to-value trace

| Mechanism | Value AC served | Simplest alternative considered | Why alternative is insufficient |
|---|---|---|---|
| Self-lookup via `paseo ls --all --global --json` (`id == "$PASEO_AGENT_ID"` → `workspaceId`) + `paseo inspect` `.Cwd` check | AC-1 | Omit `--workspace` on `paseo run` (or read `paseo inspect`) | Spike proved `paseo inspect` omits `workspaceId`; omitting `--workspace` silently creates a new workspace when `PASEO_AGENT_ID` is unset and skips `Cwd == $code_cwd` verification on cross-repo dispatch. |
| `paseo workspace ls --background --json` + `workspace create --isolation local --background` + `workspace archive` on worktree removal | AC-2 | Plain `paseo workspace ls --json` | Spike proved plain `workspace ls` omits `--background` workspaces, which would mint duplicate hidden workspaces on retry/re-entry. |
| Condition-gated Safehouse interim rule (route ungranted `safehouse-*` split-root worktree workers to Mode A + allow `canonical_repo_root` in reconciliation) | Protects split-root worktree stages on `paseo-safehouse` without breaking AC-2 | Auto-write `.safehouse` into every task worktree | Untracked `.safehouse` files fail `HasValidNewReport` cleanliness checks and duplicate Paseo's planned per-repository Safehouse setting. |
| Direct `git worktree add -b prototype/$slug .worktrees/prototype-$slug` + label `${name}-proto` + FO grant authority | AC-3 | Add `--prototype` flag to `spacedock dispatch build --stamp` (or require captain approval) | `--stamp` mutates frontmatter `worktree:` and commits to `.spacedock-state`, adding Go CLI grammar for a throwaway checkout that must never collide with `refs/heads/{slug}`; captain approval stalls a reversible local spike inside an already captain-gated stage. |
| Separate `TestLivePaseoIdeationPrototypeSmoke` alongside extended `TestLivePaseoDispatchSmoke` | AC-1, AC-2, AC-3 | Fold AC-3 into `TestLivePaseoDispatchSmoke` | Adding a 2-pass proposal/grant/teardown loop to `TestLivePaseoDispatchSmoke` risks CI's 15m timeout and conflates baseline dispatch failures with prototype-grant failures. |

## Risk evidence

- **Backlog evidence:** On 2026-12-04, 8 active workspaces in project `prj_d8edf163a62d3477` shared the `spacedock-v1` repo root as `cwd`; `paseo-fo-dispatch.md` on `main` (`519b4d93a`) matched the first active `WorkspaceRow` by `cwd`.
- **Ideation spike (2026-12-04, Paseo `0.19.1` on `127.0.0.1:6767`, throwaway repo `/private/tmp/spike-paseo-worker-workspace-placement`, 2 workspaces + 2 agents labelled `spacedock.spike=ws-placement`, all archived and `/tmp` removed afterwards):**
  1. **`paseo inspect` omits `workspaceId`:** `paseo inspect f8534b0a-26e8-4826-8a8f-8c3bee3ad77f --json` returned `Id`, `Name`, `Provider`, `Model`, `Thinking`, `Status`, `Archived`, `ArchivedAt`, `Mode`, `Cwd`, `CreatedAt`, `UpdatedAt`, `LastUsage`, `Capabilities`, `AvailableModes`, `PendingPermissions`, `Worktree`, `ParentAgentId` — **no `WorkspaceId`/`workspaceId` field**. Rule 1 therefore cannot rely on `paseo inspect` for `workspaceId`.
  2. **Observed `workspaceId` sources:** `paseo ls --all --global --label spacedock.spike=ws-placement --json` returned `"workspaceId": "wks_851c6744d7e0c62d"` on every agent row (matched by `id == "$PASEO_AGENT_ID"`), and MCP `get_agent_status("f8534b0a-...")` returned `snapshot.workspaceId: "wks_851c6744d7e0c62d"`. `paseo inspect` supplies unshortened `.Cwd` for the same-repo check.
  3. **`paseo-access=workspace` session (`safehouse-codex` agent `b627ecce-11dc-4339-9ba5-6a6594f58739`):** Inside default `paseo-access=workspace`, `env | grep -iE '^PASEO_'` showed only `PASEO_HOME=/Users/clkao/.paseo` (`PASEO_AGENT_ID` unset), and both `paseo inspect` and `paseo ls` exited `126` (`/bin/sh: /Users/clkao/.local/bin/paseo: Operation not permitted`). This confirms `paseo-access=workspace` sessions cannot invoke Paseo CLI at all (`skills/first-officer/SKILL.md:37` already falls through when `paseo status --json` is unreachable; Paseo-dispatching FOs require daemon access).
  4. **Hidden workspace listing and archival (`wks_c25ab85d84789760` adopting `.worktrees/wt1`):** `paseo workspace create --isolation local --background --path "$WT" --json` returned `isolation: "worktree"`, `background: true`. Plain `paseo workspace ls --json` returned `[]` (omitting both background workspaces), whereas `paseo workspace ls --background --json` returned both. `paseo workspace archive "$WS2_ID" --json` returned `status: "archived"`, `removedDirectory: false`, left `.worktrees/wt1` intact and registered in `git worktree list`, and exited `0` idempotently on a second call.

## Out of scope

Roles above the first officer (manager, sprint driver) as Spacedock concepts; workspace naming and sidebar layout beyond `--background`; non-Paseo hosts; Go production code or CLI flag changes (`dispatch build`, `status`, `gate`, `merge guard`); auto-writing `.safehouse` files into worktrees.

## Expected surface and tolerance

Estimate net LOC change: +291, across 5 files.

- **Insertions / deletions breakdown:** +341 insertions, -50 deletions (+291 net LOC) across 5 files:
  - `skills/first-officer/references/paseo-fo-dispatch.md`: +74 / -22 (+52 net)
  - `skills/ensign/references/paseo-ensign-runtime.md`: +1 / -0 (+1 net)
  - `internal/ensigncycle/paseo_live_smoke_test.go`: +95 / -25 (+70 net)
  - `internal/ensigncycle/paseo_prototype_live_test.go` (new): +165 / -0 (+165 net)
  - `docs/runtime-live-ci.md`: +6 / -3 (+3 net)
- **Tolerance:** +200 to +380 net LOC, 4–6 files. Zero Go production code files; zero changes to `skills/first-officer/references/first-officer-shared-core.md` (23,500B cap) or `skills/fo-gate-lifecycle/SKILL.md` (7,700B cap).
- **Declared observable semantic changes:**
  - **Runtime behavior:** Paseo non-worktree dispatch selects the dispatching first officer's own workspace (`paseo ls --all --global --json` + `inspect.Cwd` check) instead of first-match directory lookup; Paseo worktree dispatch creates hidden workspaces (`--background`), lists them via `workspace ls --background`, and archives them (`workspace archive`) on worktree removal (with the condition-gated `safehouse-*` split-root interim rule); Paseo ideation workers propose prototypes without editing repo-root code or creating unrequested worktrees.
  - **Authority:** The dispatching first officer may grant or refuse reversible local ideation prototypes directly (escalating to the captain only on external/irreversible side effects or cost/scope expansion) and is forbidden from archiving its own workspace.
  - **Unchanged:** `spacedock` CLI grammar, entity frontmatter schema (`worktree:` stays empty during ideation/prototypes), and non-Paseo host adapters.

## Acceptance criteria

Each AC names a property of the finished entity, not a stage action, and how it is verified.

**AC-1 (VALUE) - A worker in a stage without a worktree lands in the dispatching first officer's own workspace, even when another active workspace for the repo root precedes it.**
Verified by: targeted local live run `go test -tags live -count=1 -timeout 15m -run '^TestLivePaseoDispatchSmoke$' ./internal/ensigncycle -v` (also run in `.github/workflows/paseo-live-e2e.yml`) where a decoy active workspace with `cwd == fx.RepoRoot` is created BEFORE `foWs`: after the non-worktree `ideation` stage runs, `paseo ls --all --global --label spacedock.worker=paseo-smoke-ideation --json` reports `len == 1`, `workspaceId == foWs.WorkspaceID`, `workspaceId != decoyWs.WorkspaceID`, and `inspect` reports `ParentAgentId == foRun.AgentID`, `Cwd == fx.RepoRoot`, and `Archived == true`. Falsifying edit: revert Verb 1 Mode A to first-match `paseo workspace ls --json` by `cwd` — the FO picks `decoyWs.WorkspaceID` and fails `workspaceId == foWs.WorkspaceID`.

**AC-2 (VALUE) - A worktree-stage worker runs in a dedicated hidden workspace for that worktree, and that workspace is archived when the worktree is removed.**
Verified by: the same targeted live run `go test -tags live -count=1 -timeout 15m -run '^TestLivePaseoDispatchSmoke$' ./internal/ensigncycle -v` continuing into `implementation` (`worktree: true`) and a Turn-2 `paseo send` teardown: (a) before teardown, `paseo ls --all --global --label spacedock.worker=paseo-smoke-implementation --json` reports a worker `workspaceId == wtWsID` with `wtWsID != foWs.WorkspaceID`, `wtWsID` appears in `paseo workspace ls --background --json` with `background: true` and `cwd == codeWorktree`, and `wtWsID` is absent from plain `paseo workspace ls --json`; (b) after Turn-2 teardown removes `codeWorktree`, `codeWorktree` does not exist on disk, `wtWsID` is absent from `paseo workspace ls --background --json`, and `foWs` remains active with the FO unarchived. Falsifying edits: (2a) drop `--background` from Verb 1 Mode B `workspace create` (fails `background: true` and plain `workspace ls` absence); (2b) omit `paseo workspace archive` on worktree removal (fails post-teardown absence from `workspace ls --background`).

**AC-3 (VALUE) - An ideation prototype edits code only in a granted prototype worktree, and no prototype worktree, branch, or hidden workspace remains at the ideation gate.**
Verified by: targeted local live run `go test -tags live -count=1 -timeout 15m -run '^TestLivePaseoIdeationPrototypeSmoke$' ./internal/ensigncycle -v` driving a 2-pass ideation run: (a) pre-grant checkpoint after Pass 1 (worker proposes a prototype and stops): `git worktree list --porcelain` has only `fx.RepoRoot` and `fx.StateRoot`, `fx.RepoRoot` has clean `git status --porcelain` and unchanged `HEAD`, and no `refs/heads/prototype/*` exists; (b) mid-prototype checkpoint after FO grants `.worktrees/prototype-paseo-proto` and prototype worker finishes (before Turn-3 teardown): `.worktrees/prototype-paseo-proto` exists on branch `prototype/paseo-proto` containing `proto_probe.txt`, `fx.RepoRoot` has no `proto_probe.txt` and clean status, and the `${name}-proto` worker ran in a `background: true` workspace with `inspect.Cwd == protoWorktree`; (c) pre-gate checkpoint after Turn-3 teardown: `.worktrees/prototype-paseo-proto` and `refs/heads/prototype/paseo-proto` are absent, `protoWsID` is absent from `paseo workspace ls --background --json`, `frontmatter.worktree` is empty, and the entity body in `.spacedock-state` records the prototype marker (`PASEO-PROTO-SPIKE-OK`) in `## Risk evidence`. Falsifying edits: (3a) drop the no-unrequested-edit rule in `paseo-ensign-runtime.md` (Pass 1 edits `fx.RepoRoot`, failing pre-grant checkpoint); (3b) dispatch the granted prototype into `foWs` instead of `.worktrees/prototype-*` (fails isolation checkpoint); (3c) omit `git worktree remove`, `git branch -D`, or `paseo workspace archive` before the gate (fails pre-gate checkpoint).

## Test plan

| AC | Proof owner | Validation mode | Falsifying edit(s) | Estimated cost / complexity |
|---|---|---|---|---|
| AC-1 | Extend `TestLivePaseoDispatchSmoke` (`internal/ensigncycle/paseo_live_smoke_test.go`) | Live isolated Paseo daemon (`-tags live`, also runs in optional CI lane `.github/workflows/paseo-live-e2e.yml`) | Revert Verb 1 Mode A to first-match `workspace ls` by `cwd` → decoy workspace created before `foWs` wins | Low incremental cost: +1 non-worktree `ideation` worker turn (~60–90s) inside the existing isolated daemon and FO session |
| AC-2 | Extend `TestLivePaseoDispatchSmoke` (`internal/ensigncycle/paseo_live_smoke_test.go`) | Live isolated Paseo daemon (same run as AC-1; Turn-2 `paseo send` splits pre-teardown `background: true` check from post-teardown archive check without polling races) | (a) Omit `--background` on Mode B `workspace create`; (b) omit `paseo workspace archive` on worktree removal | Low incremental cost: +1 short `paseo send` teardown turn (~20–30s); total `TestLivePaseoDispatchSmoke` stays ~3–5m (well inside CI's 15m timeout) |
| AC-3 | New `TestLivePaseoIdeationPrototypeSmoke` (`internal/ensigncycle/paseo_prototype_live_test.go`) — separate proof owner justified because a 3-turn / 2-worker proposal→grant→teardown loop tests a distinct lifecycle and keeps CI's default smoke fast | Live isolated Paseo daemon (`-tags live`, local targeted run; optional to wire into CI later) | (a) Allow unrequested edits in Pass 1; (b) run granted prototype in `foWs` instead of `.worktrees/prototype-*`; (c) skip worktree/branch/workspace cleanup before gate | Moderate: 1 isolated daemon, 1 FO (3 turns via `paseo send`), 2 short workers (~4–6m total); reuses `startIsolatedPaseoDaemon`, `setupPaseoSplitRootFixture`, `waitForPaseoAgentIdle` with zero new harness machinery |
| Structural / offline guards | Existing `go test ./...`, `go test ./... -race`, `spacedock status --workflow-dir docs/dev --validate` (`TestBootResidentDeferredLoadPointsResolve`, `TestFOInstructionComponentCaps`, `TestPaseoRuntimeAdaptersResolveOnDisk`, `TestPaseoLiveWorkflowSecurityAndModelSSOT`) | Deterministic offline | Broken `references/*.md` link in `paseo-fo-dispatch.md`, byte-cap breach in `first-officer-shared-core.md`, or hardcoded `codex.exec` model literal in `docs/runtime-live-ci.md` | Seconds; zero new prose-grep tests (banned by Proof policy) |

- **Availability note:** Both live tests require local `paseo` CLI plus `codex` auth (or `SPACEDOCK_PASEO_LIVE_PROVIDER` override, e.g. `antigravity/gemini-4-neon`). If an implementation or validation ensign runs inside a sandbox that blocks nested `paseo daemon start` or `~/.codex/auth.json`, record the exact unavailability and execute the two targeted live runs from a daemon-capable host before the validation gate.
- **Required CI lanes on PR:** Diff touches `skills/first-officer/references/paseo-fo-dispatch.md` and `skills/ensign/references/paseo-ensign-runtime.md` (Paseo adapters only; zero changes to Claude/Codex/Pi adapters or host-neutral core), so offline `go test ./...` plus targeted Paseo live runs (`TestLivePaseoDispatchSmoke` and `TestLivePaseoIdeationPrototypeSmoke`) govern verification. Detached adversarial audit applies because `skills/**` is a high-stakes surface.

### Feedback Cycles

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
