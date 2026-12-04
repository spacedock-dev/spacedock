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
        - id: gate:22txqb0p0m3mp38br43wz4wp:ideation
          stage: ideation
          attempts:
            - id: gate-attempt:22txqb0p0m3mp38br43wz4wp-ideation-1
              briefing:
                id: briefing:22txqb0p0m3mp38br43wz4wp:ideation:attempt-1:revision-1
                digest: sha256:d616b4767beee4ba764e94d483b5fdc2c06c0720ae8a1a47f487ace88b590ca1
                room-ref: '@review/ideation/briefing-1'
              resolution:
                type: Resolution
                id: resolution:spacedock:22txqb0p0m3mp38br43wz4wp:ideation:1
                briefing: briefing:22txqb0p0m3mp38br43wz4wp:ideation:attempt-1:revision-1
                by: person:captain
                at: "2026-12-04T22:52:46.885305Z"
                decision: revise
                reason: |-
                    Revise ideation for briefing:22txqb0p0m3mp38br43wz4wp:ideation:attempt-1:revision-1 (sha256:d616b4767beee4ba764e94d483b5fdc2c06c0720ae8a1a47f487ace88b590ca1). CL: "make the rule descriptive and self-probe. i think the user should be able to override, and it should be auto mode (when applicable by harness) when there's no sandbox, and bypass mode when it's in sandbox. that's what we do in the frontdoor. and we still need bypass permission explicitly on a vm without sandbox, if that's the intention."
                    Via: CL, direct chat with the first officer, 2026-12-04.
---

A first officer that dispatches through Paseo starts each worker with an unattended mode that its provider actually offers, or with no mode when the provider has none, so a Pi worker starts cleanly.

## Problem

Pi workers launched through Paseo are given `--mode bypassPermissions`, and Pi does not support any mode.

- Modes are per provider. Against Paseo `0.19.1` (2026-12-04), `list_providers` / `inspect_provider` reports:
  - `claude` and `safehouse-claude`: `bypassPermissions` (`colorTier: "dangerous"`, no `isUnattended` flag);
  - `codex` and `safehouse-codex`: `full-access` (`colorTier: "dangerous"`, no `isUnattended` flag);
  - `antigravity`: `full-access` (`colorTier: "dangerous"`, `isUnattended: true`);
  - `pi` and `safehouse-pi`: `modes: []` (no modes at all).
- Passing `--mode bypassPermissions` to `paseo run --provider pi/...` fails immediately with exit `1` and `AGENT_CREATE_FAILED` (`Invalid mode 'bypassPermissions' for provider 'pi'. Available modes: (none)`). Under today's Verb 2 + Recovery Matrix Row 8, the FO retries once (`a1` -> `a2`) with the same invalid flag, fails again, and stalls the entity.
- The binding passes `[--mode "$mode_id"]` to `paseo run` (`skills/first-officer/references/paseo-fo-dispatch.md:60`) without saying where `mode_id` comes from, that it depends on the provider, or to omit `--mode` when the provider has no modes. A first officer guesses the Claude value (`bypassPermissions`).
- The CLI listing `paseo provider ls --json` emits display labels (e.g. `"modes": "Plan Mode, Always Ask, Accept File Edits, Auto mode, Bypass"`) rather than mode IDs, while emitting `"modes": ""` and `"defaultMode": "default"` for `pi` and `safehouse-pi`.
- Verb 2 retains requested and returned `mode` (`paseo-fo-dispatch.md:70`), but nothing compares `inspect.Mode` against the requested `mode_id`, and `## Recovery Matrix` has no mode-mismatch row—so a worker whose mode was silently dropped or altered falls through to `paseo wait` (or Row 3 `AdoptRunning` on resume).

## Proposed approach

### 1. Pre-spawn provider mode selection

Before calling Verb 2 (`paseo run --no-wait`), resolve `mode_id` from the provider prefix `<provider_id>` of `--provider <provider_id>/<model>` (for example `pi`, `safehouse-pi`, `codex`, `safehouse-codex`, `claude`, `safehouse-claude`, `antigravity`):

