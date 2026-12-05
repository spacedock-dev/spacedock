---
title: Retire worker_key and the spacedock-ensign- worktree prefix
status: validation
source: "CL, 2026-12-04: worker names went semantic in fe0fe4401 but worktree paths and the worker_key doc did not"
started: 2026-12-04T22:39:41Z
completed:
verdict:
score:
worktree: .worktrees/spacedock-ensign-worker-key-and-worktree-prefix-cleanup
issue:
pr: 911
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
        - id: gate:pg0rzafy5htxakrp2wve9fve:ideation
          stage: ideation
          attempts:
            - id: gate-attempt:pg0rzafy5htxakrp2wve9fve-ideation-1
              briefing:
                id: briefing:pg0rzafy5htxakrp2wve9fve:ideation:attempt-1:revision-1
                digest: sha256:4a460c7931a0ea90e41e8d4eed6f447830bce9d204da58f2fb98c536879f0a73
                room-ref: '@review/ideation/briefing-1'
              resolution:
                type: Resolution
                id: resolution:spacedock:pg0rzafy5htxakrp2wve9fve:ideation:1
                briefing: briefing:pg0rzafy5htxakrp2wve9fve:ideation:attempt-1:revision-1
                by: person:captain
                at: "2026-12-04T22:51:00.711129Z"
                decision: approve
                reason: |-
                    Approve ideation: CL said "approve worker_key" for briefing:pg0rzafy5htxakrp2wve9fve:ideation:attempt-1:revision-1 (sha256:4a460c7931a0ea90e41e8d4eed6f447830bce9d204da58f2fb98c536879f0a73).
                    Via: CL, direct chat with the first officer, 2026-12-04.
              application:
                target-stage: implementation
                state: consumed
        - id: gate:pg0rzafy5htxakrp2wve9fve:validation
          stage: validation
          attempts:
            - id: gate-attempt:pg0rzafy5htxakrp2wve9fve-validation-1
              briefing:
                id: briefing:pg0rzafy5htxakrp2wve9fve:validation:attempt-1:revision-1
                digest: sha256:f04056b3d22c77a4e34f89bc3b9f6456f298802ac85f917c62589d728eabf0a5
                room-ref: '@review/validation/briefing-1'
              resolution:
                type: Resolution
                id: resolution:spacedock:pg0rzafy5htxakrp2wve9fve:validation:1
                briefing: briefing:pg0rzafy5htxakrp2wve9fve:validation:attempt-1:revision-1
                by: agent:first-officer
                at: "2026-12-05T07:18:02.201456Z"
                decision: approve
                reason: 'Approve validation under the conn after the Fable 5.2 review (PASSED, no Material). The validator''s full-repo -race condition is not literally met: substituted by clean -race runs on the three touched packages at eadccd320 (dispatch, cli, ensigncycle); the validation checklist item stays FAILED as recorded. Polish findings go to PR follow-ups. Delivery needs all host live lanes green on the PR.'
                conn:
                    quote: you have the conn for the tasks toward 0.29pre1 (paseo related, worker_key, codex install), when fable-5.2 review the validation
                    source: CL, direct chat with the first officer, 2026-12-04
              application:
                target-stage: done
                state: pending
---

Worktrees are named after their task, the way workers already are, so `.worktrees/` reads as a list of tasks and no code or skill text carries the retired `worker_key` concept.

## Problem

Workers got semantic `{slug}-{stage}` names and `{slug}` branches in `fe0fe4401` (2026-09-15). The worktree path did not follow, and retired `worker_key` / legacy worker-name machinery survives in five places on `main` (`519b4d93a`):

- `internal/dispatch/stamp.go:94-99`: `dispatch build --stamp` derives `workerKey` from the stage's agent (`spacedock:ensign` → `spacedock-ensign`) and stamps/creates `.worktrees/spacedock-ensign-{slug}`. This is the only live producer of the `spacedock-ensign-` worktree stem.
- `skills/first-officer/references/fo-dispatch-core.md:113-117`: `## Worker Resolution` still defines `worker_key` as the stem for worktree paths (`.worktrees/{worker_key}-{slug}`) and branches (`{worker_key}/{slug}`). The branch half has been wrong since `fe0fe4401`: `stamp.go:168` creates branch `{slug}`.
- `skills/first-officer/references/paseo-fo-dispatch.md:30`: names `.worktrees/spacedock-ensign-{slug}` as `code_cwd` in the Safehouse sibling state-checkout guidance.
- `internal/dispatch/reconcile.go:401-457` (`decompose`) and `internal/dispatch/reconcile.go:472-506` (`resolveSlugToken`): dead legacy parsers with zero production callers; only unit tests call them.
- `internal/dispatch/names.go:52-55` and `internal/dispatch/build.go:32-45,707-747`: `resolveWorker` still builds legacy `spacedock-ensign-{slug}-{stage}` and `capWorkerName` candidates to recognize pre-`fe0fe4401` workers.

