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
---

A worker dispatched through Paseo can load the ensign skill on any host, because its assignment names where the skill files are. Its stage report then has the canonical format on the first try.

## Problem

Field report (2026-12-04, from a Pi first officer dispatching through Paseo on another host, split-root dev workflow dispatched through Paseo): the assignment's first instruction says to load the Spacedock `ensign` skill "using your host's skill loader or by reading those files directly", but it never says where the files are. On that host the Codex runtime had no ensign skill installed (see the companion task `codex-install-places-spacedock-skills`), so every Codex worker improvised the Stage Report: `- DONE (AC-1): …`, merged `## Acceptance criteria and test plan` headings, `- AC-1 (offline): …`. The gate's structural reads (`- DONE: <text>` plus an indented evidence line; `**AC-N — …**` under `## Acceptance criteria`) refused them, costing a format-repair round on three tasks. After the first officer added the skill's absolute path and the Stage Report Protocol to every dispatch's scope notes, reports were canonical on the first try.

The same gap showed here: every Paseo dispatch from this seat on 2026-12-04 carried a hand-written note naming `skills/ensign/` because the assignment does not.

On `main` (`519b4d93a`):
- `internal/dispatch/build.go:786` (Paseo dispatch-file first action) and `:874` (the Paseo prompt pointer) name the skill and its references by relative name only.

## Proposed approach

### 1. Chosen strategy: resolve verified absolute ensign skill paths at `dispatch build --host paseo` time

On fresh Paseo dispatches (`host == "paseo" && !advance && !bareMode`), `spacedock dispatch build` resolves the directory holding the Spacedock `ensign` skill, verifies that all three required files exist on disk as regular files, and writes their exact absolute paths into both the prompt pointer and the dispatch-file `## First action` block:

- `<ensign_skill_dir>/SKILL.md`
- `<ensign_skill_dir>/references/ensign-shared-core.md`
- `<ensign_skill_dir>/references/paseo-ensign-runtime.md`

**Why validate all three files (not just `SKILL.md` or `plugin.json`):** Empirically verified on 2026-12-04 on this host that older plugin caches (`~/.pi/agent/git/github.com/spacedock-dev/spacedock` and `~/.codex/plugins/cache/spacedock-local/spacedock/0.28.0-pre0`) contain `SKILL.md` and `references/ensign-shared-core.md` but lack `references/paseo-ensign-runtime.md`, while `~/.claude/plugins/cache/spacedock-edge/spacedock/0.29.0-pre1` has all three. Requiring all three files guarantees AC-1 ("and those paths exist") and automatically skips stale pre-Paseo caches.

**Why resolve paths rather than embedding Stage Report prose or `go:embed`-ing skills:**
- *Serves:* AC-1, AC-2, AC-3.
- *Simplest alternatives considered:*
  1. **Embed only the Stage Report Protocol text in `build.go`:** Insufficient — Stage Report syntax is only the symptom caught by the gate parser; `ensign-shared-core.md` and `paseo-ensign-runtime.md` also carry frontmatter immutability, split-root path-scoped commit + rebase-conflict halt rules, `GIT_SSH_COMMAND='ssh -o BatchMode=yes'`, proof-by-exercising discipline, and Paseo blocker/idle handling. Duplicating prose in Go also drifts from `skills/ensign/` and fails AC-1.
  2. **`go:embed` the skill files into the binary (and inline or materialize to `/tmp`):** Insufficient — Spacedock intentionally decouples binary and plugin versions so `--plugin-dir` edits and `spacedock update` plugin refreshes take effect without rebuilding Go; inlining ~14 KiB of markdown also bloats every dispatch file.
  3. **Shell `claude plugin list --json` / `codex plugin list`:** Insufficient — adds subprocess overhead on every dispatch build and fails whenever another host's CLI is absent from `PATH` or blocked in a sandbox. Direct filesystem reads over the known cache files are zero-subprocess, deterministic, and hermetic under `t.TempDir()`.

### 2. Resolution across every install shape (precedence order)

Resolution is split cleanly across the existing `internal/cli` -> `internal/dispatch` boundary so `internal/dispatch` stays 100% host-neutral (zero `".claude"` string literals and zero `os.UserHomeDir` calls, keeping `internal/hostneutrality/host_neutrality_test.go` green). `internal/dispatch` handles explicit overrides and launcher-adjacent lookup, then invokes a `SkillDirResolver func(workflowDir string) string` callback injected by `internal/cli` (mirroring `claudeteam.TeamStateProbe` and `workflowLauncher`).