1. **Structured provider metadata (preferred when Paseo MCP is available, or if CLI adds structured `modes[]`):** call `inspect_provider(provider="<provider_id>")` (or `list_providers`) and read `modes[]`:
   - If `modes` is empty (`[]`, e.g. `pi`, `safehouse-pi`): set `mode_id=""` and **omit `--mode`**.
   - Else if exactly one mode has `isUnattended == true` (e.g. `antigravity` -> `full-access`): use its `id`.
   - Else if exactly one mode has `colorTier == "dangerous"` (`claude`/`safehouse-claude` -> `bypassPermissions`; `codex`/`safehouse-codex` -> `full-access`): use its `id`.
   - Else (non-empty `modes` with 0 or >1 matches and no captain-specified mode): do not guess; stop and ask the captain.
2. **CLI-only fallback (when Paseo MCP tools are unavailable, as in CLI-only FOs and `TestLivePaseoDispatchSmoke`):** run `paseo provider ls --json` and look up `.provider == "<provider_id>"`:
   - If `.modes == ""` (empty string, as for `pi` and `safehouse-pi`): set `mode_id=""` and **omit `--mode`**.
   - If `.modes != ""`: use an explicit captain-supplied mode if given; otherwise map the known built-in provider family (`claude` / `safehouse-claude` -> `bypassPermissions`; `codex` / `safehouse-codex` / `antigravity` -> `full-access`). For any unknown provider with non-empty `.modes` and no MCP `inspect_provider`, do not guess `bypassPermissions`—stop and ask the captain.

### 2. Post-spawn `inspect.Mode` check and Recovery Matrix Row 9

Immediately after `paseo run --no-wait` exits `0`, verify `inspect.Mode` with a shipped runnable bash check in Verb 2 before entering Verb 3 (`paseo wait`):

- When `mode_id` is non-empty (`--mode "$mode_id"` was passed), run `paseo inspect "$agent_id" --json` and compare `.Mode` against `$mode_id`.
- When `mode_id` is empty (`--mode` was omitted because the provider has no modes), accept the daemon's default (`""`, `null`, or `"default"`—note `paseo provider ls --json` reports `defaultMode: "default"` for `pi` and `safehouse-pi`).
- If `[ -n "$mode_id" ] && [ "$actual_mode" != "$mode_id" ]`, exit `1` with `MODE_MISMATCH requested=$mode_id actual=${actual_mode:-<empty>}` and route directly to **Recovery Matrix Row 9 (`ModeMismatch`)** instead of entering `paseo wait`: archive the misconfigured worker (`paseo archive "$agent_id" --force --json`, obeying the Verb 5 cascade-archive guard so a later resume cannot adopt it via Row 3), stop this entity, and surface the mismatch (`requested_mode`, `inspect.Mode`, provider, `agentId`) to the captain with 0 retries.

### 3. Before/after wording for `skills/first-officer/references/paseo-fo-dispatch.md`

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
### Verb 2 — Spawn worker (`run --no-wait`)

First resolve `mode_id` from the provider prefix `<provider_id>` of `$provider_model` (`<provider_id>/<model>`):

- **With Paseo MCP (`inspect_provider` / `list_providers`):** read `modes[]` for `<provider_id>`. If `modes` is empty (`[]`, e.g. `pi`, `safehouse-pi`), leave `mode_id` empty and omit `--mode`. Otherwise pick the unique mode with `isUnattended == true`, else the unique mode with `colorTier == "dangerous"` (`claude`/`safehouse-claude` -> `bypassPermissions`, `codex`/`safehouse-codex`/`antigravity` -> `full-access`). If `modes` is non-empty with no unique match and no captain-supplied mode, stop and ask the captain.
- **CLI-only (`paseo provider ls --json`):** look up `.provider == "<provider_id>"`. If `.modes == ""`, leave `mode_id` empty and omit `--mode`. If `.modes != ""` (CLI returns display labels, not IDs), use a captain-supplied mode if given, else the documented unattended ID for known built-ins (`claude`/`safehouse-claude` -> `bypassPermissions`; `codex`/`safehouse-codex`/`antigravity` -> `full-access`); for any unknown provider with non-empty `.modes`, stop and ask the captain instead of guessing `bypassPermissions`.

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
  - `0`: **parse stdout only** (stderr prints `Using workspace <id>` on exit `0`). Retain `agentId`, `workspaceId`, `spacedock.worker=$name`, `spacedock.epoch=$epoch`, `cwd`, and requested/returned provider, model, thinking, and mode in session memory. CLI `--no-wait` leaves `notifyOnFinish=false`. Before entering Verb 3 (`paseo wait`), run the post-spawn mode check:

```bash
inspect_json="$(paseo inspect "$agent_id" --json)" || exit 1
actual_mode="$(printf '%s\n' "$inspect_json" | jq -r '.Mode // empty')"
if [ -n "$mode_id" ] && [ "$actual_mode" != "$mode_id" ]; then
  echo "MODE_MISMATCH requested=$mode_id actual=${actual_mode:-<empty>}" >&2
  exit 1
fi
```

    When `mode_id` is empty (`--mode` omitted for a modeless provider), skip equality failure so a daemon default (`""` or `"default"`) passes. If the check exits `1` (`MODE_MISMATCH`), do NOT enter Verb 3 `paseo wait`; route directly to `## Recovery Matrix` Row 9 (`ModeMismatch`).
  - `1`: `MISSING_PROVIDER`, `INVALID_OPTIONS`, `INVALID_THINKING_OPTION`, `WORKSPACE_NOT_FOUND`, `AGENT_CREATE_FAILED` — run `## Roster Reconciliation` for the current in-turn attempt `aK` (`spacedock.epoch={worker_base}-c{cycle}-a{K}`) to distinguish a lost create receipt (`aK` present in the inspect-filtered roster -> `## Recovery Matrix`) from a confirmed `spawn-error` (`aK` absent, even if an earlier attempt such as archived `a1` is present -> Row 8 directly before ordinary roster recovery).
```

#### Verb 5 `--force` note (`skills/first-officer/references/paseo-fo-dispatch.md:101`)

**Before:**
```markdown
Pass `--force` ONLY on explicit supersede of a running worker.
```

**After:**
```markdown
Pass `--force` ONLY on explicit supersede of a running worker or Recovery Matrix Row 9 (`ModeMismatch`).
```

#### Recovery Matrix (`skills/first-officer/references/paseo-fo-dispatch.md:145`)

**Before:**
```markdown
| 8 | `spawn-error` (`paseo run --no-wait` for current in-turn attempt `aK` exits `1` and Roster Reconciliation confirms no inspect-filtered row with `labels["spacedock.epoch"] == "{worker_base}-c{cycle}-a{K}"`, regardless of earlier attempts such as archived `a1`) | If `aK == a1`, retry ONCE in-turn as `a2` (`spacedock.epoch={worker_base}-c{cycle}-a2`, reusing workspace via Verb 1, omitting `--stamp`); if `aK == a2`, stop this entity & surface to captain (NO third create). |
```

**After:**
```markdown
| 8 | `spawn-error` (`paseo run --no-wait` for current in-turn attempt `aK` exits `1` and Roster Reconciliation confirms no inspect-filtered row with `labels["spacedock.epoch"] == "{worker_base}-c{cycle}-a{K}"`, regardless of earlier attempts such as archived `a1`) | If `aK == a1`, retry ONCE in-turn as `a2` (`spacedock.epoch={worker_base}-c{cycle}-a2`, reusing workspace via Verb 1, omitting `--stamp`); if `aK == a2`, stop this entity & surface to captain (NO third create). |
| 9 | `mode-mismatch` (post-spawn `paseo inspect` returns `Mode != requested mode_id` when `--mode` was requested) | `ModeMismatch`: do NOT enter Verb 3 `paseo wait`; archive the misconfigured worker (`paseo archive <id> --force --json`, obeying the Verb 5 cascade-archive guard), stop this entity, and surface requested vs actual `Mode`, provider, and `agentId` to the captain (0 retries). |
```

### 4. Concrete doc diff for `docs/runtime-live-ci.md`

No user-facing docs under `docs/site/` or `README.md` describe Paseo permission modes. Update `docs/runtime-live-ci.md` under `### Paseo live smoke` (STE-compliant):