## Proposed approach

Pure simplification and removal; no new mechanism is introduced.

**Captain decision (CL, 2026-12-04):** legacy worker-name recognition is not needed. Remove the `spacedock-ensign-` candidates from `resolveWorker` (`names.go:52-55`) and delete `capWorkerName` with its callers; a worker resolves only by its semantic `{slug}-{stage}` name.

### 1. Code changes (`internal/dispatch/`)

- **`internal/dispatch/stamp.go:94-99`:** Remove `subagentType`/`workerKey` derivation and set `worktreeRel := filepath.Join(".worktrees", slug)`. Keep `stamp.go:105-126` unchanged: a task whose frontmatter already records `worktree:` (including an in-flight `.worktrees/spacedock-ensign-{slug}`) keeps that path and its registered branch, while a fresh worktree stage refuses any occupied `.worktrees/{slug}` path before mutation (`stamp.go:119-121`).
- **`internal/dispatch/names.go:44-68`:** Simplify `resolveWorker` to match only `semanticName(slug, stage)` plus `validWorkerSuffix(suffix)`. Drop the `"spacedock-ensign-" + slug + "-" + stage` literal and the three-style `capWorkerName` loop.
- **`internal/dispatch/build.go:32-45,707-747`:** Delete `capWorkerName` and its three now-unreferenced constants (`nameAgentMaxLen`, `nameCapTarget`, `sdB32NameIDPrefixLen`).
- **`internal/dispatch/reconcile.go:401-457,472-506`:** Delete dead `decompose` and `resolveSlugToken`. Keep `decomposeResult` (`394-399`, updating its doc comment to reference `resolveWorker`) and `isAllDigits` (`460-470`, used by `names.go:41`).

### 2. Concrete skill wording changes

**`skills/first-officer/references/fo-dispatch-core.md:113-117`**

Before:
```markdown
## Worker Resolution

Split worker identity into:
- `dispatch_agent_id` — the spawn call's agent-type parameter. Default `spacedock:ensign`; a stage's `agent: {name}` overrides.
- `worker_key` — filesystem-safe stem for worktree paths (`.worktrees/{worker_key}-{slug}`) and branches (`{worker_key}/{slug}`). Replace `:` with `-` (`spacedock:ensign` → `spacedock-ensign`); a bare name without a namespace equals `dispatch_agent_id`.
```

After:
```markdown
## Worker Resolution

- `dispatch_agent_id` — the spawn call's agent-type parameter. Default `spacedock:ensign`; a stage's `agent: {name}` overrides.
- Worktree stages create `.worktrees/{slug}` on branch `{slug}` via `dispatch build --stamp`. A task whose frontmatter already records a `worktree:` path keeps that path and its registered branch.
```

**`skills/first-officer/references/paseo-fo-dispatch.md:30`**

Before:
```markdown
5. **Safehouse sibling state checkout:** In split-root worktree stages under `paseo-safehouse`, the worker writes both `code_cwd` (`.worktrees/spacedock-ensign-{slug}`) and the sibling state checkout (`{workflow_dir}/.spacedock-state`). If Safehouse blocks the state-checkout write on a non-`/tmp` repo, the worker reports the exact diagnostic and stops rather than retrying silently.
```

After:
```markdown
5. **Safehouse sibling state checkout:** In split-root worktree stages under `paseo-safehouse`, the worker writes both `code_cwd` (`.worktrees/{slug}`) and the sibling state checkout (`{workflow_dir}/.spacedock-state`). If Safehouse blocks the state-checkout write on a non-`/tmp` repo, the worker reports the exact diagnostic and stops rather than retrying silently.
```

### 3. User-visible documentation diff

None required. Every page under `docs/site/**`, `README.md`, `docs/schema/**`, `docs/runtime-support.md`, and `internal/cli/help.go` was audited; none names `.worktrees/spacedock-ensign-`, `.worktrees/{slug}`, `worker_key`, or `{worker_key}/{slug}` (`docs/site/concepts/stage-lifecycle.md:30` states generically that code stages can use separate Git worktrees).

### 4. Test and fixture handling