Every resolved path is canonicalized with `filepath.Abs` + `filepath.Clean` before validation.

| Priority | Install shape / source | Exact lookup | Behavior on miss / invalid |
|---|---|---|---|
| 1 | Explicit `--plugin-dir DIR` on `dispatch build` | `<abs DIR>/skills/ensign` (or `<abs DIR>` if it directly contains the 3 files) | **Fail closed immediately** (do not silently fall through to a stale cache). |
| 2 | Explicit env `SPACEDOCK_PLUGIN_DIR`, then `SPACEDOCK_REPO_ROOT` | `<abs val>/skills/ensign` (or `<abs val>`) | **Fail closed immediately** when explicitly set to an invalid path. Front-door `--plugin-dir` launches (`spacedock claude\|codex\|pi --plugin-dir DIR`) export `SPACEDOCK_PLUGIN_DIR=<abs DIR>` and forward `--env-pass SPACEDOCK_PLUGIN_DIR` under safehouse only when `--plugin-dir` is given. |
| 3 | Source build adjacent to the resolved launcher binary | `<filepath.Dir(workflowLauncher)>/skills/ensign` (`resolvedDispatchLauncher` already follows symlinks via `filepath.EvalSymlinks`) | Fall through (e.g., Homebrew Caskroom, `install.sh`, `go install`, or `/tmp/sd-main/spacedock` have no adjacent `skills/`). |
| 4 | Source checkout containing the workflow (dogfooding / standalone binary in repo) | `<status.FindGitRoot(workflowDir)>/skills/ensign`, only when `<gitRoot>/.claude-plugin/plugin.json` parses with `"name": "spacedock"` | Fall through (all non-Spacedock user repos miss immediately on one `os.Stat`). |
| 5 | Host plugin caches (**Homebrew**, `install.sh`, `go install`, bare binaries) | Probe installed caches via pure filesystem reads, ordering the FO's own active host first (`runtimehost.Detect(env)` + preferring hosts whose explicit config env var `CLAUDE_CONFIG_DIR` / `CODEX_HOME` / `PI_CODING_AGENT_DIR` is set), then remaining hosts in deterministic order `claude`, `codex`, `pi`:<br>• **Pi cache:** read `$PI_CODING_AGENT_DIR/settings.json` (default `$HOME/.pi/agent/settings.json`) via existing `piSpacedockPackageStatus(agentDir, home)` and test each `packageRoots` entry in settings order for `<root>/skills/ensign`.<br>• **Claude cache:** read `$CLAUDE_CONFIG_DIR/plugins/installed_plugins.json` (default `$HOME/.claude/plugins/installed_plugins.json`), check `plugins[channelPluginID(effectiveDevBranch)]` then the sibling channel `plugins[spacedock@<otherChannel>]`, selecting the highest-version entry (reusing `compareVersion`) whose `<installPath>/skills/ensign` passes the 3-file check.<br>• **Codex cache:** check `$CODEX_HOME/plugins/cache/<marketplace>/spacedock/<latestVersion>/skills/ensign` (default `$HOME/.codex`) via existing `latestVersionDir`, trying `spacedock-local` (`--plugin-dir` dev install), then `channelMarketplace(effectiveDevBranch)`, then `otherChannelMarketplace(effectiveDevBranch)`. | Skip absent, unreadable, or incomplete (stale) caches and try the next candidate. |

**Why `--plugin-dir` + `SPACEDOCK_PLUGIN_DIR` propagation (Mechanism 2):**
- *Serves:* AC-1 (explicit `--plugin-dir` install shape and deterministic fixture override).
- *Simplest alternative considered:* Reading only `SPACEDOCK_REPO_ROOT` without front-door propagation. Insufficient because `spacedock claude --plugin-dir DIR` and `spacedock pi --plugin-dir DIR` do not export `SPACEDOCK_REPO_ROOT`, and exporting `SPACEDOCK_REPO_ROOT` from `runPi` would falsely trigger `doubleExtensionLoad` warnings in child `spacedock doctor --host pi` calls. Exporting a dedicated `SPACEDOCK_PLUGIN_DIR` only when `--plugin-dir` is passed avoids all side effects and leaves non-`--plugin-dir` safehouse argvs byte-identical.

### 3. Behavior when no ensign skill base resolves (fail closed, pre-stamp)

