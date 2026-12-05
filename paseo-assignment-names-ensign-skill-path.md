---
title: A Paseo assignment tells the worker where the ensign skill is
status: implementation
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
        - id: gate:z2g8fst91a8ftjyqpxfcnjzc:ideation
          stage: ideation
          attempts:
            - id: gate-attempt:z2g8fst91a8ftjyqpxfcnjzc-ideation-1
              briefing:
                id: briefing:z2g8fst91a8ftjyqpxfcnjzc:ideation:attempt-1:revision-1
                digest: sha256:ceae7d5053e384c08cfbf6499c59a46bb9a060adf4141ff2dbb98c0ffb6b61b4
                room-ref: '@review/ideation/briefing-1'
              resolution:
                type: Resolution
                id: resolution:spacedock:z2g8fst91a8ftjyqpxfcnjzc:ideation:1
                briefing: briefing:z2g8fst91a8ftjyqpxfcnjzc:ideation:attempt-1:revision-1
                by: agent:first-officer
                at: "2026-12-05T07:09:00.139694Z"
                decision: revise
                reason: 'Revise under the conn: scope out of proportion (+469, a five-level search over --plugin-dir, env, launcher-adjacent, source checkout and host plugin caches). Simpler direction: the first officer knows its own skill base (the plugin directory it loaded skills/first-officer from); it passes that base to dispatch build (a flag, or an env the front door already sets), the build writes absolute paths for skills/ensign under it, and fails closed (exit 1, before any stamp) when the base is missing or incomplete. Keep the three-file check and the pre-stamp ordering; drop host-cache probing and the front-door env propagation unless the simple path cannot work. Target well under +150.'
                conn:
                    quote: you have the conn for the tasks toward 0.29pre1 (paseo related, worker_key, codex install), when fable-5.2 review the validation
                    source: CL, direct chat with the first officer, 2026-12-04
            - id: gate-attempt:z2g8fst91a8ftjyqpxfcnjzc-ideation-2
              briefing:
                id: briefing:z2g8fst91a8ftjyqpxfcnjzc:ideation:attempt-2:revision-1
                digest: sha256:1d47a1b910f3f63f2c98967a31ebcd7b4d392ddc736a8d417f35ac054db9b5a5
                room-ref: '@review/ideation/briefing-2'
              resolution:
                type: Resolution
                id: resolution:spacedock:z2g8fst91a8ftjyqpxfcnjzc:ideation:2
                briefing: briefing:z2g8fst91a8ftjyqpxfcnjzc:ideation:attempt-2:revision-1
                by: agent:first-officer
                at: "2026-12-05T07:16:59.514229Z"
                decision: approve
                reason: 'Approve cycle-2 ideation under the conn: FO-supplied --skill-base, three-file check before any stamp, no host-cache probing; +119 net. Implementation queued behind the Pi-mode and placement tasks, which edit the same binding file.'
                conn:
                    quote: you have the conn for the tasks toward 0.29pre1 (paseo related, worker_key, codex install), when fable-5.2 review the validation
                    source: CL, direct chat with the first officer, 2026-12-04
              application:
                target-stage: implementation
                state: consumed
---

A worker dispatched through Paseo can load the ensign skill on any host, because its assignment names where the skill files are. Its stage report then has the canonical format on the first try.

## Problem

Field report (2026-12-04, from a Pi first officer dispatching through Paseo on another host, split-root dev workflow dispatched through Paseo): the assignment's first instruction says to load the Spacedock `ensign` skill "using your host's skill loader or by reading those files directly", but it never says where the files are. On that host the Codex runtime had no ensign skill installed (see the companion task `codex-install-places-spacedock-skills`), so every Codex worker improvised the Stage Report: `- DONE (AC-1): …`, merged `## Acceptance criteria and test plan` headings, `- AC-1 (offline): …`. The gate's structural reads (`- DONE: <text>` plus an indented evidence line; `**AC-N — …**` under `## Acceptance criteria`) refused them, costing a format-repair round on three tasks. After the first officer added the skill's absolute path and the Stage Report Protocol to every dispatch's scope notes, reports were canonical on the first try.

The same gap showed here: every Paseo dispatch from this seat on 2026-12-04 carried a hand-written note naming `skills/ensign/` because the assignment does not.

On `main` (`519b4d93a`):
- `internal/dispatch/build.go:786` (Paseo dispatch-file first action) and `:874` (the Paseo prompt pointer) name the skill and its references by relative name only.

## Proposed approach

### 1. Chosen strategy: first officer supplies `--skill-base`, build validates and writes absolute paths

Every Spacedock first officer already retains `{first_officer_base}` — the absolute directory its host's skill loader opened `first-officer/SKILL.md` from (`skills/first-officer/SKILL.md:25`). On fresh Paseo dispatches (`host == "paseo" && !advance && !bareMode`), the first officer passes that base (`--skill-base "{first_officer_base}/.."`) to `spacedock dispatch build --host paseo`. The build validates that the `ensign` skill directory under it contains all three required regular files and writes their clean absolute paths into both the prompt pointer and the dispatch file's `## First action` block:

- `<ensign_skill_dir>/SKILL.md`
- `<ensign_skill_dir>/references/ensign-shared-core.md`
- `<ensign_skill_dir>/references/paseo-ensign-runtime.md`

**How each first officer learns its own skill base (no host-cache probing, no front-door env propagation):**

| FO host | How the host exposes `first-officer`'s location at skill load | Retained `{first_officer_base}` -> passed `--skill-base` |
|---|---|---|
| **Claude Code** | Claude's skill loader prepends `Base directory for this skill: <root>/skills/first-officer` above `SKILL.md` (recorded in `internal/ensigncycle/testdata/claude_live_wrong_root_pr446_attempt2.stream.jsonl:9`). | `{first_officer_base}` = that directory -> `--skill-base "{first_officer_base}/.."` |
| **Codex** | Codex wraps the loaded skill in `<skill><name>spacedock:first-officer</name><path><root>/skills/first-officer/SKILL.md</path>...</skill>` (recorded in `codex-native-lifecycle.jsonl:55`) and lists `(file: .../skills/first-officer/SKILL.md)` in available skills. | `{first_officer_base}` = `dirname(<path>)` -> `--skill-base "{first_officer_base}/.."` |
| **Pi** | Pi (`>= 0.83`) lists `first-officer` with its absolute `<location>` path to `SKILL.md` in `<available_skills>` (and interactive `/skill:first-officer` expands with that location; documented in `docs/site/contributing/adding-a-runtime.md:174,183` and `.pi/extensions/spacedock.ts:42-49`). | `{first_officer_base}` = `dirname(<location>)` -> `--skill-base "{first_officer_base}/.."` |
| **Other / generic Paseo harness** | The harness's skill loader or available-skills table exposes the absolute `first-officer/SKILL.md` path (including `.agents/skills/first-officer` staged by `paseo_live_helpers_test.go:147`). | `{first_officer_base}` = `dirname(path)` -> `--skill-base "{first_officer_base}/.."` |

In every install shape (Homebrew binary + Claude/Codex/Pi plugin cache, `--plugin-dir`, source checkout, `.agents/skills`), `ensign` sits alongside `first-officer` under `{first_officer_base}/..`. Because the first officer already holds `{first_officer_base}` from loading its own skill, host-cache probing and front-door env propagation are unnecessary and omitted.

### 2. Input precedence, path normalization, and pre-stamp fail-closed contract

`resolvePaseoEnsignSkillDir` lives in `internal/dispatch/build.go` right beside `resolveDispatchDir` (mirroring `--dispatch-dir` / `SPACEDOCK_DISPATCH_DIR`, with zero host-specific imports or `~/.claude`/`~/.codex`/`~/.pi` reads):

1. **Source selection:** `--skill-base DIR` takes precedence; if `--skill-base` is not passed, fall back to the existing `SPACEDOCK_REPO_ROOT` environment variable (already used by `spacedock pi`, `spacedock install`, and CI scripts). An explicit empty/invalid `--skill-base` fails immediately without falling back to `SPACEDOCK_REPO_ROOT`.
2. **Normalization and candidate check:** Canonicalize the supplied path with `filepath.Abs` (which lexically cleans `{first_officer_base}/..` into a clean absolute path with no `..` segments) and test three direct offsets under that caller-supplied base — never climbing outside `abs` and never probing host caches:
   - `filepath.Join(abs, "skills", "ensign")` — plugin/package/repo root (e.g., `SPACEDOCK_REPO_ROOT` or `<plugin_root>`)
   - `filepath.Join(abs, "ensign")` — skills directory (e.g., `"{first_officer_base}/.."`, including `.agents/skills`)
   - `abs` — direct `ensign` skill directory (e.g., `<plugin_root>/skills/ensign`)
3. **Three-file validation:** Reuse existing `isFile` (`internal/dispatch/helpers.go:64`, regular-file `os.Stat` check) to require all three files (`SKILL.md`, `references/ensign-shared-core.md`, `references/paseo-ensign-runtime.md`). Empirically verified on 2026-12-04 that stale pre-Paseo plugin caches contain `SKILL.md` and `references/ensign-shared-core.md` but lack `references/paseo-ensign-runtime.md`; checking all three prevents emitting dead paths.
4. **Fail closed before `--stamp`:**
   - `resolvePaseoEnsignSkillDir` runs in `runBuild` immediately after `resolveDispatchDir` and **before `runStamp`** (`internal/dispatch/build.go:130`), guarded by `opts.Host == "paseo" && !opts.Advance && !opts.BareMode`.
   - `--bare-mode` on `host == "paseo"` continues to reach its exit-`2` usage refusal; `--advance` skips skill resolution because reused workers already hold their operating contract.
   - When the base is missing, empty, or lacks any of the three required files, `dispatch build --host paseo` exits `1`, writes **no** dispatch file, skips `runStamp` (zero entity frontmatter or `.worktrees/` mutations), and writes an actionable diagnostic to stderr:
     - Missing/empty base: `error: host paseo requires --skill-base DIR (or SPACEDOCK_REPO_ROOT) containing the ensign skill files`
     - Incomplete base: `error: skill base "<abs>" is missing required ensign skill files (SKILL.md, references/ensign-shared-core.md, references/paseo-ensign-runtime.md)`