- Update `--stamp` tests (`build_stamp_test.go`, `build_paseo_host_test.go`, `internal/cli/gate_ceremony_count_test.go`) to expect `.worktrees/{slug}` for fresh stamps and add an explicit AC-2 preservation fixture.
- Update `resolveWorker` and reconcile tests (`names_test.go`, `reconcile_test.go`, `reconcile_de_safety_test.go`, `reconcile_session_test.go`, `reconcile_trunk_test.go`, `reconcile_e_test.go`) from legacy `spacedock-ensign-` roster names to semantic `{slug}-{stage}` names, add a negative legacy-rejection check in `names_test.go`, and update ambiguity fixtures (`names_test.go:124-126`, `build_stamp_test.go:618-626`) to use a real semantic stage-boundary collision (`thing` + `thing-pre` with stages `pre-implementation` + `implementation`).
- Delete dead-symbol tests: remove `internal/dispatch/reconcile_decompose_test.go` (moving `TestParseIncludeRoundTrip` at lines `114-137` into `reconcile_test.go`), remove `TestResolveSlugTokenSafetyProperties` (`reconcile_namecap_test.go:216-289`), and drop the stale `sdB32NameIDPrefixLen` error argument in `build_namecap_test.go:130`.
- Leave the 11 active non-`--stamp` golden files under `internal/dispatch/testdata/golden/` and `parity_harness_test.go:103-109` untouched: they test `dispatch build` (non-`--stamp`) preserving pre-recorded legacy `worktree:` values and branches, matching `fe0fe4401`. (The 2 unreferenced `build-schemaversion-{float-2.0,int-2}.txt` goldens have zero callers repo-wide and are left out of scope.)

## Risk evidence

**No spike needed:** this change relies solely on proven mechanisms already shipping on `main`: `stamp.go:105-126,167-172` already creates branch `{slug}`, preserves pre-recorded `entityFields["worktree"]` via `registeredWorktreeBranch`, and refuses occupied paths before mutation; `names.go:16-69` already resolves semantic `{slug}-{stage}` worker names.

### Backlog open questions resolved

1. **Non-default stage `agent:` worktree isolation:** No workflow relies on two agents holding separate worktrees for one task. Entity frontmatter has a single scalar `worktree:` field, `stamp.go:105-108` already reuses that path across all subsequent stages regardless of `agent:`, and `stamp.go:168` creates branch `{slug}` (not `{workerKey}/{slug}`). No workflow README or commission template in the repo declares a non-default `agent:` on a `worktree: true` stage (`skills/commission/SKILL.md:346,564` only documents optional `agent:`).
2. **Collision with a hand-made `.worktrees/{slug}`:** `stamp.go:119-121` checks `os.Stat(worktreePath)` when `existing` is false and returns exit 1 before any frontmatter stamp or state commit with `dispatch build --stamp: worktree path "<gitRoot>/.worktrees/<slug>" already exists`. The diagnostic names the exact path and carries the `--stamp:` discriminator prefix; `TestStampRefusesWorktreePathOnWrongBranch` (`build_stamp_test.go:559-586`) already pins this refusal.
3. **Complete `.worktrees/spacedock-ensign-` reader inventory (code, skills, docs, Compass, cleanup):**
   - **Code — writer (to change):** `internal/dispatch/stamp.go:94-99` (only live producer).
   - **Code — prefix-agnostic readers (verified, no change):** `internal/dispatch/stamp.go:105-118` (`registeredWorktreeBranch`), `internal/dispatch/build.go:288,414-429,527-549` (reads `entityFields["worktree"]` verbatim; checks generic `/.worktrees/` containment), `internal/dispatch/reconcile.go:785-824` (`classD` reads `rec.worktree` verbatim), `internal/status/boot.go:32-76` (`scanOrphans` reads `e.fields["worktree"]` and `git worktree list --porcelain`), `internal/status/merge.go:128,491,1010-1019,1074-1097` (cleanup command `git worktree remove %s`, branch check, and ancestor verification all read `fields["worktree"]` verbatim), `internal/status/handlers.go:583,681-686` (generic `.worktrees` and nested-`.git` prune), `internal/cli/codex_marketplace.go:15,143` (generic `.worktrees` exclude).
   - **Code — dead/legacy worker-name readers (to change/delete):** `internal/dispatch/names.go:52-55`, `internal/dispatch/build.go:32-45,707-747`, `internal/dispatch/reconcile.go:401-457,472-506`.
   - **Skills & mods (to change):** `skills/first-officer/references/fo-dispatch-core.md:113-117`, `skills/first-officer/references/paseo-fo-dispatch.md:30`.
   - **Skills & mods — prefix-agnostic (verified, no change):** `skills/survey/references/queries.sql:244-246` (strips `.worktrees/<wt>/` generically; lines `101,126-127,134` match historical `/tmp/spacedock-dispatch/spacedock-ensign-*.md` filenames, not `.worktrees/`), `skills/commission/SKILL.md:269-273,560`, `skills/ensign/references/ensign-shared-core.md:36`, `skills/present-gate/SKILL.md:33`, `mods/pr-merge.md:15,17,35-119`.
   - **Docs (verified, no change):** zero matches under `docs/site/**`, `README.md`, `docs/schema/**`, `docs/runtime-support.md`, or `internal/cli/help.go`. Historical session logs `docs/dev/_debriefs/2026-06-19-01.md:60` and `docs/dev/_handoffs/2026-06-19-layered-fo-rework.md:17` are archived point-in-time records.
   - **Compass (`spacedock-dev/compass` `main`, verified via GitHub API):** zero `.worktrees/spacedock-ensign-` readers. `compass/skills/compass/compass_runtime/sessions.py:364-372` derives `worktree` from Git `.git`/`commondir` via `os.path.basename(checkout)` (automatically displays cleaner `{slug}`), `sessions.py:317-330` only infers `.claude/worktrees/<name>`, `frontend/src/sessions/worktree.ts:4-7` renders the string verbatim, and `compass/skills/compass/compass_runtime/spacedock.py` has zero `.worktrees` references (its `spacedock-ensign-` strings at `spacedock.py:99,134,987` are worker/dispatch-file parsers, separate from worktrees).
   - **Tests & cleanup fixtures:** `--stamp` and reconcile test files listed in Proposed approach §4 must update; `internal/ensigncycle/shallow_boot_assert_test.go:107` already globs `.worktrees/*gate-check*` (matches `.worktrees/gate-check` unchanged); `internal/dispatch/parity_harness_test.go:104-108` and its 11 active golden files exercise pre-recorded legacy worktree pass-through and remain green.