If none of Priorities 1–5 yields a directory containing all three required files, `dispatch build --host paseo` **fails closed** with exit code `1`, writes **no** dispatch artifact, and emits an actionable stderr diagnostic:

```text
error: cannot resolve the Spacedock ensign skill files (SKILL.md, references/ensign-shared-core.md, references/paseo-ensign-runtime.md); pass --plugin-dir DIR, set SPACEDOCK_PLUGIN_DIR or SPACEDOCK_REPO_ROOT, or install the plugin with `spacedock install --host claude|codex|pi`
```

**Ordering relative to `--stamp` and `--bare-mode` (Mechanism 3):**
- `--bare-mode` rejection on `host == "paseo"` (exit `2`) runs before skill resolution, preserving its existing usage-error contract.
- Skill resolution runs **before `runStamp`** (`internal/dispatch/build.go:130`, alongside `resolveDispatchDir`) so a missing skill base never stamps `started:`/`worktree:` frontmatter or creates an orphaned git worktree.
- `--advance` skips skill resolution because reused workers already hold their operating contract and `dispatchAdvancePointerPrompt` is host-uniform (`Advancing to next stage: ...`).
- *Serves:* AC-3 (and prevents partial state mutation under AC-1).
- *Simplest alternative considered:* Falling back to relative filenames with a stderr warning, or validating after `runStamp`. Insufficient because silent fallback reproduces the field incident's format-repair loops, and post-stamp validation leaves dirty entity/worktree state on failure.

### 4. Exact before/after wording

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
		skillMD, sharedCore, paseoRuntime := EnsignSkillFiles(ensignSkillDir)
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
		skillMD, sharedCore, paseoRuntime := EnsignSkillFiles(ensignSkillDir)
		return fmt.Sprintf(
			"Read the Spacedock ensign skill files (%s, %s, and %s); then Read %s and treat its content as your assignment.",
			skillMD, sharedCore, paseoRuntime, dispatchFilePath,
		)
	}
```

Note: `skills/ensign/SKILL.md:13` matches `references/paseo-ensign-runtime.md` as a substring and continues to match unchanged; none of `paseoBannedTokens` appear in either string.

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

For `--host paseo`, `spacedock dispatch build` resolves the absolute paths to the Spacedock `ensign` skill files (`SKILL.md`, `references/ensign-shared-core.md`, and `references/paseo-ensign-runtime.md`) from `--plugin-dir DIR`, `SPACEDOCK_PLUGIN_DIR` / `SPACEDOCK_REPO_ROOT`, a checkout adjacent to the binary or workflow repo, or installed Pi, Claude, or Codex plugin caches. If no complete skill directory resolves, the build exits nonzero without writing an assignment or stamping state.
```

### 5. Decision on Codex (`--host codex`) and Pi (`--host pi`) dispatch

**Neither `--host codex` nor `--host pi` needs this change; leave both byte-identical.**

- **Codex (`--host codex`):** Native Codex dispatch runs under `spacedock codex`, which gates launch on an installed Codex plugin (`runCodex` in `internal/cli/frontdoor.go:740-744`) and invokes `$spacedock:ensign; then Read ...` (`build.go:877`, pinned by `build_codex_host_test.go:62` and `codex_bootstrap_test.go`). Fixing broken Codex skill placement on `spacedock install --host codex` belongs to the companion task `codex-install-places-spacedock-skills`. Codex workers launched *through Paseo* (the field-report case) use `--host paseo`, not `--host codex`, so they already receive absolute paths from this task.
- **Pi (`--host pi`):** Native Pi dispatch emits structured spawn fields `"agent": "worker", "skill": "ensign"` (`build.go:693-702`) consumed directly by `pi-subagents`, and `runPi` (`internal/cli/pi.go:288,801,845`) already refuses launch unless the `ensign` skill is discoverable via `~/.pi/agent/settings.json` or `--plugin-dir` / `SPACEDOCK_REPO_ROOT`. Pi FOs dispatching workers *through Paseo* use `--host paseo` and resolve their Pi package cache via Priority 5 above.
- **Claude (`--host claude`):** Uses `Skill(skill="spacedock:ensign")` gated by `runClaude` and pinned byte-identical by `TestBuildClaudeHostGoldenByteIdentical`.

## Risk evidence