**Mechanism justifications (each tied to value ACs):**
- **`--skill-base` flag + `SPACEDOCK_REPO_ROOT` fallback:** *Serves* AC-1 and AC-2. *Simplest alternative considered:* relying only on `SPACEDOCK_REPO_ROOT` or an env set by the front door. *Why insufficient:* `spacedock claude|codex|pi` do not export a plugin-dir env on installed launches, `CLAUDE_PLUGIN_ROOT` is absent from agent Bash env (`install-gate-channel-aware-hint.md:247`), and Paseo-hosted FOs are launched by `paseo run` rather than the `spacedock` front door. Passing `{first_officer_base}/..` via `--skill-base` works uniformly across all hosts with zero front-door changes.
- **Direct file paths instead of embedding Stage Report prose or `go:embed`:** *Serves* AC-1 and AC-2. *Simplest alternative considered:* inlining the Stage Report Protocol text in `build.go`. *Why insufficient:* `ensign-shared-core.md` and `paseo-ensign-runtime.md` also govern frontmatter immutability, split-root path-scoped commits, rebase-conflict halts, `GIT_SSH_COMMAND='ssh -o BatchMode=yes'`, and Paseo idle/blocker handling; duplicating prose drifts from `skills/ensign/` and fails AC-1.
- **Three-file check before `runStamp`:** *Serves* AC-3 (and AC-1 completeness). *Simplest alternative considered:* checking only `SKILL.md` or validating inside `runBuildFields` after `runStamp`. *Why insufficient:* stale caches have `SKILL.md` without `references/paseo-ensign-runtime.md`, and post-stamp validation leaves dirty `started:`/`worktree:` frontmatter and orphaned worktrees on failure.

### 3. Exact before/after wording

#### `internal/dispatch/build.go:782-789` (`firstActionBlock`, Paseo branch)

**Before:**
```go
func firstActionBlock(host string) string {
	if host == "paseo" {
		return "## First action\n" +
			"\n" +
			"Before anything else, load the Spacedock `ensign` skill (`SKILL.md`, `references/ensign-shared-core.md`, and `references/paseo-ensign-runtime.md`) using your host's skill loader or by reading those files directly, then read this dispatch file and treat its content as your stage-specific assignment.\n" +
			"\n" +
			"This assignment is delivered through Paseo. Work in the assigned code directory (and commit entity/report updates path-scoped in the split-root state checkout when present). Do not invoke host-specific subagent or mailbox tools.\n"
	}
```

**After:**
```go
func firstActionBlock(host, ensignSkillDir string) string {
	if host == "paseo" {
		skillMD, sharedCore, paseoRuntime := ensignSkillFiles(ensignSkillDir)
		return "## First action\n" +
			"\n" +
			fmt.Sprintf(
				"Before anything else, read the Spacedock `ensign` skill files directly (`%s`, `%s`, and `%s`), then read this dispatch file and treat its content as your stage-specific assignment.\n",
				skillMD, sharedCore, paseoRuntime,
			) +
			"\n" +
			"This assignment is delivered through Paseo. Work in the assigned code directory (and commit entity/report updates path-scoped in the split-root state checkout when present). Do not invoke host-specific subagent or mailbox tools.\n"
	}
```

#### `internal/dispatch/build.go:872-875` (`dispatchPointerPrompt`, Paseo branch)

**Before:**
```go
func dispatchPointerPrompt(host, dispatchFilePath string) string {
	if host == "paseo" {
		return fmt.Sprintf("Load the Spacedock ensign skill (with references/ensign-shared-core.md and references/paseo-ensign-runtime.md); then Read %s and treat its content as your assignment.", dispatchFilePath)
	}
```

**After:**
```go
func dispatchPointerPrompt(host, ensignSkillDir, dispatchFilePath string) string {
	if host == "paseo" {
		skillMD, sharedCore, paseoRuntime := ensignSkillFiles(ensignSkillDir)
		return fmt.Sprintf(
			"Read the Spacedock ensign skill files (%s, %s, and %s); then Read %s and treat its content as your assignment.",
			skillMD, sharedCore, paseoRuntime, dispatchFilePath,
		)
	}
```

`skills/ensign/SKILL.md:13` matches `references/paseo-ensign-runtime.md` as a substring and continues to match unchanged; none of `paseoBannedTokens` appear in either string.

#### `skills/first-officer/references/paseo-fo-dispatch.md:23` and `:151`