## Out of scope

Renaming or moving existing worktrees on disk; branch naming (already `{slug}`); worker (agent) names (already `{slug}-{stage}`); historical debriefs, stream-jsonl captures, `skills/survey/references/queries.sql` dispatch-file transcript matching, orphaned `build-schemaversion-*.txt` goldens, and `spacedock-dev/compass` worker-name cleanup.

## Expected surface and tolerance

Estimate net LOC change: -317, across 18 files.

- **Insertions:** ~164 lines (15 production/skill, 149 test)
- **Deletions:** ~481 lines (178 production/skill, 303 test)
- **Net:** -317 lines (strictly net negative; tolerance band `-400` to `-200` net LOC, `18 ± 3` files)
- **Expected files (18):**
  - Production & skills (6): `internal/dispatch/stamp.go` (+1/-6), `internal/dispatch/names.go` (+7/-14), `internal/dispatch/build.go` (+0/-56), `internal/dispatch/reconcile.go` (+4/-98), `skills/first-officer/references/fo-dispatch-core.md` (+2/-3), `skills/first-officer/references/paseo-fo-dispatch.md` (+1/-1).
  - Tests (12): `internal/dispatch/reconcile_decompose_test.go` (deleted, +0/-137), `internal/dispatch/reconcile_namecap_test.go` (+0/-74), `internal/dispatch/build_stamp_test.go` (+61/-14), `internal/dispatch/build_paseo_host_test.go` (+1/-1), `internal/dispatch/names_test.go` (+22/-39), `internal/dispatch/build_namecap_test.go` (+5/-6), `internal/dispatch/reconcile_test.go` (+42/-17), `internal/dispatch/reconcile_de_safety_test.go` (+6/-6), `internal/dispatch/reconcile_session_test.go` (+4/-4), `internal/dispatch/reconcile_trunk_test.go` (+3/-3), `internal/dispatch/reconcile_e_test.go` (+1/-1), `internal/cli/gate_ceremony_count_test.go` (+4/-1).
- **Declared observable semantic changes:**
  - **Stored formats (`worktree:` frontmatter & filesystem path):** fresh `dispatch build --stamp` writes `worktree: .worktrees/{slug}` and creates `<gitRoot>/.worktrees/{slug}` instead of `.worktrees/spacedock-ensign-{slug}`. Pre-recorded `worktree:` values keep their existing format and path.
  - **Runtime behavior (`dispatch reconcile` / `dispatch name`):** `resolveWorker` recognizes only semantic `{slug}-{stage}` worker names; pre-`fe0fe4401` `spacedock-ensign-{slug}-{stage}` roster handles no longer resolve to an entity (per captain decision 2026-12-04).
  - **Unchanged semantics:** CLI command grammar and flags, branch naming (`{slug}`), semantic worker naming (`{slug}-{stage}`), gate/status mutation authority, and non-`--stamp` `dispatch build` pass-through of recorded worktrees.

## Acceptance criteria

Each AC names a property of the finished entity, not a stage action, and how it is verified.