- **Field report (2026-12-04):** Pi FO dispatching Codex workers through Paseo on a host where only Pi had Spacedock skills installed; 3 consecutive tasks failed structural gate reads (`- DONE (AC-1):`, merged acceptance-criteria headings) until the FO manually pasted absolute skill paths into scope notes.
- **Baseline falsifier exercised (2026-12-04):** Ran `/private/tmp/sd-main/spacedock dispatch build --host paseo` against a throwaway `/tmp/paseo-assignment-names-ensign-skill-path-spike` workflow; stdout `prompt` emitted `"Load the Spacedock ensign skill (with references/ensign-shared-core.md and references/paseo-ensign-runtime.md); then Read ..."` and `## First action` emitted relative names only (confirming AC-1 fails on `main`).
- **On-disk install-shape verification (2026-12-04):**
  - Confirmed `/opt/homebrew/Caskroom/spacedock@next/0.29.0-pre0/` (and `.goreleaser.yaml` + `install.sh`) ships only `LICENSE`, `README.md`, and the bare `spacedock` binary — no bundled `skills/` directory.
  - Confirmed live `~/.claude/plugins/installed_plugins.json` v2 schema (`plugins["spacedock@spacedock-edge"][0].installPath` -> `/Users/clkao/.claude/plugins/cache/spacedock-edge/spacedock/0.29.0-pre1`, containing all 3 required files).
  - Confirmed stale caches (`~/.pi/agent/git/github.com/spacedock-dev/spacedock` and `~/.codex/plugins/cache/spacedock-local/spacedock/0.28.0-pre0`) contain `SKILL.md` and `references/ensign-shared-core.md` but lack `references/paseo-ensign-runtime.md`, proving 3-file validation is required to avoid emitting dead paths.
- **No additional code spike needed:** All underlying resolution primitives are already proven and tested in-tree (`piSpacedockPackageStatus` in `internal/cli/pi.go:1011`, `latestVersionDir`/`compareVersion` in `internal/cli/host_exec.go:238-291`, `resolvedDispatchLauncher` in `internal/cli/frontdoor.go:163`, `runtimehost.Detect` in `internal/runtimehost/runtimehost.go`, and `TestNoClaudeHomeReadsInGenericPackages` in `internal/hostneutrality/host_neutrality_test.go`).
- **Residual runtime risk:** Under restrictive worker sandboxes (e.g., `paseo-safehouse` or `codex` `workspace-write`), a worker must have read access to the resolved skill cache path (e.g. `~/.claude/plugins/cache/...` or `~/.pi/agent/git/...`). AC-2's live isolated-home Paseo dispatch exercises this path end-to-end.

## Out of scope

- Installing Spacedock skills on Codex or fixing `spacedock install --host codex` / `spacedock doctor` (companion task `codex-install-places-spacedock-skills`).
- Changing `--host claude`, `--host codex`, `--host pi`, or `--advance` prompts/envelopes.
- Bundling or `go:embed`-ing skill files into release archives or the Go binary.
- Changing the gate's structural Stage Report or acceptance-criteria readers.

## Expected surface and tolerance

Estimate net LOC change: +469, across 14 files.

- **Insertions / deletions breakdown:** `+514 / -45` (net `+469`).
  - Production Go (7 files: `internal/dispatch/skill_dir.go`, `internal/dispatch/dispatch.go`, `internal/dispatch/build.go`, `internal/cli/ensign_skill.go`, `internal/cli/cli.go`, `internal/cli/frontdoor.go`, `internal/cli/pi.go`): `+268 / -19` (net `+249`).
  - Skill & user docs (2 files: `skills/ensign/references/ensign-shared-core.md`, `docs/site/reference/command-reference.md`): `+6 / -1` (net `+5`).
  - Tests (5 files: `internal/dispatch/build_paseo_host_test.go`, `internal/dispatch/parity_harness_test.go`, `internal/cli/ensign_skill_test.go`, `skills/integration/dispatch_test.go`, `internal/ensigncycle/paseo_live_smoke_test.go`): `+240 / -25` (net `+215`).
