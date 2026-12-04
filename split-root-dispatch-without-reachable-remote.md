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

Each time the local write was durable, and the tool says so ("the stamp is already durable locally"). But no envelope was emitted (and no worktree was created, even though `worktree:` had just been stamped and committed into the entity), so no worker could be dispatched. Two approved tasks sat at implementation until an SSH agent with write access to the GitHub remote was supplied, the branch was pushed once, and the identical `--stamp` builds were re-run.

On `main` (`519b4d93a`):
- `internal/dispatch/stamp.go:206-221` (`stampSync`): `statesync.ResultFailed` returns exit 1 with "state publication failed; the stamp is already durable locally", so `runStamp` stops before `git worktree add` and `dispatch build` emits no envelope.
- `internal/cli/gate_ceremony.go:52-55` (`runGateSync`): the same result prints `sync=failed phase=...` and exits 1; on `gate record --consume`, `cli.go:412-414` aborts before calling `runGateConsumeAndSync`.
- `internal/statesync/publish.go:93-111` (`Publish`): mixes two distinct failure classes under one `ResultFailed` value — (a) local checkout / preflight corruption (invalid branch, wrong root, detached HEAD / wrong branch, or a failed `git rebase --abort` leaving a conflicted tree) and (b) pure remote publication failures (unreachable origin, missing credentials, blocked push, missing remote ref). It also discards stderr from the first `git push` before running `git pull --rebase`, which masks a push error behind `fatal: couldn't find remote ref` when the state branch has never been pushed.
- `statesync.ResultHalted` (a same-entity rebase conflict with a peer's commit on `origin`) is a different case: the local and remote state disagree, and halting there (exit 3) is correct.

Publication is a sync, not a precondition for authority. The gate was recorded, the consume wrote its successor, and the stamp wrote `started` and `worktree`. Nothing in the dispatch decision needs the remote. Today the only workaround is to run the stamp's steps by hand, a deviation from the dispatch contract at every stage entry.

## Proposed approach

### 1. Chosen exit-code and stdout/stderr contract

Publication failure after a durable local write on a healthy state checkout is **non-fatal (exit `0`)** on `dispatch build --stamp`, `gate record`, `gate consume`, and `gate record --consume`. Local write/commit/preflight errors remain **fatal (exit `1`)**, usage errors remain **exit `2`**, and same-entity rebase conflicts remain **`HALT` (exit `3`)**.

| Command | Outcome | Exit | Stdout | Stderr | FO branch |
|---|---|---:|---|---|---|
| `dispatch build --stamp` (split-root) | Stamp + commit + worktree + push OK (`pushed` or `no-op`) | `0` | Valid JSON `buildOutput` with `"sync": "pushed"` \| `"no-op"` | empty | Forward envelope to `«worker.spawn»` |
| `dispatch build --stamp` (split-root) | No `origin` configured | `0` | Valid JSON `buildOutput` with `"sync": "local-only"` | empty | Forward envelope to `«worker.spawn»` |
| `dispatch build --stamp` (split-root) | Stamp + commit + worktree OK; remote publish failed | `0` | Valid JSON `buildOutput` with `"sync": "failed"` | `dispatch build --stamp: sync=failed phase=stamp (durable locally; unsynced):\n<git detail>` | Forward envelope to `«worker.spawn»`; held commits publish on next reachable sync or `state commit` |
| `dispatch build --stamp` | Local failure (status mismatch, commit fail, preflight/wrong-branch/failed-abort, worktree fail, assembly fail) | `1` | empty (no envelope) | `dispatch build --stamp: ...` (or assembly error) | Stop; remedy local error (do not dispatch) |
| `dispatch build --stamp` | Same-entity rebase conflict | `3` | empty (no envelope) | `dispatch build --stamp: HALT — same-entity rebase conflict on ...` | HALT dispatch; manual conflict resolution |
| `gate record` / `gate consume` / `gate record --consume` (split-root) | Write + commit OK; push OK (`pushed`/`no-op`), `no-origin` (`local-only`), or remote publish failed (`failed`) | `0` | Existing `key=value` lines + final `sync=pushed\|no-op\|local-only\|failed phase=record\|consume` (`--consume` continues through both phases) | Empty except on `failed`: `spacedock gate <phase>: state publication failed; the write is already durable locally (unsynced):\n<git detail>` | Proceed (`--consume` / `dispatch build --stamp`); held commits publish on next reachable sync or `state commit` |
| `gate record` / `gate consume` | Refusal / stale supersede (`condition=stale`) / local commit or checkout preflight failure | `1` | Refusal/stale line (plus `sync=... phase=consume` on stale write; `sync=failed phase=...` on preflight fail after write) | Error detail | Stop; do not dispatch (never re-run a already-closed record or consumed advance) |
| `gate record` / `gate consume` | Same-entity rebase conflict | `3` | `sync=halted phase=record\|consume` | Shared HALT stderr naming conflicting paths + peer commit | HALT dispatch; manual conflict resolution |

Non-`--stamp` and inline `dispatch build` invocations omit `"sync"` via `omitempty` (zero byte change to existing envelopes and golden fixtures).

### 2. Design decisions and mechanism justifications

1. **Distinguish remote publication failure from local checkout/preflight failure via `statesync.Outcome.PublicationFailure bool` (+ preserve `pushOut` in `Publish`).**
   - *Serves:* AC-1, AC-2, AC-3.
   - *Design:* Add `PublicationFailure bool` to `statesync.Outcome` in `internal/statesync/publish.go`. Set it to `true` ONLY on the two post-preflight remote-error return sites in `Publish` (line 110: push failed and `pull --rebase` failed without leaving a rebase in progress; line 113: `pull --rebase` integrated peers cleanly and re-push failed). Keep `PublicationFailure: false` for every `Preflight` refusal (invalid branch, non-toplevel checkout, detached HEAD / wrong branch, wrong-branch rebase) and for a failed `git rebase --abort` (checkout still conflicted). Capture stderr from the first `git push` so when `pull --rebase` also fails with a different error (e.g. `couldn't find remote ref`), `Detail` surfaces both push and pull diagnostics. Also run `statesync.Preflight(checkout, branch)` before mutating/committing in `runStamp` and `syncActiveEntity` (matching `runStateCommit`).
   - *Simplest alternative considered:* Treat every `statesync.ResultFailed` as non-fatal in `stampSync` and `runGateSync`.
   - *Why insufficient:* Violates AC-3 — a detached HEAD, wrong branch, wrong checkout root, or a failed `git rebase --abort` (leaving conflict markers in `.spacedock-state`) also returns `ResultFailed` today and must keep stopping dispatch.

2. **Carry sync state in `buildOutput.Sync` (`"sync"`, `omitempty`) on stdout JSON + stable warning line on stderr for `dispatch build --stamp`.**
   - *Serves:* AC-1.
   - *Design:* Add `Sync *string \`json:"sync,omitempty"\`` to `buildOutput` in `internal/dispatch/build.go`, populated from `stampSync`'s `statesync.Result` (`"pushed"`, `"no-op"`, `"local-only"`, `"failed"`) on split-root `--stamp` builds. On `PublicationFailure`, write `dispatch build --stamp: sync=failed phase=stamp (durable locally; unsynced):\n<detail>` to stderr and return exit `0` so `runStamp` creates the declared worktree and `runBuildFields` writes the valid JSON envelope.
   - *Simplest alternative considered:* Print a bare `sync=failed phase=stamp` text line to stdout after the JSON envelope.
   - *Why insufficient:* `dispatch build` stdout is a single JSON document consumed by `json.Unmarshal`, `jq`, and every host adapter (`printBuildUsage`: "Stdout remains the dispatch JSON envelope"). Appending non-JSON text to stdout breaks every envelope parser.

3. **Use exit `0` (not a distinct non-zero exit code such as `4`) for publication failure after a durable local write.**
   - *Serves:* AC-1, AC-2.
   - *Design:* `stampSync` and `runGateSync` return `0` when `outcome.Result == statesync.ResultFailed && outcome.PublicationFailure`. In `gate record --consume`, exit `0` from `runGateSync(..., phase=record)` lets `cli.go:412-422` continue naturally into `runGateConsumeAndSync`; in `runGateConsumeAndSync`, `if !result.Consumed && !routed { return 1 }` still exits `1` on `condition=stale` even if supersede publication failed.
   - *Simplest alternative considered:* Return a distinct non-zero exit code (e.g. exit `4`) for durable-local/unpublished outcomes.
   - *Why insufficient:* Any non-zero exit breaks `set -e` / `&&` pipelines, flags tool failures in every LLM runtime (Claude/Codex/Pi/Paseo), requires special-casing in `gate record --consume`, and creates exit-code precedence collisions when `condition=stale` (exit `1`) also fails publication. Exit `0` with explicit `"sync": "failed"` / `sync=failed phase=...` plus stderr warning lets the FO branch cleanly without ever mistaking publication failure for `pushed`.

4. **No separate "unsynced" marker file or frontmatter field; repository states reported directly via git.**
   - *Serves:* AC-1, AC-2 (negative decision — avoids unnecessary mechanism).
   - *No separate unsynced record:* Git's own state branch (`HEAD` ahead of `origin/<state-branch>`, or remote ref absent) is already the durable record. `statesync.Publish` pushes `HEAD:refs/heads/<branch>` unconditionally without relying on a local tracking ref or marker file (proved in the reproduction below: restoring `origin` and running `spacedock state commit <slug>` pushed all 3 held commits in one shot with 0 new commits). Adding a marker file or frontmatter field would create a second source of truth that drifts on manual `git push`.
   - *No-origin vs no-upstream reporting:*
     - **No `origin` remote** (`git remote get-url origin` exits non-zero): reported as `local-only` (`"sync": "local-only"` on `--stamp`, `sync=local-only phase=...` on gate verbs), exit `0`, empty stderr, no push attempted.
     - **`origin` configured, state branch absent on `origin` (no upstream):** if `origin` is reachable/writable, `Publish` pushes `HEAD:refs/heads/<branch>` and creates the remote branch (`pushed`, exit `0`). If `origin` is unreachable or rejects the push, `Publish` reports `PublicationFailure: true` -> `sync=failed` (exit `0`), stderr names the actual push error (no longer hidden behind `couldn't find remote ref`), and commits accumulate locally until a later sync succeeds.

### 3. Concrete wording changes (skills, CLI help, specs, and docs)

#### `skills/first-officer/references/fo-dispatch-core.md`

1. Under `## «dispatch.build»()`, `- **block:**` (line 191):

- **Before:**
  > - **block:** on non-zero exit (or missing binary), read stderr FIRST: a `dispatch build --stamp:`-prefixed diagnostic is a stamp/sync failure — no envelope was emitted and no authority burned; remedy the named problem and rerun the same build, never break-glass. Exit 3 is `«halt.rebase-conflict»` — HALT dispatch entirely (shared-core HALT clause); never manually dispatch against a halted or unsynced state tree. Only an assembly failure (nonzero WITHOUT the `--stamp:` prefix, or missing binary) triggers the adapter's Break-Glass Manual Dispatch template.
- **After:**
  > - **block:** on exit 0 with `"sync": "failed"` in the JSON envelope (and `dispatch build --stamp: sync=failed phase=stamp` on stderr), the stamp is durable locally and remote publication failed — do NOT block or retry dispatch; forward the emitted envelope to `«worker.spawn»` as usual (the held commit publishes on the next reachable sync or `«state.commit»(slug)`). On non-zero exit (or missing binary), read stderr FIRST: a `dispatch build --stamp:`-prefixed diagnostic is a local stamp/commit/preflight failure — no envelope was emitted and no authority burned; remedy the named problem and rerun the same build, never break-glass. Exit 3 is `«halt.rebase-conflict»` — HALT dispatch entirely (shared-core HALT clause); never manually dispatch against a halted state tree. Only an assembly failure (nonzero WITHOUT the `--stamp:` prefix, or missing binary) triggers the adapter's Break-Glass Manual Dispatch template.

2. Under `## Gate Record/Consume Implicit Sync` (lines 196-214):

- **Before:**
  ```markdown
  In a split-root workflow, `gate record`'s close and `gate consume` commit and sync their own write before returning — no separate `«state.commit»` call. Branch on the FINAL `sync=... phase=record|consume` line plus the exit code, never on which prose lines printed. A refusal path (nothing written) runs no sync and emits no sync line.

  | Landing position | Final line | Exit |
  |---|---|---|
  | close refused (validation, nothing durable) | no `recorded` line, no sync line | 1 or 2 |
  | close durable, record-sync failed | `sync=failed phase=record` | 1 |
  | close durable, record-sync rebase conflict | `sync=halted phase=record` + HALT stderr | 3 |
  | close durable+synced, consume refused (ineligible/blocked, no write) | `sync=... phase=record` + consume diagnostic | 1 |
  | close durable+synced, consume stale (superseded write, synced) | `sync=... phase=consume` | 1 |
  | advanced, consume-sync failed | `sync=failed phase=consume` | 1 |
  | advanced, consume-sync rebase conflict | `sync=halted phase=consume` + HALT stderr | 3 |
  | advanced and synced (or terminal `route=`, unspent — no sync) | `sync=pushed\|local-only\|no-op phase=consume` | 0 |

  `gate record --consume` sequences the record and consume handlers in one call: close, sync, consume, sync. It requires `--decision approve` for a chat-source close (a chat-source revise/hold is a usage error, exit 2, before any write); a room-source close reports the close and skips consume (`consume=skipped`, exit 0) when the room's decision resolves to revise/hold.

  **Recovery.** A durable-but-unsynced landing (`sync=failed`, or `sync=halted` after the HALT's manual resolution) recovers with `«state.commit»(slug)` — the standalone verb publishes whatever is locally committed but unpushed, whichever command wrote it — then resume from the durable position: a pending approval runs standalone `gate consume`; a consumed one runs `dispatch build --stamp`. Never re-run the failed gate verb or the `--consume` composite: record refuses a re-close (frozen closed) and consume refuses a re-consume (byte-clean refusal, no new commit).
  ```
- **After:**
  ```markdown
  In a split-root workflow, `gate record`'s close and `gate consume` commit and attempt to sync their own write before returning — no separate `«state.commit»` call. Branch on the exit code plus the FINAL `sync=... phase=record|consume` line, never on which prose lines printed. A refusal path (nothing written) runs no sync and emits no sync line. A remote publication failure after a durable local commit (`sync=failed` with exit 0) is non-fatal: record, consume, and `--consume` continue normally, leaving commits durable locally on the state branch ahead of `origin`. Local commit or state-checkout preflight failures (`sync=failed` or no sync line, exit 1) and same-entity rebase conflicts (`sync=halted`, exit 3) still stop.

  | Landing position | Final line | Exit |
  |---|---|---|
  | close refused (validation, nothing durable) | no `recorded` line, no sync line | 1 or 2 |
  | close durable, record local-commit/preflight failed | `sync=failed phase=record` (or no sync line) | 1 |
  | close durable, record-sync rebase conflict | `sync=halted phase=record` + HALT stderr | 3 |
  | close durable (synced or remote publish failed), consume refused (ineligible/blocked, no write) | `sync=... phase=record` + consume diagnostic | 1 |
  | close durable, consume stale (superseded write committed) | `sync=... phase=consume` | 1 |
  | advanced, consume local-commit/preflight failed | `sync=failed phase=consume` (or no sync line) | 1 |
  | advanced, consume-sync rebase conflict | `sync=halted phase=consume` + HALT stderr | 3 |
  | close durable (standalone `gate record`), synced or remote publish failed | `sync=pushed\|local-only\|no-op\|failed phase=record` | 0 |
  | advanced (or terminal `route=`, unspent — no sync), synced or remote publish failed | `sync=pushed\|local-only\|no-op\|failed phase=consume` | 0 |

  `gate record --consume` sequences the record and consume handlers in one call: close, sync, consume, sync. Because remote publication failure after a durable local close exits 0 (`sync=failed phase=record`), `--consume` continues straight into consume in the same invocation and exits 0 with `sync=failed phase=consume` when consume's local write succeeds. It requires `--decision approve` for a chat-source close (a chat-source revise/hold is a usage error, exit 2, before any write); a room-source close reports the close and skips consume (`consume=skipped`, exit 0) when the room's decision resolves to revise/hold.

  **Publishing held commits / recovery.** On exit 0 with `sync=failed`, do NOT stop or re-run the gate verb — continue to `dispatch build --stamp` (or next stage); held local commits publish on the next reachable sync or on a later `«state.commit»(slug)`. On exit 1 (local/preflight failure) or exit 3 (`sync=halted`, after manual conflict resolution), fix the local checkout/conflict and run `«state.commit»(slug)` to publish whatever is locally committed, then resume from the durable position (a pending approval runs standalone `gate consume`; a consumed one runs `dispatch build --stamp`). Never re-run a gate verb whose write already landed: record refuses a re-close (frozen closed) and consume refuses a re-consume (byte-clean refusal, no new commit).
  ```

#### `skills/fo-gate-lifecycle/SKILL.md` (capped at 7700 bytes; currently 7699 bytes -> 7693 bytes after edit, -6 bytes)

- **Before (line 59):**
  > Require exit 0, bound attempt/Briefing, `state=closed`, and decision; record validates Resolution/application before atomic write, commits, and syncs itself (split-root); `sync=`/`phase=` discriminator and recovery in fo-dispatch-core.md. Close/sync failure halts.
- **After (line 59):**
  > Require exit 0, bound attempt/Briefing, `state=closed`, and decision; record validates Resolution/application before atomic write, commits, and syncs itself (split-root); `sync=`/`phase=` rules in fo-dispatch-core.md. Remote `sync=failed` exits 0; close/HALT stops.

#### `internal/dispatch/dispatch.go` (`--stamp` help text, line 313)

- **Before:**
  > `--stamp                       Fold the ordinary post-gate dispatch steps (started/worktree frontmatter stamps, state commit+sync, worktree creation) into this build, before assembling the envelope. Refuses (no mutation) unless the entity's status already equals --stage. Incompatible with --advance.`
- **After:**
  > `--stamp                       Fold the ordinary post-gate dispatch steps (started/worktree frontmatter stamps, state commit+sync, worktree creation) into this build, before assembling the envelope. On split-root workflows, stdout JSON carries "sync" (pushed|no-op|local-only|failed); a remote publication failure after a durable local commit warns on stderr and still emits the envelope (exit 0), while local/preflight failures exit 1 and same-entity rebase conflicts exit 3. Refuses (no mutation) unless the entity's status already equals --stage. Incompatible with --advance.`

#### `internal/cli/cli.go` (`gate --help`, line 196; and pinned test `internal/cli/gate_test.go:268-270`)

- **Before:**
  > `In a split-root workflow, a successful close or consume ends with a machine-parseable \`sync=.../phase=...\` line; branch on that final line plus the exit code, never on which prose lines printed.`
- **After:**
  > `In a split-root workflow, a successful close or consume ends with a machine-parseable \`sync=.../phase=...\` line; branch on that final line plus the exit code (remote publication failure after a durable local write reports \`sync=failed\` and exits 0; local/preflight failure exits 1; rebase conflict halts with exit 3), never on which prose lines printed.`

#### `docs/site/advanced/split-root-state.md`

- **Before (lines 11-13):**
  ```markdown
  Conflicting edits to the same work item stop for your decision.

  <a id="concurrent-writers"></a>
  ```
- **After:**
  ```markdown
  Conflicting edits to the same work item stop for your decision.

  Gate decisions and worker dispatches commit locally first and do not stop when the remote is unreachable or absent. Any held commits publish on the next reachable sync or `spacedock state commit <slug>`.

  <a id="concurrent-writers"></a>
  ```

#### `docs/specs/gate-resolution-frontmatter-contract.md`

- **Before (lines 184-186):**
  ```markdown
  In a split-root workflow, a successful close commits and synchronizes its own write.
  `gate record --decision approve --consume` is the shortest approval path: it closes,
  syncs, consumes, and syncs in one invocation.
  ```
- **After:**
  ```markdown
  In a split-root workflow, a successful close commits and attempts to publish its own write;
  a remote publication failure after a durable local commit reports `sync=failed` and exits 0
  (leaving the commit locally ahead of `origin`), while local/preflight failures exit 1 and
  same-entity rebase conflicts halt with exit 3.
  `gate record --decision approve --consume` is the shortest approval path: it closes,
  syncs, consumes, and syncs in one invocation (continuing through consume even when remote
  publication fails).
  ```

## Risk evidence

Reproduced live against `/tmp/sd-main/spacedock` (`0.29.0-pre1+dev.519b4d9.dirty`) in a throwaway split-root repo `/tmp/repro-split-root-dispatch-without-reachable-remote` (deleted after recording).

### Observed baseline (`519b4d9`)

1. **Unreachable `origin` (state branch previously pushed, then `origin` pointed at missing path):**
   - `gate record task --decision approve --actor person:captain --consume --workflow-dir ...`:
     - **Exit `1`**.
     - Stdout: `recorded gate=gate:task:ideation ... decision=approve` followed by `sync=failed phase=record`.
     - Stderr: `spacedock gate record: state publication failed; the write is already durable locally: fatal: '.../missing-origin.git' does not appear to be a git repository...`
     - State: `gate: record task ideation approve` committed locally; `--consume` **did not run** (`status` stayed `ideation`, application stayed `pending`).
   - Standalone `gate consume task`:
     - **Exit `1`**.
     - Stdout: `gate=gate:task:ideation ... application=advance/consumed ... consumed=true target-stage=implementation` followed by `sync=failed phase=consume`.
     - State: `gate: consume task -> implementation` committed locally (`status: implementation`).
   - `dispatch build --host paseo --stamp ...`:
     - **Exit `1`**.
     - Stdout: **empty** (no envelope, no dispatch file created in `--dispatch-dir`).
     - Stderr: `dispatch build --stamp: state publication failed; the stamp is already durable locally: fatal: '.../missing-origin.git' does not appear to be a git repository...`
     - State: `dispatch: task entering implementation` committed locally with `started:` and `worktree: .worktrees/spacedock-ensign-task`, **but `.worktrees/` was never created**.
   - **Recovery check:** restoring `origin` to the bare repo (3 commits behind local `HEAD`) and running `spacedock state commit task`:
     - **Exit `0`**, stdout: `Published previously committed state for task to spacedock-state/dev.`
     - All 3 held commits (`gate: record`, `gate: consume`, `dispatch:`) pushed in one shot; 0 new commits created; `origin`'s `spacedock-state/dev` matched local `HEAD`.

2. **Reachable `origin` with state branch never pushed + blocked push (reproducing field finding #1):**
   - Bare `origin` exists without `refs/heads/spacedock-state/dev`; `pre-push` hook emits `Permission denied (publickey).` and exits `1`.
   - `dispatch build --host paseo --stamp`:
     - **Exit `1`**, stdout **empty**.
     - Stderr: `dispatch build --stamp: state publication failed; the stamp is already durable locally: fatal: couldn't find remote ref refs/heads/spacedock-state/dev` — confirming that `statesync.Publish` discarded the real push error and surfaced `pull --rebase`'s missing-remote-ref error instead.

3. **No `origin` remote (`git init`, no remote configured):**
   - `gate record --consume`: **Exit `0`**, stdout carries `sync=local-only phase=record` and `sync=local-only phase=consume`, stderr empty, `status: implementation` committed locally.
   - `dispatch build --host paseo --stamp`: **Exit `0`**, stdout carries valid JSON envelope (`schema_version: 2`, `name: "task-implementation"`), stderr empty, `.worktrees/spacedock-ensign-task` created, `dispatch: task entering implementation` committed locally.

4. **Adjacent observation (out of scope here):** `spacedock state ready` exits `0` on `no-origin` (`State checkout ready (no origin remote — state is local-only).`) and exits `1` on unreachable `origin`.

## Out of scope

- Credentials and SSH setup; the rebase-conflict halt (exit `3`); choosing a remote for a workflow that has none.
- Changing exit-code semantics for `spacedock state commit` (which is the explicit publication/recovery verb and must keep exiting `1` when publication fails), `spacedock state ready` (boot pull convergence), or `spacedock merge guard` (terminal archive publication) — if full offline `«engage»`/archive is wanted later, track as a separate entity.

## Expected surface and tolerance

Estimate net LOC change: +390, across 15 files.

- Insertions: ~+443; deletions: ~-53; net: ~+390 (tolerance: ±120 net LOC, 15 ± 2 files).
- **Production Go files (7 files, ~+65 / -18, net +47):**
  - `internal/statesync/publish.go` (+11 / -3)
  - `internal/dispatch/stamp.go` (+26 / -6)
  - `internal/dispatch/build.go` (+9 / -2)
  - `internal/dispatch/dispatch.go` (+1 / -1)
  - `internal/cli/gate_ceremony.go` (+12 / -5)
  - `internal/cli/state_sync.go` (+5 / -0)
  - `internal/cli/cli.go` (+1 / -1)
- **Test Go files (4 files, ~+355 / -21, net +334):**
  - `internal/statesync/publish_test.go` (+45 / -0)
  - `internal/dispatch/build_stamp_test.go` (+180 / -10)
  - `internal/cli/gate_consume_sync_test.go` (+129 / -10)
  - `internal/cli/gate_test.go` (+1 / -1)
- **Skill / doc / spec files (4 files, ~+23 / -14, net +9):**
  - `skills/first-officer/references/fo-dispatch-core.md` (+14 / -10)
  - `skills/fo-gate-lifecycle/SKILL.md` (+1 / -1; byte delta -6 -> 7693/7700 cap)
  - `docs/site/advanced/split-root-state.md` (+2 / -0)
  - `docs/specs/gate-resolution-frontmatter-contract.md` (+6 / -3)

### Declared observable semantic changes

- **Command grammar:** unchanged (no new flags or subcommands).
- **Stored formats:** unchanged (no new frontmatter fields, state files, or marker files).
- **Authority:** unchanged (gate recording, consumption, frontmatter stamping, and same-entity HALT rules retain their exact owners).
- **Runtime behavior:**
  - `dispatch build --stamp` on split-root workflows adds `"sync": "pushed"|"no-op"|"local-only"|"failed"` to stdout JSON (`omitempty` on non-stamp/inline builds); on a remote publication failure after a durable local commit, it warns on stderr (`dispatch build --stamp: sync=failed phase=stamp ...`), still creates the declared worktree, emits the JSON envelope, and exits `0`.
  - `gate record`, `gate consume`, and `gate record --consume` on split-root workflows exit `0` (instead of `1`) on a remote publication failure after a durable local commit, continuing through consume on `--consume` while reporting `sync=failed phase=record|consume` on stdout and warning on stderr.
  - `statesync.Publish` surfaces the push error alongside `pull --rebase` output when both fail with distinct messages, and marks only post-preflight remote publication failures with `PublicationFailure: true`.

## Acceptance criteria

Each AC names a property of the finished entity, not a stage action, and how it is verified.

**AC-1 - On a split-root workflow whose state branch cannot be published (unreachable `origin` or no `origin`), `dispatch build --stamp` exits `0`, emits a valid JSON dispatch envelope carrying `"sync": "failed"` (or `"local-only"`), creates any declared worktree, and leaves the stamp committed locally ahead of upstream.**
Verified by: a deterministic behaviour fixture in `internal/dispatch/build_stamp_test.go` driving `dispatch build --stamp` in a split-root repo with (a) unreachable `origin` and (b) `no-origin` — asserting exit `0`, valid JSON stdout unmarshaling with `"sync": "failed"` / `"local-only"`, stderr warning containing `sync=failed phase=stamp` on unreachable `origin` (empty on `no-origin`), worktree created on disk, and the `dispatch: <slug> entering <stage>` commit present on the state branch ahead of `origin`. Falsifier: today's `stampSync` on `519b4d9` fails the unreachable-`origin` case with exit `1`, empty stdout, and no worktree.

**AC-2 - On the same unreachable-`origin` split-root workflow, `gate record --consume` exits `0`, records and consumes the approval locally with `sync=failed phase=record` and `sync=failed phase=consume`, and a later `spacedock state commit <slug>` (or next sync) after `origin` becomes reachable publishes every held commit (`gate: record`, `gate: consume`, `dispatch:`) without creating a new commit.**
Verified by: a deterministic end-to-end fixture in `internal/cli/gate_consume_sync_test.go` that runs `gate record --consume` and `dispatch build --stamp` with `origin` unreachable, asserts exit `0` and all local commits on the state branch, then restores `origin`, runs `state commit`, and asserts `origin`'s state branch equals local `HEAD` with the exact same commit SHA (0 new commits). Falsifier: today's `runGateSync` exits `1` after `record` and never reaches `consume`.

**AC-3 - A failed local commit, a broken state-checkout preflight (detached HEAD / wrong branch / failed `rebase --abort`), or a same-entity rebase conflict still stops dispatch and gate advancement fatally with no envelope emitted.**
Verified by: existing HALT fixtures (`TestGateRecordHaltsOnSameEntityConflict`, `TestGateConsumeHaltsOnSameEntityConflict`, `internal/statesync/publish_test.go`) remaining green, plus new deterministic fixtures in `internal/dispatch/build_stamp_test.go` and `internal/cli/gate_consume_sync_test.go` covering (a) a failing `pre-commit` hook (exit `1`, empty stdout on `--stamp`, `--consume` stopped before consume), (b) detached HEAD / wrong branch preflight failure (exit `1`, empty stdout), and (c) a same-entity rebase conflict on `--stamp` (exit `3`, HALT stderr, empty stdout, no worktree). Falsifier: treating all `ResultFailed` or all `stampSync` errors as non-fatal causes the pre-commit and preflight fixtures to exit `0` and emit an envelope.

**AC-4 - First-officer skills, CLI help, and split-root docs reflect the exit-`0` remote `sync=failed` contract and remain within `internal/contractlint` component byte caps.**
Verified by: `go test ./internal/contractlint/... ./internal/cli -run TestGateHelpMatchesPublishedContract ./internal/dispatch -run TestDispatchBuildHelpBeforeRequiredFlags` passing with the exact wording changes specified above (`fo-gate-lifecycle/SKILL.md` <= 7700 bytes, `first-officer-shared-core.md` <= 23500 bytes), paired with AC-1..AC-3 proving the binary behavior those instructions describe. Falsifier: leaving `fo-gate-lifecycle/SKILL.md` over 7700 bytes fails `TestFOInstructionComponentCaps`; leaving `cli.go` and `gate_test.go` out of sync fails `TestGateHelpMatchesPublishedContract`.

## Test plan

All verification is **deterministic** (`go test ./...` and `go test ./... -race`); no live network, SSH agent, or LLM runtime smoke test is required because real local Git bare repos, missing remote paths, and `pre-push`/`pre-commit` hooks exercise the exact Git failure paths locally.

### Existing primary proof owners

- `internal/statesync/publish_test.go` — owns `statesync.Publish` / `Preflight` contract (`PublicationFailure`, error detail, ref safety, HALT).
- `internal/dispatch/build_stamp_test.go` — owns `dispatch build --stamp` behavior (AC-1, AC-3). Existing `TestStampRetriesSyncOnRetryEvenWhenAlreadyStamped` updates to assert the new exit-`0` + `"sync": "failed"` first pass while continuing to prove that a later retry/sync publishes the held commit once `origin` is unblocked.
- `internal/cli/gate_consume_sync_test.go` — owns `gate record` / `gate consume` / `--consume` implicit sync, HALT, and recovery (AC-2, AC-3). Existing `TestGateRecordSyncFailedRecoversWithStateCommit` and `TestGateConsumeSyncFailedRecoversWithStateCommit` update to assert exit `0` + `sync=failed phase=...` on blocked push while keeping repeat-refusal and `state commit` publication proofs.
- `internal/cli/gate_test.go`, `internal/dispatch/help_test.go`, `internal/contractlint/fo_function_reference_invariant_test.go` — own CLI help contracts and FO skill byte caps (AC-4).

### Planned checks and falsifying edits

| Check | Package / File | AC | Cost | Distinct falsifying edit |
|---|---|---|---|---|
| `TestPublishDistinguishesPublicationFailureAndPreservesPushError` | `internal/statesync/publish_test.go` | AC-1, AC-3 | Fast (<1s, local git) | Clear `PublicationFailure` on remote error, OR set it on `Preflight` failure, OR drop `pushOut` when `pull --rebase` reports `couldn't find remote ref` — test fails immediately. |
| `TestStampUnreachableOriginEmitsEnvelopeAndCommitsLocally` (subtests: unreachable `origin`, unpushed blocked `origin`, `no-origin`) | `internal/dispatch/build_stamp_test.go` | AC-1 | Fast (<1s, local git) | Return exit `1` on `PublicationFailure`, OR omit `"sync"` from `buildOutput`, OR emit non-JSON text to stdout (fails `json.Unmarshal`), OR skip `git worktree add` — test fails. |
| `TestGateRecordConsumeAndStampOfflineThenPublishHeldCommits` | `internal/cli/gate_consume_sync_test.go` | AC-2 | Fast (<1s, local git) | Abort `gate record --consume` on `sync=failed phase=record`, OR fail to push all 3 held commits on subsequent `state commit`, OR create an extra commit on `state commit` — test fails. |
| `TestStampLocalCommitFailureAndConflictStillStop` (subtests: failing `pre-commit` hook, detached HEAD preflight, same-entity rebase conflict) | `internal/dispatch/build_stamp_test.go` | AC-3 | Fast (<1s, local git) | Swallow `commitAndPublishEntity` `err`, OR set `PublicationFailure: true` on detached HEAD, OR turn `ResultHalted` into exit `0` — test fails. |
| `TestGateRecordLocalCommitFailureStopsBeforeConsume` | `internal/cli/gate_consume_sync_test.go` | AC-3 | Fast (<1s, local git) | Allow `gate record --consume` to continue to consume when local `git commit` or `Preflight` fails — test fails. |
| Existing HALT + cap + help tests (`TestGateRecordHaltsOnSameEntityConflict`, `TestGateConsumeHaltsOnSameEntityConflict`, `TestFOInstructionComponentCaps`, `TestGateHelpMatchesPublishedContract`, `TestDispatchBuildHelpBeforeRequiredFlags`) | `internal/cli/`, `internal/dispatch/`, `internal/contractlint/` | AC-3, AC-4 | Fast (<2s) | Breaking HALT exit `3`, exceeding 7700B cap on `fo-gate-lifecycle/SKILL.md`, or drifting `gate --help` fails the corresponding existing owner. |

### Feedback Cycles

## Stage Report: ideation

- DONE: A reproduction in a throwaway split-root repo under /tmp (unreachable origin, and no origin) recording today's exit codes and output for `dispatch build --stamp` and `gate record --consume`, which seeds AC-1 and AC-2.
  Reproduced live against `/tmp/sd-main/spacedock` (`0.29.0-pre1+dev.519b4d9.dirty`) across unreachable `origin` (both exit `1`, `--consume` aborts before consume, `--stamp` emits empty stdout and creates no worktree), unpushed blocked `origin` (reproducing exact `couldn't find remote ref` masking push error), `no-origin` (both exit `0`, `local-only`), and recovery via `state commit` pushing all 3 held commits cleanly; throwaway `/tmp/repro-split-root-dispatch-without-reachable-remote` deleted.
- DONE: A chosen exit-code and stdout contract for a failed publication after a durable local write, stated so a first officer can branch on it, and before/after wording for every skill or reference that today treats `sync=failed` as a stop.
  Chose exit `0` for post-preflight remote publication failure (`statesync.Outcome.PublicationFailure: true`), valid JSON `"sync": "failed"` + stderr `sync=failed phase=stamp` for `dispatch build --stamp`, `sync=failed phase=record|consume` + exit `0` for `gate record`/`consume`/`--consume`, exit `1` for local/preflight failures, exit `3` for HALT, and zero extra unsynced marker files; wrote exact before/after wording for `fo-dispatch-core.md`, `fo-gate-lifecycle/SKILL.md` (verified 7693/7700 bytes), `dispatch.go`, `cli.go`, `split-root-state.md`, and `gate-resolution-frontmatter-contract.md` (AC-4).
- DONE: A test plan naming behaviour fixtures for AC-1 to AC-3, each with its falsifying edit, and a net LOC estimate.
  Defined deterministic Go fixtures in `internal/statesync/publish_test.go`, `internal/dispatch/build_stamp_test.go`, and `internal/cli/gate_consume_sync_test.go` (plus existing HALT/help/contractlint owners) with distinct falsifying edits and net estimate `+390` LOC (+443/-53, ±120 net tolerance) across `15` files (±2).

### Summary

Reproduced the split-root unreachable-remote and no-origin behaviors against the prebuilt `519b4d9` binary and fleshed out the ideation spec in the entity body, keeping the main checkout untouched and deleting the `/tmp` repro repo. Designed an exit-`0` remote publication-failure contract backed by `statesync.Outcome.PublicationFailure` (so broken preflight, failed local commits, and rebase conflicts still fail hard per AC-3) and valid JSON `"sync"` reporting on `dispatch build --stamp` (avoiding non-JSON stdout breakage). Audited every skill, help string, spec, and doc file — confirming `skills/fo-gate-lifecycle/SKILL.md` drops 6 bytes to stay under its 7700-byte contractlint cap — and scoped out `state commit`, `state ready`, and `merge guard` exit codes.