**AC-1 (VALUE) - A fresh worktree stage creates `.worktrees/{slug}` on branch `{slug}`.**
Verified by: `TestStampStagesCommitsAndCreatesWorktree` (`internal/dispatch/build_stamp_test.go`), `TestBuildPaseoHostWithStampAndBareRejection` (`internal/dispatch/build_paseo_host_test.go`), and `TestGateCeremonyCollapseAC1` (`internal/cli/gate_ceremony_count_test.go`) driving `dispatch build --stamp` and asserting frontmatter `worktree == ".worktrees/<slug>"`, directory `<gitRoot>/.worktrees/<slug>` exists on branch `<slug>`, and `<gitRoot>/.worktrees/spacedock-ensign-<slug>` does not exist. Fails on today's `stamp.go` (creates `.worktrees/spacedock-ensign-<slug>`). Falsifier: restoring the `workerKey` prefix in `stamp.go`.

**AC-2 - A task whose frontmatter already records a `spacedock-ensign-` worktree keeps using it while fresh siblings use `.worktrees/{slug}`.**
Verified by: `TestStampPreservesLegacyWorktreePrefix` (`internal/dispatch/build_stamp_test.go`) running `dispatch build --stamp` on a pre-recorded `worktree: .worktrees/spacedock-ensign-legacy` task alongside a fresh sibling `fresh` in the same repo, asserting `legacy` retains `worktree: .worktrees/spacedock-ensign-legacy`, emits that path and its registered branch in the dispatch body, creates no `.worktrees/legacy`, and `fresh` creates `.worktrees/fresh` (no `.worktrees/spacedock-ensign-fresh`). Fails on today's `stamp.go` (stamps `fresh` with `spacedock-ensign-`, proving legacy preservation is distinct from the default). Post-change falsifier: removing `if existing { worktreeRel = entityFields["worktree"] }` in `stamp.go:106-108` or rewriting legacy `worktree:` values.