- **Tolerance:** net `+350` to `+620` LOC across `11` to `16` files.
- **Observable semantic changes declared:**
  - *Command grammar:* `spacedock dispatch build` adds optional `--plugin-dir DIR` flag (also reads `SPACEDOCK_PLUGIN_DIR`, `SPACEDOCK_REPO_ROOT`).
  - *Runtime behavior:* Fresh `dispatch build --host paseo` resolves and writes absolute paths to `SKILL.md`, `references/ensign-shared-core.md`, and `references/paseo-ensign-runtime.md` in both `prompt` and `## First action`, and exits `1` (without writing a dispatch file or running `--stamp`) when no complete skill base resolves. `spacedock claude|codex|pi --plugin-dir DIR` exports `SPACEDOCK_PLUGIN_DIR=<abs DIR>` (and passes `--env-pass SPACEDOCK_PLUGIN_DIR` under safehouse) only when `--plugin-dir` is explicitly provided. `--host claude`, `--host codex`, `--host pi`, and `--advance` are unchanged.
  - *Stored formats & authority:* Unchanged (dispatch JSON `schema_version` remains `2`; entity frontmatter, gate records, and FO/ensign write-scope rules are unchanged).

## Acceptance criteria

Each AC names a property of the finished entity, not a stage action, and how it is verified.

**AC-1 - A Paseo assignment names absolute paths to the ensign skill files, and those paths exist.**
Verified by: deterministic `dispatch build --host paseo` fixtures covering all six install shapes (explicit `--plugin-dir`, `SPACEDOCK_PLUGIN_DIR`/`SPACEDOCK_REPO_ROOT` + front-door `--plugin-dir` propagation, adjacent source build, Spacedock repo checkout, and Homebrew/bare binary resolving Pi, Claude, and Codex caches including active-runtime-first precedence and skipping stale caches missing `paseo-ensign-runtime.md`): both `prompt` and the dispatch file's `## First action` carry exact absolute paths to `SKILL.md`, `references/ensign-shared-core.md`, and `references/paseo-ensign-runtime.md`, and `os.Stat` confirms every named path exists as a regular file on disk. Falsifier: `main` (`519b4d93a`) emits relative names only.