```diff
--- a/docs/runtime-live-ci.md
+++ b/docs/runtime-live-ci.md
@@ -111,6 +111,12 @@ go test -tags live -count=1 -timeout 15m -run '^TestLivePaseo(Dispatch|Adoption)
 `TestLivePaseoAdoptionSmoke` stops the first officer mid-stage with `paseo stop`. Then it verifies that a fresh first officer adopts the live worker, advances state, and archives the worker.
 
 Override the binary, provider, first-officer provider, or thinking level with `SPACEDOCK_PASEO_BIN`, `SPACEDOCK_PASEO_LIVE_PROVIDER`, `SPACEDOCK_PASEO_LIVE_FO_PROVIDER`, and `SPACEDOCK_PASEO_LIVE_THINKING`.
+
+To test a Pi worker under a Codex first officer locally, set both provider variables:
+
+```bash
+SPACEDOCK_PASEO_LIVE_FO_PROVIDER=codex/<codex-model> SPACEDOCK_PASEO_LIVE_PROVIDER=pi/<pi-model> go test -tags live -count=1 -timeout 15m -run '^TestLivePaseoDispatchSmoke$' ./internal/ensigncycle -v
+```
 
 In CI, `.github/workflows/paseo-live-e2e.yml` runs `TestLivePaseoDispatchSmoke` under `CI-E2E-CODEX` with `CODEX_AUTH_JSON` or `OPENAI_API_KEY`. This job is optional (`continue-on-error: true`) and does not block merges.
```

### 5. Mechanism-to-value trace

| Mechanism | Value AC served | Simplest alternative considered | Why alternative is insufficient |
|---|---|---|---|
| Pre-spawn provider mode check (`inspect_provider` / `list_providers` + `paseo provider ls --json` fallback) | AC-1, AC-2 | Hardcode "omit `--mode` for `pi`" in Verb 2 | Breaks on `safehouse-pi` and any future modeless provider, and still leaves unknown providers guessing `bypassPermissions`. |
| Shipped runnable post-spawn mode check block in Verb 2 + Recovery Matrix Row 9 (`ModeMismatch`) | AC-3 | Prose-only note "compare `inspect.Mode` with request" | (1) Without Row 9, a live running worker with wrong `Mode` has no matrix decision and falls into Row 3 (`AdoptRunning` -> `paseo wait`); (2) prose-only instructions cannot be exercised deterministically under the Proof policy's no-prose-grep / instruction-file-read-quarantine rules, whereas a 5-line runnable block can be extracted and executed against stub `paseo` fixtures (same pattern as `skills/integration/survey_probe_test.go`). |
| Extending `TestLivePaseoDispatchSmoke` (remove spoon-fed `--mode full-access`, assert FO tool-log `paseo run` argv + `inspect.Mode`, isolate `PI_CODING_AGENT_DIR` + stage skills when `pi/*` is selected) | AC-1, AC-2 | Create a separate Pi-only Paseo live test and CI workflow | Duplicates the isolated-daemon harness against "One proof owner per failure mode"; `TestLivePaseoDispatchSmoke` already supports `SPACEDOCK_PASEO_LIVE_FO_PROVIDER` and `SPACEDOCK_PASEO_LIVE_PROVIDER`. |

## Risk evidence

Spike executed on 2026-12-04 against local Paseo `0.19.1` in a throwaway directory `/tmp/spike-paseo-dispatch-provider-permission-mode` (workspace `wks_3f1608c0b8197974`, label `spacedock.spike=pi-mode`, cleaned up and workspace archived afterward):