**AC-3 - No production code or skill text uses `worker_key` or builds the `spacedock-ensign-` worktree stem, legacy `spacedock-ensign-` worker names no longer resolve, and the documented branch name matches `{slug}`.**
Verified by: (a) `TestSemanticNames` / `TestResolveWorkerRejectsLegacyPrefix` in `internal/dispatch/names_test.go` asserting `resolveWorker` returns `ok == false` for `"spacedock-ensign-thing-implementation"`, `"spacedock-ensign-367s2zrbkm-implementation"`, and `"spacedock-ensign-001-implementation"` while resolving semantic `"thing-implementation"` (fails on today's `names.go:52-55`; falsifier: restoring any legacy candidate in `names.go`); (b) deleted symbols `decompose`, `resolveSlugToken`, and `capWorkerName` no longer compile in; (c) one-off validation grep (not a committed test) confirming zero `worker_key`/`workerKey`/`capWorkerName`/`.worktrees/spacedock-ensign` matches in production Go and `skills/`; (d) `git diff --numstat` net LOC strictly negative.

## Test plan

- **Primary proof owners (existing tests modified):**
  - `TestStampStagesCommitsAndCreatesWorktree` + `TestSemanticPublicNames` (`internal/dispatch/build_stamp_test.go`), `TestBuildPaseoHostWithStampAndBareRejection` (`internal/dispatch/build_paseo_host_test.go`), `TestGateCeremonyCollapseAC1` (`internal/cli/gate_ceremony_count_test.go`) — AC-1 fresh worktree path `.worktrees/{slug}` and branch `{slug}`. Distinct falsifying edit: re-introducing `workerKey + "-"` in `stamp.go:99`.
  - `TestSemanticNames` (`internal/dispatch/names_test.go`) — AC-3 semantic-only resolution and rejection of legacy `spacedock-ensign-` worker names. Distinct falsifying edit: restoring any legacy candidate in `names.go:52-55`.
  - `TestReconcile*` (`reconcile_test.go`, `reconcile_de_safety_test.go`, `reconcile_session_test.go`, `reconcile_trunk_test.go`, `reconcile_e_test.go`, `reconcile_namecap_test.go`) — end-to-end drift classification (A–E) with semantic worker names after dropping legacy recognition. Distinct falsifying edit: breaking `resolveWorker` suffix or slug matching in `names.go`.
  - `internal/contractlint` — structural integrity of edited `skills/first-officer/references/{fo-dispatch-core,paseo-fo-dispatch}.md`.
- **New check added (distinct falsifying edit escapes primary owners):**
  - `TestStampPreservesLegacyWorktreePrefix` (`internal/dispatch/build_stamp_test.go`) — AC-2 coexistence fixture. Why needed: existing `TestSemanticStampIdentity` only tests an absolute custom path (`custom-code`), and a standalone pre-recorded `.worktrees/spacedock-ensign-legacy` check passes vacuously on today's `stamp.go` because today's default equals the legacy prefix. Pairing `legacy` (pre-recorded `.worktrees/spacedock-ensign-legacy`) with `fresh` (empty `worktree:`) makes the fixture fail on today's `stamp.go` (`fresh` gets the legacy prefix) and pass after, while also catching a post-change regression that drops `if existing { worktreeRel = entityFields["worktree"] }` (`stamp.go:106-108`) without breaking AC-1.
- **Validation commands & cost:**
  - Deterministic (fast, seconds, local + CI): `go test ./...`, `go test ./... -race`, `gofmt -w ./cmd ./internal`, plus one-off validation grep over production Go and `skills/` pasted into the validation report (no committed prose-grep test).
  - Live CI lanes (required on PR per Proof policy path→lane mapping because `skills/first-officer/references/fo-dispatch-core.md`, `skills/first-officer/references/paseo-fo-dispatch.md`, and `internal/dispatch/` change): standard PR live lanes green before merge; no live journey grader edits required (`shallow_boot_assert_test.go:107` already globs `.worktrees/*gate-check*`).

### Feedback Cycles

## Stage Report: ideation

- DONE: Find every reader of the `.worktrees/spacedock-ensign-` stem (code, skills, docs, Compass, cleanup) and record each with a file:line citation, so the design's surface is complete.
  Audited `spacedock-v1` (code, skills, mods, docs, cleanup, tests) and `spacedock-dev/compass` (`main` via GitHub API) and recorded every writer and reader with `file:line` citations under `## Risk evidence`.
- DONE: A test plan whose AC-1 and AC-2 behaviour fixtures each fail on today's `stamp.go` and pass after, with a net-negative LOC estimate (insertions and deletions listed separately).
  Specified `TestStampStagesCommitsAndCreatesWorktree` (AC-1) and `TestStampPreservesLegacyWorktreePrefix` coexistence fixture (AC-2), both failing on today's `stamp.go` and passing after, with net `-317` LOC (`+164` / `-481`) across 18 files in `## Expected surface and tolerance` and `## Test plan`.
- DONE: Concrete before/after wording for `fo-dispatch-core.md:117` and `paseo-fo-dispatch.md:30`, and the doc diff for any user-visible page that names the worktree path.
  Recorded exact before/after diffs for `fo-dispatch-core.md:113-117` and `paseo-fo-dispatch.md:30` (AC-3) in `## Proposed approach`, and confirmed zero user-visible pages under `docs/site/**` or `README.md` name the worktree path (no doc diff needed).

### Summary

Completed ideation for retiring `worker_key`, switching `dispatch build --stamp` to `.worktrees/{slug}`, and removing dead/legacy `spacedock-ensign-` worker-name machinery (`resolveWorker` legacy candidates, `capWorkerName`, `decompose`, `resolveSlugToken`) per CL's 2026-12-04 decision. Verified all three backlog open questions, including a live check of `spacedock-dev/compass` (`main`) confirming zero `.worktrees/spacedock-ensign-` readers. Declared a net-negative expected surface (`-317` LOC: `+164` / `-481`, 18 files) and falsifiable AC-1/AC-2/AC-3 test plans ready for the ideation gate.

## Stage Report: implementation

- DONE: AC-1 and AC-2 fixtures exist, each shown failing on the base commit and passing on the branch, with the commands and output in the stage report.
  Tests-first commit `ab8a06ccd` (base production code) → `go test ./internal/dispatch -run 'TestStampStagesCommitsAndCreatesWorktree|TestStampPreservesLegacyWorktreePrefix|TestResolveWorkerRejectsLegacyPrefix|TestBuildPaseoHost...|TestSemanticPublicNames'` + `go test ./internal/cli -run TestGateCeremonyCollapseAC1` FAILED:
  `build_stamp_test.go:105: --stamp worktree=".worktrees/spacedock-ensign-thing", want ".worktrees/thing"`;
  `build_stamp_test.go:660: fresh worktree = ".worktrees/spacedock-ensign-fresh", want .worktrees/fresh`;
  `build_paseo_host_test.go:121: expected stamped worktree: ... .worktrees/stamped: no such file or directory`;
  `gate_ceremony_count_test.go:227: after: worktree = ".worktrees/spacedock-ensign-task", want ".worktrees/task"`;
  `names_test.go:51: legacy name "spacedock-ensign-thing-implementation" resolved: {slug:thing ...ok:true}` (also `...367s2zrbkm-implementation`).
  On `eadccd320` the same tests and all of `./internal/dispatch` pass.
  Claim AC-1 (fresh `.worktrees/{slug}` on branch `{slug}`, no `spacedock-ensign-{slug}` dir): `TestStampStagesCommitsAndCreatesWorktree`, `TestBuildPaseoHostWithStampAndBareRejection`, `TestSemanticPublicNames`, `TestGateCeremonyCollapseAC1`; falsifier: restoring `workerKey+"-"+slug` in `stamp.go`.
  Claim AC-2 (recorded `.worktrees/spacedock-ensign-legacy` + branch `spacedock-ensign/legacy` reused and emitted in the dispatch body, no `.worktrees/legacy`; sibling `fresh` gets `.worktrees/fresh` on `fresh`): `TestStampPreservesLegacyWorktreePrefix`; falsifiers: restoring the prefix (fresh half) or dropping `if existing { worktreeRel = entityFields["worktree"] }` (legacy half).
  Claim AC-3a (legacy names rejected, semantic resolves): `TestResolveWorkerRejectsLegacyPrefix`; falsifier: re-adding any `spacedock-ensign-` candidate to `resolveWorker`. Ambiguity fixtures (`TestSemanticStampAmbiguityBeforeMutation`, `TestDispatchNameRefusesUnsafeIdentity/ambiguous`, `TestSemanticNames`) now use the real `thing`@`pre-implementation` vs `thing-pre`@`implementation` collision.
- DONE: `go test ./...` and `go test ./... -race` pass on the branch, `gofmt` is clean, and `git diff --numstat` against the base shows a net LOC inside -400 to -200 across at most 21 files.
  On `eadccd320`, `go test ./...` → exit 0 (22 ok packages), `go test ./... -race` → exit 0 (22 ok, no DATA RACE). `gofmt -l cmd internal` reports only `internal/release/runtime_live_evidence_workflow_test.go`, which is untouched and already fails gofmt on base `519b4d93a`. I left it unformatted to stay in scope. `git diff --numstat 519b4d93a..eadccd320` → +175 / -458, **net -283 across 19 files**.
- DONE: The one-off grep for `worker_key`, `workerKey`, `capWorkerName` and `.worktrees/spacedock-ensign` over production Go and `skills/` is pasted into the stage report with zero matches.
  `grep -rnE 'worker_key|workerKey|capWorkerName|\.worktrees/spacedock-ensign' --include='*.go' --exclude='*_test.go' cmd internal skills` plus the same pattern with `--exclude='*.go'` over `skills` → no output, **0 matches** (base `519b4d93a` via `git grep`: 15). Excluded on purpose: `skills/integration/dispatch_test.go:336`, which checks that `{worker_key}-{slug}-{stage}` is absent from skill text. That guard was kept.

### Summary

Two commits on `worker-key-and-worktree-prefix-cleanup`. `ab8a06ccd` adds the tests first. `eadccd320` makes the change:
- `stamp.go` stamps `.worktrees/{slug}`.
- `resolveWorker` matches only semantic `{slug}-{stage}` names.
- `capWorkerName` and its three constants, `decompose` and `resolveSlugToken` are deleted, together with their tests (`reconcile_decompose_test.go` removed; `TestParseIncludeRoundTrip` moved to `reconcile_test.go`).
- `fo-dispatch-core.md` Worker Resolution and `paseo-fo-dispatch.md` Safehouse wording follow the approved text.

Differences from the estimate:
- 19 files instead of 18. `internal/ensigncycle/shallow_boot_assert_test.go` changed only to remove a stale `worker_key` comment; the glob is unchanged.
- `gate_ceremony_count_test.go`'s manual "before" baseline now also uses `.worktrees/{slug}` on branch `{slug}`, so the `gateCeremonyWorkerKey` constant is gone.
- Reconcile fixtures keep their pre-recorded `.worktrees/spacedock-ensign-*` `worktree:` values (legacy pass-through), and only roster names became semantic.
- The `skills/` diff needs the PR's live CI lanes before merge.

## Stage Report: validation

- DONE: Each AC re-proven independently: AC-1 and AC-2 fixtures fail on base 519b4d93a and pass on the branch head, and a falsifying edit per AC turns its test red; commands and output in the report.
  Base: `git checkout 519b4d93a -- internal/dispatch/{stamp,names,build,reconcile}.go` under head tests (restored after; tree clean). `go test ./internal/dispatch -run 'TestStampStagesCommitsAndCreatesWorktree|TestStampPreservesLegacyWorktreePrefix|TestResolveWorkerRejectsLegacyPrefix|TestBuildPaseoHostWithStampAndBareRejection|TestSemanticPublicNames' -count=1` plus `go test ./internal/cli -run TestGateCeremonyCollapseAC1` FAIL: `build_stamp_test.go:105 worktree=".worktrees/spacedock-ensign-thing", want ".worktrees/thing"`; `build_stamp_test.go:660 fresh worktree = ".worktrees/spacedock-ensign-fresh"`; `build_paseo_host_test.go:121 .worktrees/stamped: no such file`; `build_stamp_test.go:711` (no `.worktrees/ci-duration-hints`); `gate_ceremony_count_test.go:227 worktree = ".worktrees/spacedock-ensign-task"`; `names_test.go:51 legacy name "spacedock-ensign-thing-implementation" resolved` (and `...367s2zrbkm-...`). Head eadccd320: all PASS.
  AC-1 falsifier (stamp.go back to `"spacedock-ensign-"+slug`): the five AC-1 tests and `TestGateCeremonyCollapseAC1` go red with the same lines.
  AC-2 falsifier (drop `if existing { worktreeRel = entityFields["worktree"] }`): `TestStampPreservesLegacyWorktreePrefix` red, `build_stamp_test.go:652 legacy --stamp created .worktrees/legacy`. The body-path assertion alone would stay green because build.go reads `worktree:` verbatim, but the no-`.worktrees/legacy` assertion catches it.
  AC-3a falsifier (re-add a `"spacedock-ensign-"+slug+"-"+stage` candidate in resolveWorker): `TestResolveWorkerRejectsLegacyPrefix` red at `names_test.go:51`. AC-3b: `decompose`, `resolveSlugToken`, `capWorkerName` and the three constants no longer exist (grep 0 symbol definitions, package compiles). AC-3c one-off grep `worker_key|workerKey|capWorkerName|\.worktrees/spacedock-ensign` over non-test Go in cmd/internal/skills and non-Go `skills/`: 0 matches at head; base 13 Go + 2 skill lines (`fo-dispatch-core.md:117`, `paseo-fo-dispatch.md:30`). AC-3d: net negative (below).
- FAILED: `go test ./...` and `go test ./... -race` rerun by the validator on the branch head, with the net LOC and file count checked against the approved -400 to -200 band.
  `go test ./... -count=1` on eadccd320: exit 0, all packages ok (log /tmp/wkv-test.log). `-race` was STOPPED unfinished: free disk fell from 3.6 GiB to 1.0 GiB, under the FO's 1.5 GiB floor, after only 2 packages reported. It stayed at 1.0 GiB after I stopped the run, so the space is likely held by another process. The race result is not established. `git diff --numstat 519b4d93a..eadccd320`: +173 / -457, net -284 across 19 files, inside -400..-200 and 18±3. The implementation report says +175/-458/-283, which is a small arithmetic mismatch. `gofmt -l cmd internal` lists only `internal/release/runtime_live_evidence_workflow_test.go`, which fails gofmt on base too.
- DONE: A recommendation (PASSED or REJECTED) with any findings labelled Material, Deferred risk or Polish, including whether the skill-text change needs the detached adversarial audit.
  Recommendation: PASSED, on the condition that a clean `go test ./... -race` rerun passes after disk space is freed. No Material findings. Detached audit: not needed for the skill text. The two lines correct descriptive wording, the binary owns path selection, and the FO consumes `code_cwd` from dispatch output. The adversarial-edit check above (three falsifiers) covers the code. Live CI lanes remain REQUIRED before merge under the path→lane mapping: `skills/**/references/**` and the dispatch core both change, so every host lane must pass.
  Polish: `internal/dispatch/reconcile.go:684` and `:734` comments still name the deleted `decompose` / `resolveSlugToken` functions.
  Polish: stale `{workerKey}-{slug}-{stage}` / `{worker_key}-…` wording in test comments (`build_namecap_test.go:162`, `internal/ensigncycle/dispatch_recovery_assert_test.go:15,81`, `dispatch_recovery_assert_unit_test.go:29`). This is outside AC-3's production scope.
  Deferred risk: a live pre-fe0fe4401 `spacedock-ensign-{slug}-{stage}` worker no longer resolves. Reconcile skips it in classes A/B/C (`!d.ok → continue`), and `ownedSlugs` drops it, so its class-D worktree becomes report-only (no rebase). That is the safe direction, and it is the captain's 2026-12-04 decision. Trigger: an in-flight session from before Sept 2026. Promote to Material if such a session is observed and the user expects reconcile to manage it.

### Summary

I reproduced AC-1, AC-2 and AC-3 independently. Each committed fixture fails on base production code and passes at eadccd320, and each per-AC falsifying edit turns its test red. The non-race suite passes, and the diff is net -284 LOC across 19 files, inside the approved band. The `-race` suite was stopped unfinished when free disk fell to 1.0 GiB, under the FO's 1.5 GiB floor. Recommendation: PASSED if a `-race` rerun is clean. There are two Polish findings (stale comments) and one Deferred risk (legacy-named live workers are now report-only). The skill text does not need the detached audit, but all host live lanes are required before merge.