**AC-2 - A worker with no host skill loader writes a canonical stage report on the first try.**
Verified by: a live Paseo dispatch (`-tags live`) to a worker whose runtime runs in an isolated home with no Spacedock skills installed (while the FO's build resolves the skill base from `--plugin-dir` or a separate host cache): on the worker's first turn (0 format-repair rounds), `spacedock status --read <entity> --stage <stage> --checklist --json` exits `0` with all checklist items parsed (`DONE:`), non-empty evidence, and non-empty `### Summary`, and the gate structural read accepts the Stage Report without repair. Falsifier: reverting `firstActionBlock`/`dispatchPointerPrompt` to relative names leaves a skill-less worker guessing headings and bullet syntax (3/3 tasks rejected in the 2026-12-04 field report).

**AC-3 - `dispatch build --host paseo` fails closed when no complete ensign skill base resolves, without mutating state or writing an assignment artifact.**
Verified by: a deterministic `dispatch build --host paseo --stamp` fixture with scrubbed env, a bare launcher outside any checkout, a non-Spacedock workflow repo, and empty/stale host caches (including a cache missing only `paseo-ensign-runtime.md`): the command exits `1` with an actionable stderr message naming the missing files and remedies, creates zero dispatch artifacts, and leaves entity frontmatter (`started:`, `worktree:`) and `.worktrees/` untouched. Falsifier: falling back to relative names exits `0`, or running `runStamp` before skill resolution mutates the entity/worktree before exiting `1`.

## Test plan

- **Primary proof owners (existing + new):**
  1. `internal/dispatch/build_paseo_host_test.go` (existing owner for Paseo dispatch shape; updated + expanded for AC-1 and AC-3)
  2. `internal/cli/ensign_skill_test.go` (new unit suite owning all 6 install shapes, cache parsers, channel selection, active-runtime precedence, stale-cache skip, and front-door `SPACEDOCK_PLUGIN_DIR` propagation for AC-1 and AC-3)
  3. `skills/integration/dispatch_test.go` (existing split-root Paseo integration fixture; updated to verify emitted absolute paths exist on disk)
  4. `internal/hostneutrality/host_neutrality_test.go` (existing AST guard proving `internal/dispatch` adds no `".claude"` literal or `os.UserHomeDir` call)
  5. `internal/dispatch/build_codex_host_test.go`, `internal/dispatch/build_pi_host_test.go` (`TestBuildClaudeHostGoldenByteIdentical`, `TestBuildCodexHostIgnoresModelWithNote`, `TestBuildPiHostIgnoresModelWithNote`) (existing regression owners proving Claude/Codex/Pi outputs stay byte-identical)
  6. `internal/ensigncycle/paseo_live_smoke_test.go` (existing live Paseo harness; extended with a live no-host-skills worker test for AC-2)

- **Checks and distinct falsifying edits:**
  1. **Paseo prompt & first-action absolute-path shape (`internal/dispatch/build_paseo_host_test.go`, deterministic, <1s):** Run `dispatch build --host paseo` with a valid skill dir; assert exact before->after `prompt` and `## First action` strings, assert all 3 extracted paths are `filepath.IsAbs` and `os.Stat`-regular, and assert none of `paseoBannedTokens` appear. *Falsifying edit:* revert `build.go:786` or `:874` to emit relative names, or omit one of the 3 files.
  2. **Fail-closed & pre-stamp non-mutation (`internal/dispatch/build_paseo_host_test.go`, deterministic, <1s):** Run `dispatch build --host paseo --stamp` with (a) no resolvable skill dir, (b) an explicit `--plugin-dir` pointing at a dir missing `paseo-ensign-runtime.md`, and (c) an explicit invalid `SPACEDOCK_PLUGIN_DIR`. Assert exit `1`, diagnostic on stderr, empty dispatch dir, unchanged entity frontmatter, and no worktree created; also assert `--bare-mode` still exits `2` and `--advance` still exits `0` without needing a skill dir. *Falsifying edit:* fall back to relative names on unresolved dir, or move skill resolution after `runStamp`.
  3. **Install-shape resolution matrix (`internal/cli/ensign_skill_test.go`, deterministic, <1s):** Exercise `resolveCLIEnsignSkillDir` + `newDispatchCommand` across isolated `t.TempDir()` fixtures for: (a) explicit `--plugin-dir` beating caches, (b) `SPACEDOCK_PLUGIN_DIR` / `SPACEDOCK_REPO_ROOT` beating adjacent/caches, (c) front-door `runClaude`/`runCodex`/`runPi` `--plugin-dir` exporting `SPACEDOCK_PLUGIN_DIR` (and `--env-pass` under safehouse, omitted when `--plugin-dir` absent), (d) launcher-adjacent checkout, (e) Spacedock `gitRoot` checkout with bare launcher, (f) Homebrew/bare launcher resolving Pi `settings.json`, Claude `installed_plugins.json` (active channel before sibling), and Codex `plugins/cache/{spacedock-local, channel, sibling}/spacedock/<latestVersion>`, (g) active-runtime-first ordering (`PI_CODING_AGENT_DIR` / `CLAUDECODE` / `CODEX_THREAD_ID`), and (h) skipping a stale Pi/Codex cache missing `paseo-ensign-runtime.md` to pick a complete Claude cache. *Falsifying edit:* drop `paseo-ensign-runtime.md` from `ValidateEnsignSkillDir` (lets stale cache win), swap cache priority, or drop `SPACEDOCK_PLUGIN_DIR` export in `runClaude`/`runPi`.
  4. **Host-neutrality & non-Paseo regression (`go test ./internal/hostneutrality ./internal/dispatch ./internal/cli ./skills/integration`, deterministic, ~5s):** Existing AST + golden tests stay green. *Falsifying edit:* read `~/.claude` directly inside `internal/dispatch` (fails `TestNoClaudeHomeReadsInGenericPackages`), or alter `--host claude|codex|pi` prompt strings (fails host golden tests).
  5. **Live isolated-home no-host-skills Paseo dispatch (`internal/ensigncycle/paseo_live_smoke_test.go`, `-tags live`, ~2–4m, 1 live worker turn):** Start isolated Paseo daemon with an isolated worker `CODEX_HOME` containing auth only (NO `spacedock` marketplace/plugin installed), dispatch a single fresh Paseo worker using the verbatim `prompt` emitted by `spacedock dispatch build --host paseo` (resolving skills from the live plugin dir via `--plugin-dir` / isolated cache), wait for idle, and assert `spacedock status --read <entity> --stage implementation --checklist --json` exits `0` with valid `- DONE:` items + evidence + `### Summary` and `spacedock gate prepare` / structural Stage Report validation passes on the first try. *Falsifying edit:* strip the absolute skill paths from the emitted Paseo prompt (reverts worker to guessing format).

- **Validation posture:** Deterministic Go unit + integration tests (`go test ./...` and `go test ./... -race`) gate every PR; the live `-tags live` Paseo test validates AC-2 once during validation (no manual repair allowed).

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