1. **Pi with `--mode bypassPermissions` (reproduces today's failure):**
   - Command: `paseo run --no-wait --workspace wks_3f1608c0b8197974 --provider pi/openai-codex/gpt-6-luna --mode bypassPermissions --title "spike-pi-with-mode" --label "spacedock.spike=pi-mode" --json "Reply with OK and stop."`
   - Outcome: **hard refusal (`exit 1`) before launching Pi**; stdout empty; `paseo ls --all --global --label "spacedock.spike=pi-mode" --json` returned `[]`.
   - Exact stderr:
     ```text
     Using workspace wks_3f1608c0b8197974
     {
       "error": {
         "code": "AGENT_CREATE_FAILED",
         "message": "Failed to create agent: Invalid mode 'bypassPermissions' for provider 'pi'. Available modes: (none)"
       }
     }
     ```
2. **Pi without `--mode`:**
   - Command: identical except `--mode` omitted.
   - Outcome: **passed Paseo's mode validation completely** (no `Invalid mode` error) and launched the `pi` RPC subprocess. On this workstation, the `pi` RPC process then exited `1` (`AGENT_CREATE_FAILED`) due to an unrelated pre-existing broken global extension in `~/.pi/agent/extensions/subspace-pi.ts`:
     ```text
     Failed to create agent: Pi RPC process exited with code 1 and signal null
     Error: Failed to load extension "/Users/clkao/.pi/agent/extensions/subspace-pi.ts": Failed to load extension: Cannot find module '/Users/clkao/git/spacedock-research/spacedock-subspace/plugins/subspace-pi/index.ts'
     ```
   - Passing `--env PI_CODING_AGENT_DIR=<temp-dir>` on `paseo run` did not override the shared daemon's `~/.pi/agent` discovery, confirming that `TestLivePaseoDispatchSmoke` must set an isolated `PI_CODING_AGENT_DIR` (mirroring `auth.json` + `models.json` without host extensions, plus staged skills) on the **isolated daemon's own environment** when `pi/*` is used.
   - Because the shared daemon's Pi RPC exited before creating an agent (`paseo ls` returned `[]`), a live `inspect.Mode` snapshot for a running Pi agent was not observed on this host; the isolated-daemon live test (`AC-1`) will capture it directly, and the post-spawn check guards equality with `[ -n "$mode_id" ]` so a `"default"` or empty `inspect.Mode` on a modeless provider never false-fails.
3. **Provider-metadata surface findings (`0.19.1`):**
   - MCP `list_providers` / `inspect_provider`: `isUnattended: true` is set ONLY on `antigravity` (`full-access`); `claude`, `safehouse-claude`, `codex`, and `safehouse-codex` omit `isUnattended` and mark their unattended mode with `colorTier: "dangerous"` (`bypassPermissions` for Claude, `full-access` for Codex); `pi` and `safehouse-pi` return `modes: []`.
   - CLI `paseo provider ls --json`: emits `"modes"` as comma-separated display labels (`"Plan Mode, ..., Bypass"`, `"Default Permissions, Auto-review, Full Access"`) rather than mode IDs, and emits `"modes": ""` + `"defaultMode": "default"` for `pi` and `safehouse-pi`.

## Out of scope

Pi's own permission model; non-Paseo Pi dispatch (`--host pi`); which mode a Claude or Codex worker should use beyond "the provider's unattended mode"; adding a Pi installation or second job to `.github/workflows/paseo-live-e2e.yml`; fixing unrelated host-global `~/.pi/agent/extensions/`.

## Expected surface and tolerance

Estimate net LOC change: +190, across 6 files (approx. +209 insertions, -19 deletions).

| File | Est. insertions | Est. deletions | Net LOC | Purpose |
|---|---:|---:|---:|---|
| `skills/first-officer/references/paseo-fo-dispatch.md` | +28 | -5 | +23 | Pre-spawn mode-selection rule, runnable post-spawn mode check in Verb 2, Verb 5 `--force` note, Recovery Matrix Row 9 |
| `skills/integration/paseo_mode_check_test.go` | +95 | 0 | +95 | Deterministic fixture executing the shipped post-spawn check block from `paseo-fo-dispatch.md` (`survey_probe_test.go` pattern) |
| `internal/ensigncycle/paseo_live_smoke_test.go` | +35 | -5 | +30 | Remove spoon-fed `--mode full-access` from `foPrompt`; assert FO tool-log `paseo run` argv and `wi.Mode` for Pi vs Codex/Claude |
| `internal/ensigncycle/paseo_live_helpers_test.go` | +28 | -4 | +24 | Isolated `PI_CODING_AGENT_DIR` (auth + `models.json` + staged skills) and `pi` precondition wiring when `pi/*` is selected |
| `internal/ensigncycle/paseo_live_controls_test.go` | +17 | -4 | +13 | Provider-aware `paseoRunArgs` + `paseoLiveEnv` `piHome` wiring + offline unit cases in `TestPaseoLiveConfigEnvAndRunArgs` / `TestPaseoRunJSONAndPreconditions` |
| `docs/runtime-live-ci.md` | +6 | -1 | +5 | Local Pi-under-Paseo smoke command example |

- **Tolerance:** net LOC within ±60 (+130 to +250 net LOC); at most +1 additional test helper file (max 7 files).
- **Declared observable semantic changes:**
  - *Paseo FO runtime dispatch:* Verb 2 selects `--mode` from the target provider's mode list (omitting `--mode` when empty), verifies `inspect.Mode` whenever `--mode` was requested, and routes a mismatch to Recovery Matrix Row 9 (`ModeMismatch`: `--force` archive + stop entity for captain, 0 retries) instead of entering `paseo wait`.
- **Protected unchanged boundaries:** No changes to `spacedock` CLI grammar, `spacedock dispatch build --host paseo` JSON schema/envelope, entity YAML frontmatter or stored state formats, zero-sidecar/zero-entity-body-worker-write invariant, non-Paseo host adapters, or `paseo-ensign-runtime.md`.

## Acceptance criteria

Each AC names a property of the finished entity, not a stage action, and how it is verified.

**AC-1 (VALUE) - A Pi worker dispatched through Paseo starts with no `--mode`, and the dispatch reaches a valid stage report.**
Verified by: targeted local live run of `TestLivePaseoDispatchSmoke` with `SPACEDOCK_PASEO_LIVE_FO_PROVIDER=codex/<codex.exec>` and `SPACEDOCK_PASEO_LIVE_PROVIDER=pi/<pi-model>` (against an isolated Paseo daemon with isolated `PI_CODING_AGENT_DIR`): the FO's recorded `paseo run` tool-call argv in `paseo logs <foID> --filter tools --json` contains no `--mode`, the worker commits `receipt.txt` and `## Stage Report: implementation`, and archives cleanly. Falsifier: passing `--mode bypassPermissions` reproduces the spiked `AGENT_CREATE_FAILED: Invalid mode 'bypassPermissions' for provider 'pi'. Available modes: (none)` refusal and fails the argv assertion.

**AC-2 (VALUE) - A Claude or Codex worker still gets its provider's unattended mode.**
Verified by: `TestLivePaseoDispatchSmoke` with default `codex/<codex.exec>` (and `--mode` no longer spoon-fed in `foPrompt`) records `--mode full-access` in the FO's `paseo run` tool-call argv and `inspect.Mode == "full-access"` on the spawned worker, plus unit cases in `TestPaseoLiveConfigEnvAndRunArgs` covering `codex/*` (`full-access`), `claude/*` (`bypassPermissions`), and `pi/*` (no `--mode`). Falsifier: omitting `--mode` for Codex or passing `bypassPermissions` fails the tool-log argv assertion, `inspect.Mode` equality, or `paseo run` itself.

**AC-3 - A worker whose returned mode differs from the requested one is not treated as a clean spawn.**
Verified by: `TestPaseoPostSpawnModeCheck` (`skills/integration/paseo_mode_check_test.go`), which extracts the shipped post-spawn check block from `skills/first-officer/references/paseo-fo-dispatch.md` and runs it against stub `paseo` fixtures: requested `full-access` with `inspect.Mode == "auto-review"` or empty/null `Mode` exits `1` with `MODE_MISMATCH` (routing to Recovery Matrix Row 9 instead of `paseo wait`); exact match exits `0`; omitted `mode_id=""` with `inspect.Mode == "default"` or `""` exits `0`. Falsifier: removing the `[ "$actual_mode" != "$mode_id" ]` check, changing `.Mode` to `.mode`, or dropping the `[ -n "$mode_id" ]` guard flips the corresponding fixture case red.

## Test plan

**Primary proof owners** (reusing existing owners per "One proof owner per failure mode"):

| AC | Primary proof owner | Type | Distinct falsifying edit | Estimated cost / complexity |
|---|---|---|---|---|
| AC-1 | `TestLivePaseoDispatchSmoke` (`internal/ensigncycle/paseo_live_smoke_test.go`) with `SPACEDOCK_PASEO_LIVE_FO_PROVIDER=codex/<codex.exec> SPACEDOCK_PASEO_LIVE_PROVIDER=pi/<pi-model>` | Live local (isolated Paseo daemon + isolated `PI_CODING_AGENT_DIR`) | Inject `--mode bypassPermissions` into the FO's `paseo run` call for `pi/*` -> `AGENT_CREATE_FAILED` + argv check fails | 1 FO + 1 Pi worker (~2–4 min, ~10–30k tokens); local validation only (see CI note below) |
| AC-2 | `TestLivePaseoDispatchSmoke` (`internal/ensigncycle/paseo_live_smoke_test.go`) default `codex/<codex.exec>` + `TestPaseoLiveConfigEnvAndRunArgs` (`internal/ensigncycle/paseo_live_controls_test.go`) | Live local & CI (`paseo-live-e2e.yml`) + deterministic unit | Drop `--mode` derivation for `codex/*` (or pass `bypassPermissions`) -> FO argv check and `wi.Mode == "full-access"` fail; `paseoRunArgs` table fails | 1 FO + 1 Codex worker (~2–4 min, ~10–30k tokens); unit <1s |
| AC-3 | `TestPaseoPostSpawnModeCheck` (`skills/integration/paseo_mode_check_test.go`, `survey_probe_test.go` extraction shape) | Deterministic fixture (`go test ./...`) | Mutate `.Mode` to `.mode`, remove `!=` check, or drop `[ -n "$mode_id" ]` -> mismatch, silent-drop, or omitted-mode fixture fails | <1s, 0 tokens, runs in offline CI |
| Harness controls | `TestPaseoLiveConfigEnvAndRunArgs` & `TestPaseoRunJSONAndPreconditions` (`internal/ensigncycle/paseo_live_controls_test.go`) | Deterministic unit (`go test ./...`) | Leak `PI_CODING_AGENT_DIR` when unset or fail to pass isolated `piHome` when `pi/*` is selected -> env/precondition table fails | <1s, 0 tokens |

**Why extend `TestLivePaseoDispatchSmoke` instead of adding a new Pi lane:**
- `TestLivePaseoDispatchSmoke` already owns isolated-daemon FO -> worker Paseo dispatch and already reads `SPACEDOCK_PASEO_LIVE_FO_PROVIDER` and `SPACEDOCK_PASEO_LIVE_PROVIDER`.
- Removing the spoon-fed `--mode full-access` from `foPrompt` turns `TestLivePaseoDispatchSmoke` into a true behavioral proof of `paseo-fo-dispatch.md`'s mode-selection rule for BOTH Codex (default) and Pi (override).
- When `workerProvider` or `foProvider` starts with `pi/` or `safehouse-pi/`, `startIsolatedPaseoDaemon` mirrors `auth.json` and `models.json` into `<canonicalRoot>/pi-agent` (no host `extensions/`), stages `skills/` into `<canonicalRoot>/pi-agent/skills` so worktree-scoped Pi ensigns load `ensign` cleanly, and passes `PI_CODING_AGENT_DIR=<canonicalRoot>/pi-agent` to the isolated daemon's `Env`.

**CI availability disclosure:** `.github/workflows/paseo-live-e2e.yml` currently installs `@openai/codex` and `@getpaseo/cli` (not `pi`), so CI exercises AC-2 directly under `CI-E2E-CODEX` while AC-1 is proved by the targeted local live run during validation (requiring local `paseo`, `codex`, and `pi` with valid auth). Because the diff touches `skills/first-officer/references/paseo-fo-dispatch.md`, the `paseo-live` lane is required green per Proof policy (in addition to `go test ./...`, `go test ./... -race`, and `internal/contractlint`).

### Feedback Cycles

1. 2026-12-04, ideation, revise (CL, direct chat). Direction: a descriptive mode rule the first officer probes for itself, matching the front door (`internal/cli/frontdoor.go:461-479`, `:747-760`, `internal/cli/pi.go:323-326`): a sandboxed worker gets the provider's bypass mode; an unsandboxed worker gets the provider's auto mode where the harness has one; a provider with no modes gets no `--mode`; the captain or operator can override, including an explicit bypass on a VM without a sandbox. First-officer findings carried with it: drop AC-3 and Recovery Matrix Row 9 (no silent drop was observed); one selection path, not MCP plus CLI; Row 8 does not retry a deterministic `Invalid mode` refusal.

## Stage Report: ideation

- DONE: A spike that records what Paseo does today when a `pi` or `safehouse-pi` worker is started with `--mode bypassPermissions` (refusal with its exact error, or a silent drop shown by `inspect.Mode`), and the same spike without `--mode`.
  Ran both against Paseo `0.19.1` in throwaway `/tmp/spike-paseo-dispatch-provider-permission-mode` (label `spacedock.spike=pi-mode`, cleaned up); `--mode bypassPermissions` refused with `exit 1` / `AGENT_CREATE_FAILED: Invalid mode 'bypassPermissions' for provider 'pi'. Available modes: (none)`, while omitting `--mode` cleared mode validation and launched Pi RPC (blocked on host's broken `~/.pi/agent/extensions/subspace-pi.ts`).
- DONE: A concrete mode-selection rule from the provider's own mode list (Paseo `list_providers`/`inspect_provider` fields such as `isUnattended`), with before/after wording for `paseo-fo-dispatch.md` Verb 2 and the spawn check.
  Documented MCP (`modes==[]` -> omit, `isUnattended==true`, else `colorTier=="dangerous"`) + CLI (`paseo provider ls --json` `.modes==""` -> omit) rules, exact Verb 2 / Verb 5 / Recovery Matrix Row 9 (`ModeMismatch`) before/after wording, and a 5-line runnable post-spawn `inspect.Mode` check.
- DONE: A test plan naming the primary proof owner (`TestLivePaseoDispatchSmoke` or a new Pi lane) for AC-1 to AC-3, each with its falsifying edit and cost.
  Named `TestLivePaseoDispatchSmoke` (extended with argv/`inspect.Mode` assertions and isolated `PI_CODING_AGENT_DIR`, removing spoon-fed `--mode`) for AC-1/AC-2 and `TestPaseoPostSpawnModeCheck` (`skills/integration/paseo_mode_check_test.go`, `survey_probe_test.go` pattern) for AC-3, each with falsifier, cost, and CI availability disclosure.

### Summary

Completed ideation and live Paseo `0.19.1` spike for provider-aware permission modes. The spike proved Paseo rejects `--mode bypassPermissions` on `pi` with `AGENT_CREATE_FAILED` before spawning Pi, revealed that `isUnattended` is only set on `antigravity` while Claude/Codex use `colorTier: "dangerous"` and CLI `paseo provider ls --json` emits display labels rather than IDs, and surfaced the isolated `PI_CODING_AGENT_DIR` requirement for Pi live smoke runs. Updated the task body with the mode-selection rule, exact before/after wording for `paseo-fo-dispatch.md` (Verb 2, Verb 5, Recovery Matrix Row 9), `docs/runtime-live-ci.md` doc diff, net LOC estimate (+190 across 6 files), ACs, and test plan.