**Before (`:23`):**
```markdown
1. **Build envelope & compute epoch:** Compute `cycle = 1 + count(### Feedback Cycles entries for stage S)` and `attempt` (`1` initially, `2` on single retry). Run `${SPACEDOCK_BIN:-spacedock} dispatch build --host paseo [--stamp] --workflow-dir {workflow_dir} --entity-path {entity_path} --stage {stage} --checklist-file -` (include `--stamp` on initial entry; omit `--stamp` on retry to reuse the existing worktree; always omit `--bare-mode`). Retain `name` (`{worker_base}`), `description`, `dispatch_file_path`, and `prompt`. Set `epoch="${name}-c${cycle}-a${attempt}"`.
```

**After (`:23`):**
```markdown
1. **Build envelope & compute epoch:** Compute `cycle = 1 + count(### Feedback Cycles entries for stage S)` and `attempt` (`1` initially, `2` on single retry). Run `${SPACEDOCK_BIN:-spacedock} dispatch build --host paseo --skill-base "{first_officer_base}/.." [--stamp] --workflow-dir {workflow_dir} --entity-path {entity_path} --stage {stage} --checklist-file -` (pass `{first_officer_base}/..` so the build resolves the sibling `ensign` skill from the same install you loaded `first-officer` from; include `--stamp` on initial entry; omit `--stamp` on retry to reuse the existing worktree; always omit `--bare-mode`). Retain `name` (`{worker_base}`), `description`, `dispatch_file_path`, and `prompt`. Set `epoch="${name}-c${cycle}-a${attempt}"`.
```

**Before (`:151`):**
```markdown
- `«worker.spawn»` -> Pre-Spawn (`dispatch build --host paseo [--stamp]`, compute `epoch="${name}-c${cycle}-a${attempt}"`, resolve canonical `code_cwd`) -> Verb 1 find-or-create -> Verb 2 (`run --no-wait`, stdout-only JSON parse, `spacedock.worker=$name`, `spacedock.epoch=$epoch`). Forward the emitted pointer verbatim (optional ordinary FO scope notes appended after a newline), obeying the opening state-invariant above.
```

**After (`:151`):**
```markdown
- `«worker.spawn»` -> Pre-Spawn (`dispatch build --host paseo --skill-base "{first_officer_base}/.." [--stamp]`, compute `epoch="${name}-c${cycle}-a${attempt}"`, resolve canonical `code_cwd`) -> Verb 1 find-or-create -> Verb 2 (`run --no-wait`, stdout-only JSON parse, `spacedock.worker=$name`, `spacedock.epoch=$epoch`). Forward the emitted pointer verbatim (optional ordinary FO scope notes appended after a newline), obeying the opening state-invariant above.
```

#### `skills/first-officer/SKILL.md:43` (unsupported-harness fallback)

**Before:**
```markdown
   - **Dispatch boundary:** Read `{first_officer_base}/references/fo-dispatch-core.md` and build host-neutral assignments with `spacedock dispatch build --host paseo`. Map worker capabilities onto this harness's native features resembling Claude (`Agent` / background subagent) or Codex (`spawn_agent` / `wait_agent` / `list_agents`).
```

**After:**
```markdown
   - **Dispatch boundary:** Read `{first_officer_base}/references/fo-dispatch-core.md` and build host-neutral assignments with `spacedock dispatch build --host paseo --skill-base "{first_officer_base}/.."`. Map worker capabilities onto this harness's native features resembling Claude (`Agent` / background subagent) or Codex (`spawn_agent` / `wait_agent` / `list_agents`).
```

#### `skills/ensign/references/ensign-shared-core.md:112-115`

**Before:**
```markdown
Paseo / host-neutral:

    Load the Spacedock ensign skill (with references/ensign-shared-core.md and references/paseo-ensign-runtime.md); then Read /tmp/spacedock-dispatch/{name}.md and treat its content as your assignment.
```

**After:**
```markdown
Paseo / host-neutral:

    Read the Spacedock ensign skill files ({ensign_skill_dir}/SKILL.md, {ensign_skill_dir}/references/ensign-shared-core.md, and {ensign_skill_dir}/references/paseo-ensign-runtime.md); then Read /tmp/spacedock-dispatch/{name}.md and treat its content as your assignment.
```

#### User-facing doc diff: `docs/site/reference/command-reference.md:65-69`

**Before:**
```markdown
`spacedock dispatch build --dispatch-dir DIR` selects the assignment directory. The flag takes precedence over `SPACEDOCK_DISPATCH_DIR`.
The default is `/tmp/spacedock-dispatch`. Relative paths resolve from the current directory. Empty or invalid values cause an error.
Assignment filenames include an eight-character content hash. Equal assignments reuse the file. Conflicting content causes an error without replacement.
If workers use a private `/tmp`, select a directory that both processes can read.
```

**After:**
```markdown
`spacedock dispatch build --dispatch-dir DIR` selects the assignment directory. The flag takes precedence over `SPACEDOCK_DISPATCH_DIR`.
The default is `/tmp/spacedock-dispatch`. Relative paths resolve from the current directory. Empty or invalid values cause an error.
Assignment filenames include an eight-character content hash. Equal assignments reuse the file. Conflicting content causes an error without replacement.
If workers use a private `/tmp`, select a directory that both processes can read.

For `--host paseo`, pass `--skill-base DIR` (or set `SPACEDOCK_REPO_ROOT`) to identify the plugin, skills, or `ensign` skill directory; the build writes clean absolute paths to `SKILL.md`, `references/ensign-shared-core.md`, and `references/paseo-ensign-runtime.md`. If the base is missing or lacks any of those three files, the build exits `1` without writing an assignment or stamping state.
```

### 4. Decision on Codex (`--host codex`) and Pi (`--host pi`) dispatch

**Neither `--host codex` nor `--host pi` needs this change; leave `--host claude`, `--host codex`, and `--host pi` byte-identical.**

- **Codex (`--host codex`):** Native Codex dispatch runs under `spacedock codex` and emits `$spacedock:ensign; then Read ...` (`build.go:877`). Fixing broken Codex skill placement on `spacedock install --host codex` belongs to the companion task `codex-install-places-spacedock-skills`. Codex workers dispatched *through Paseo* (the field-report case) use `--host paseo` and receive absolute paths from this task.
- **Pi (`--host pi`):** Native Pi dispatch emits structured `"agent": "worker", "skill": "ensign"` (`build.go:693-702`) for `pi-subagents`, and `runPi` already validates ensign skill discoverability at launch. Pi FOs dispatching workers *through Paseo* pass `--skill-base "{first_officer_base}/.."` on `--host paseo`.
- **Claude (`--host claude`):** Uses `Skill(skill="spacedock:ensign")`, pinned byte-identical by `TestBuildClaudeHostGoldenByteIdentical`.

## Risk evidence

- **Field report (2026-12-04):** Pi FO dispatching Codex workers through Paseo on a host where Codex had no Spacedock skills installed; 3/3 consecutive tasks failed structural gate reads (`- DONE (AC-1):`, merged acceptance-criteria headings) until the FO manually added the ensign skill's absolute path to scope notes.
- **Baseline falsifier exercised (2026-12-04):** Running `/private/tmp/sd-main/spacedock dispatch build --host paseo` against a throwaway workflow emitted `"Load the Spacedock ensign skill (with references/ensign-shared-core.md and references/paseo-ensign-runtime.md); then Read ..."` and relative names in `## First action` (confirming AC-1 fails on `main`).
- **Host skill-base exposure verified across all three FO hosts:**
  - Claude: `internal/ensigncycle/testdata/claude_live_wrong_root_pr446_attempt2.stream.jsonl:9` confirms `Base directory for this skill: <root>/skills/first-officer`.
  - Codex: `docs/dev/.spacedock-state/workflow-owned-same-stage-revision/artifacts/validation/tip35148797301/codex/codex-native-lifecycle.jsonl:55` confirms `<skill><name>spacedock:first-officer</name><path><root>/skills/first-officer/SKILL.md</path>`.
  - Pi: `docs/site/contributing/adding-a-runtime.md:174,183` and `.pi/extensions/spacedock.ts:42-49` confirm `<available_skills>` supplies absolute `first-officer/SKILL.md` locations on `pi >= 0.83`.
- **Three-file validation necessity verified (2026-12-04):** Stale pre-Paseo caches on disk contained `SKILL.md` and `references/ensign-shared-core.md` without `references/paseo-ensign-runtime.md`, proving a 1-file check would emit a dead path.
- **No additional code spike needed:** All relied-on primitives are already proven in-tree (`isFile` in `internal/dispatch/helpers.go:64`, `resolveDispatchDir` pre-stamp ordering in `internal/dispatch/build.go:125,969`, `{first_officer_base}` retention in `skills/first-officer/SKILL.md:25` and `skills/integration/install_hint_channel_test.go`, and `paseoRunArgs` `--env` support in `internal/ensigncycle/paseo_live_controls_test.go:41-57`).
- **Residual runtime risk:** Under restrictive worker sandboxes (e.g., `paseo-safehouse`), the worker must have read access to the FO's skill base directory (e.g. `~/.claude/plugins/cache/...` or `~/.pi/agent/git/...`). AC-2's live isolated-home Paseo dispatch exercises this end-to-end.

## Out of scope

- Host plugin-cache probing (`~/.claude`, `~/.codex`, `~/.pi`) or front-door env propagation (`SPACEDOCK_PLUGIN_DIR`).
- Installing Spacedock skills on Codex or fixing `spacedock install --host codex` / `spacedock doctor` (companion task `codex-install-places-spacedock-skills`).
- Changing `--host claude`, `--host codex`, `--host pi`, or `--advance` prompts/envelopes.
- Bundling or `go:embed`-ing skill files into the Go binary or changing gate Stage Report / acceptance-criteria parsers.

## Expected surface and tolerance

Estimate net LOC change: +119, across 10 files.

- **Insertions / deletions breakdown:** `+137 / -18` (net `+119`).
  - Production Go (2 files: `internal/dispatch/dispatch.go` `+10/-0`, `internal/dispatch/build.go` `+39/-4`): `+49 / -4` (net `+45`).
  - Skill & user docs (4 files: `skills/first-officer/references/paseo-fo-dispatch.md` `+2/-2`, `skills/first-officer/SKILL.md` `+1/-1`, `skills/ensign/references/ensign-shared-core.md` `+1/-1`, `docs/site/reference/command-reference.md` `+3/-0`): `+7 / -4` (net `+3`).
  - Tests (4 files: `internal/dispatch/build_paseo_host_test.go` `+46/-8`, `internal/dispatch/build_artifact_test.go` `+4/-1`, `skills/integration/dispatch_test.go` `+5/-1`, `internal/ensigncycle/paseo_live_smoke_test.go` `+26/-0`): `+81 / -10` (net `+71`).
- **Tolerance:** net `+80` to `+145` LOC across `8` to `12` files.
- **Observable semantic changes declared:**
  - *Command grammar:* `spacedock dispatch build` adds `--skill-base DIR` (with `SPACEDOCK_REPO_ROOT` fallback when `--skill-base` is omitted).
  - *Runtime behavior:* Fresh `dispatch build --host paseo` resolves `<ensign_skill_dir>` from `--skill-base` (or `SPACEDOCK_REPO_ROOT`), writes clean absolute paths to `SKILL.md`, `references/ensign-shared-core.md`, and `references/paseo-ensign-runtime.md` in both `prompt` and `## First action`, and exits `1` before `--stamp` (no artifact, no state/worktree mutation) when the base is missing or incomplete. `--host claude`, `--host codex`, `--host pi`, `--bare-mode` (exit `2`), and `--advance` are unchanged.
  - *Stored formats & authority:* Unchanged (dispatch JSON `schema_version` remains `2`; entity frontmatter, gate records, and FO/ensign write-scope rules are unchanged).

## Acceptance criteria

Each AC names a property of the finished entity, not a stage action, and how it is verified.

**AC-1 - A Paseo assignment names clean absolute paths to all three ensign skill files derived from `--skill-base` (or `SPACEDOCK_REPO_ROOT`), and every named path exists as a regular file on disk.**
Verified by: deterministic `dispatch build --host paseo` unit and integration fixtures passing `--skill-base` in all three supported shapes (plugin/repo root, sibling skills dir including `"{first_officer_base}/.."` with `..` cleaned, and direct `ensign` dir) plus `SPACEDOCK_REPO_ROOT` fallback and `--skill-base` precedence over `SPACEDOCK_REPO_ROOT`: both `prompt` and `## First action` name exact clean absolute paths (`filepath.IsAbs`, no `..`) to `SKILL.md`, `references/ensign-shared-core.md`, and `references/paseo-ensign-runtime.md`, and `os.Stat` confirms all three are regular files on disk. Falsifier: `main` (`519b4d93a`) emits relative names only (0/3 absolute paths).

**AC-2 - A Paseo-dispatched worker with no host Spacedock skills installed writes a canonical stage report on its first turn (0 format-repair rounds).**
Verified by: a live isolated-daemon Paseo test (`-tags live`) dispatching a single worker whose isolated `CODEX_HOME` contains auth only (zero Spacedock plugins/skills) using the verbatim `prompt` from `spacedock dispatch build --host paseo --skill-base <staged_skills> --stamp`: on the worker's first turn with zero repair rounds, `spacedock status --read <entity> --stage implementation --checklist --json` exits `0` with every checklist item parsed as `DONE:`, non-empty evidence, and non-empty `### Summary` (and existing `TestLivePaseoDispatchSmoke` exercises the FO passing `--skill-base "{first_officer_base}/.."` with `SPACEDOCK_REPO_ROOT` scrubbed). Falsifier: reverting `build.go:786`/`:874` to relative names leaves a skill-less worker guessing Stage Report syntax (3/3 failed tasks in the 2026-12-04 field baseline).

**AC-3 - `dispatch build --host paseo` fails closed with exit `1` before `--stamp` when the skill base is missing, empty, or incomplete, without writing an assignment or mutating workflow state.**
Verified by: deterministic `dispatch build --host paseo --stamp` fixtures covering (a) neither `--skill-base` nor `SPACEDOCK_REPO_ROOT` set, (b) explicit empty `--skill-base=""` even when `SPACEDOCK_REPO_ROOT` is valid, and (c) an incomplete base missing `references/paseo-ensign-runtime.md`: each exits `1` with an actionable stderr diagnostic, leaves the dispatch directory empty, leaves entity frontmatter (`started:`, `worktree:`) and `.spacedock-state` `HEAD` unchanged, and creates no `.worktrees/` directory; `--bare-mode` still exits `2` and `--advance` still exits `0` without `--skill-base`. Falsifier: falling back to relative names exits `0`, or validating after `runStamp` mutates frontmatter/worktree before exiting `1`.

## Test plan

- **Primary proof owners (all existing — zero new test files):**
  1. `internal/dispatch/build_paseo_host_test.go` (primary owner for Paseo dispatch shape, `--skill-base` / `SPACEDOCK_REPO_ROOT` resolution, and pre-stamp fail-closed behavior — AC-1, AC-3)
  2. `internal/dispatch/build_artifact_test.go` (existing Paseo artifact publication/dir-selection tests updated to pass `--skill-base` in `artifactArgs`)
  3. `skills/integration/dispatch_test.go` (existing split-root Paseo integration fixture updated to pass `--skill-base repoRoot(t)` and verify emitted absolute paths exist on disk — AC-1)
  4. `internal/hostneutrality/host_neutrality_test.go`, `internal/dispatch/build_codex_host_test.go`, `internal/dispatch/build_pi_host_test.go`, `internal/dispatch/build_parity_test.go` (existing regression guards proving host neutrality and byte-identical Claude/Codex/Pi outputs)
  5. `internal/ensigncycle/paseo_live_smoke_test.go` (existing live Paseo smoke harness extended with a skill-less worker test — AC-2)

- **Checks and distinct falsifying edits:**
  1. **Absolute-path emission & input-shape matrix (`internal/dispatch/build_paseo_host_test.go`, deterministic, <1s):** Run `dispatch build --host paseo` with (a) `--skill-base <plugin_root>`, (b) `--skill-base <first_officer_base>/..` (verifying `..` is cleaned), (c) `--skill-base <ensign_dir>`, (d) `SPACEDOCK_REPO_ROOT` fallback with flag omitted, and (e) `--skill-base` overriding a different `SPACEDOCK_REPO_ROOT`. Assert exact `prompt` and `## First action` strings, `filepath.IsAbs` + no `..` + `os.Stat`-regular for all 3 paths, and zero `paseoBannedTokens`. *Falsifying edit:* revert `build.go:786` or `:874` to relative names, omit `filepath.Abs`, or ignore flag precedence over `SPACEDOCK_REPO_ROOT`.
  2. **Pre-stamp fail-closed & mode preservation (`internal/dispatch/build_paseo_host_test.go`, deterministic, <1s):** Run `dispatch build --host paseo --stamp` with (a) missing base + scrubbed `SPACEDOCK_REPO_ROOT`, (b) explicit `--skill-base=""` with valid `SPACEDOCK_REPO_ROOT`, and (c) base containing `SKILL.md` + `references/ensign-shared-core.md` but missing `references/paseo-ensign-runtime.md`. Assert exit `1`, stderr diagnostic, empty dispatch dir, unchanged entity bytes + state `HEAD`, and no `.worktrees/` created; assert `--bare-mode` still exits `2` and `--advance` still exits `0` without `--skill-base`. *Falsifying edit:* drop `references/paseo-ensign-runtime.md` from `paseoEnsignSkillFiles`, fall back to `SPACEDOCK_REPO_ROOT` on explicit empty `--skill-base`, or move `resolvePaseoEnsignSkillDir` after `runStamp`.
  3. **Split-root integration & non-Paseo regression (`go test ./...` and `go test ./... -race`, deterministic, ~5s):** `skills/integration/dispatch_test.go` passes `--skill-base repoRoot(t)` and `os.Stat`s all 3 paths from the built Paseo assignment; `internal/hostneutrality` and Claude/Codex/Pi golden suites stay green. *Falsifying edit:* alter non-Paseo prompt strings or read `~/.claude` inside `internal/dispatch`.
  4. **Live skill-less Paseo worker canonical report (`internal/ensigncycle/paseo_live_smoke_test.go`, `-tags live`, ~2–4m, 1 live worker turn):** In `TestLivePaseoNoHostSkillsCanonicalReport`, launch an isolated Paseo daemon, build a `--host paseo --skill-base <livePluginDir> --stamp` assignment, spawn ONE worker via `paseoRunArgs` with `--env CODEX_HOME=<auth-only-dir>` (no Spacedock plugin/skills installed), wait for idle, and assert `spacedock status --read <entity> --stage implementation --checklist --json` exits `0` with all items `DONE:`, non-empty evidence, and non-empty `### Summary` on the first turn. Re-run `TestLivePaseoDispatchSmoke` (whose `paseoLiveEnv` scrubs `SPACEDOCK_REPO_ROOT`) to prove the FO itself passes `--skill-base "{first_officer_base}/.."`. *Falsifying edit:* strip absolute skill paths from the emitted prompt, or omit `--skill-base "{first_officer_base}/.."` from `paseo-fo-dispatch.md`.

- **Validation posture:** Deterministic Go unit + integration tests (`go test ./...` and `go test ./... -race`) gate every PR; the `-tags live` Paseo tests validate AC-2 once during validation (zero manual repair allowed).

### Feedback Cycles

1. 2026-12-04, ideation, revise (first officer under CL's conn for the 0.29.0-pre1 tasks). Scope out of proportion (+469, five-level search over host plugin caches). Direction: the first officer passes the skill base it loaded its own skills from; the build writes absolute paths under it and fails closed before any stamp when the base is missing or incomplete. Keep the three-file check and pre-stamp ordering; drop host-cache probing unless the simple path cannot work. Target well under +150.

## Stage Report: ideation

- DONE: How `dispatch build` can know the ensign skill's absolute location on each install shape (Homebrew, source build, --plugin-dir, Claude/Codex/Pi plugin caches), with the chosen source and what the build does when none resolves.
  Specified the 5-tier resolution table (`--plugin-dir` > `SPACEDOCK_PLUGIN_DIR`/`SPACEDOCK_REPO_ROOT` + front-door propagation > launcher-adjacent checkout > Spacedock `gitRoot` checkout > zero-subprocess Pi/Claude/Codex caches in active-runtime-first order) with 3-file validation (`SKILL.md`, `references/ensign-shared-core.md`, `references/paseo-ensign-runtime.md`) and pre-stamp fail-closed exit 1 when unresolved.
- DONE: Before/after wording for the Paseo first-action line and prompt pointer (build.go:786, :874), and a decision on whether Codex and Pi dispatch need the same.
  Recorded exact before/after code/text for `build.go:782-789`, `build.go:872-875`, `skills/ensign/references/ensign-shared-core.md:112-115`, and `docs/site/reference/command-reference.md:65-69`, plus the decision to leave `--host codex`, `--host pi`, and `--host claude` byte-identical.
- DONE: A test plan for AC-1 and AC-2 with falsifying edits, and a net LOC estimate.
  Recorded AC-1/AC-2/AC-3 verification and falsifying edits across offline unit/integration suites and live isolated-home Paseo validation, with net LOC estimate `+469` (`+514 / -45`, tolerance `+350` to `+620`) across `14` files (`11` to `16`).

### Summary

Completed ideation for resolving and writing verified absolute `ensign` skill file paths in `spacedock dispatch build --host paseo` across all six install shapes, keeping host-cache lookup in `internal/cli` to preserve `internal/dispatch` host neutrality and failing closed before `--stamp` when no complete 3-file skill directory resolves. Confirmed empirically on disk that Homebrew ships a bare binary without skills, Claude's `installed_plugins.json` v2 records `installPath`, older Pi/Codex caches can lack `paseo-ensign-runtime.md`, and today's `/private/tmp/sd-main/spacedock` emits relative skill names only. Decided against embedding prose or changing `--host codex`/`--host pi`, documented exact before/after wording and user docs diff, and defined the deterministic + live test plan with falsifying edits and net LOC budget.

## Stage Report: ideation (cycle 2)

- DONE: A design where the first officer supplies the skill base it loaded its own skills from (a dispatch build flag or an existing env), the build writes absolute paths and fails closed before any stamp when the base is missing or incomplete; show how a Claude, Codex and Pi first officer each learns its own base.
  Revised `## Proposed approach` around `--skill-base DIR` (passed by the FO as `"{first_officer_base}/.."`, with `SPACEDOCK_REPO_ROOT` fallback), 3-file `isFile` check (`SKILL.md`, `references/ensign-shared-core.md`, `references/paseo-ensign-runtime.md`) before `runStamp`, and documented the verified loader paths for Claude (`Base directory for this skill:`), Codex (`<skill><path>...</path>`), and Pi (`<available_skills>` `<location>` on `pi >= 0.83`).
- DONE: Before/after wording for build.go:786 and :874 and the first-officer dispatch reference that passes the base, with host-cache probing dropped unless shown necessary.
  Recorded exact before/after diffs for `internal/dispatch/build.go:782-789`, `build.go:872-875`, `skills/first-officer/references/paseo-fo-dispatch.md:23,151`, `skills/first-officer/SKILL.md:43`, `skills/ensign/references/ensign-shared-core.md:112-115`, and `docs/site/reference/command-reference.md:65-69`, with host-cache probing and front-door env propagation dropped.
- DONE: Rewritten ACs, test plan and a net LOC estimate well under +150.
  Rewrote `## Acceptance criteria` (AC-1, AC-2, AC-3), `## Test plan` (4 existing test owners, zero new test files, distinct falsifying edits), and `## Expected surface and tolerance` to net `+119` (`+137 / -18`, tolerance `+80` to `+145`) across `10` files (`+45` net production Go across `2` files).

### Summary

Revised ideation in place around the simpler FO-supplied `--skill-base` contract: each Claude, Codex, Pi, or generic FO already retains `{first_officer_base}` from its host skill loader and passes `--skill-base "{first_officer_base}/.."` (with `SPACEDOCK_REPO_ROOT` fallback for scripts/dev), while `dispatch build --host paseo` validates all three ensign skill files before `--stamp`, writes clean absolute paths, and fails closed with exit `1` on any missing or incomplete base. Dropped all host-cache probing and front-door env propagation, cutting the expected surface from `+469` across 14 files to net `+119` (`+45` production Go) across 10 files.
