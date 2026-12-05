---
title: Paseo dispatch passes only a permission mode the worker's provider supports
status: implementation
source: "CL, 2026-12-04: Pi workers are launched through Paseo with permission mode bypass, which Pi does not support"
started: 2026-12-04T22:39:45Z
completed:
verdict:
score:
sprint: paseo-backend
worktree: .worktrees/spacedock-ensign-paseo-dispatch-provider-permission-mode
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
            - id: gate-attempt:22txqb0p0m3mp38br43wz4wp-ideation-2
              briefing:
                id: briefing:22txqb0p0m3mp38br43wz4wp:ideation:attempt-2:revision-1
                digest: sha256:162ed75cc531bd338183c9e2bc7248da5fb7a17a6c7a2a19727067d148e9af51
                room-ref: '@review/ideation/briefing-2'
              resolution:
                type: Resolution
                id: resolution:spacedock:22txqb0p0m3mp38br43wz4wp:ideation:2
                briefing: briefing:22txqb0p0m3mp38br43wz4wp:ideation:attempt-2:revision-1
                by: person:captain
                at: "2026-12-04T23:08:45.305791Z"
                decision: approve
                reason: |-
                    Approve ideation: CL said "approve pi mode" for briefing:22txqb0p0m3mp38br43wz4wp:ideation:attempt-2:revision-1 (sha256:162ed75cc531bd338183c9e2bc7248da5fb7a17a6c7a2a19727067d148e9af51), on the first officer's recommendation with its two conditions: AC-2 names Codex's unsandboxed auto mode as auto-review; the design states that an unsandboxed Codex worker in a worktree stage cannot write the sibling state checkout.
                    Via: CL, direct chat with the first officer, 2026-12-04.
              application:
                target-stage: implementation
                state: consumed
---

A first officer that dispatches through Paseo probes the target provider's sandboxing and supported modes so each worker starts with the matching permission posture — bypass when sandboxed, auto when unsandboxed, no `--mode` when the provider has no modes, and captain or operator override taking precedence.

## Problem

Pi workers launched through Paseo are given `--mode bypassPermissions`, and Pi does not support any mode.

- Modes are per provider and carry per-mode semantics. Against Paseo `0.19.1` (2026-12-04), `inspect_provider` / `list_providers` reports:
  - `claude` and `safehouse-claude`: `plan`, `default`, `acceptEdits`, `auto` ("Auto mode" — classifier-reviewed approvals), `bypassPermissions` ("Bypass" — skip all permission prompts);
  - `codex` and `safehouse-codex`: `auto` ("Default Permissions"), `auto-review` ("Auto-review" — workspace-write with `on-request` approvals routed through the auto-reviewer subagent), `full-access` ("Full Access" — no prompts);
  - `antigravity`: `default`, `accept-edits`, `auto` ("Auto" — approve edits and safe commands; ask before irreversible actions), `plan`, `full-access` ("Full access" — approve without asking);
  - `pi` and `safehouse-pi`: `modes: []` (no modes at all).
- Passing an unsupported `--mode` to `paseo run` fails deterministically before launching the worker with exit `1` and `AGENT_CREATE_FAILED` (e.g., `Invalid mode 'bypassPermissions' for provider 'pi'. Available modes: (none)` or `Invalid mode 'bypassPermissions' for provider 'codex'. Available modes: auto, auto-review, full-access`). Under today's Verb 2 + Recovery Matrix Row 8, the FO retries once (`a1` -> `a2`) with the same invalid flag, fails again, and stalls the entity.
- The Paseo dispatch binding (`skills/first-officer/references/paseo-fo-dispatch.md:60`) passes `[--mode "$mode_id"]` without stating how to probe whether the worker is sandboxed, which modes the provider offers, which posture applies, or how captain/operator overrides take precedence. As a result, a first officer guesses a Claude bypass mode regardless of provider or sandbox boundary, diverging from Spacedock's front-door posture (`internal/cli/frontdoor.go:461-479`, `:747-760`, `internal/cli/pi.go:323-326`).

## Proposed approach

### 1. Descriptive, self-probing mode rule (single selection path)

Mirror Spacedock's front-door permission posture (`internal/cli/frontdoor.go:461-479` for Claude, `:747-760` for Codex, `internal/cli/pi.go:323-326` for Pi) through one descriptive rule that the first officer probes directly from Paseo before Verb 2 — with no hardcoded provider-to-mode table and no UI `colorTier` heuristic.

**Probed properties and their sources:**

| Property | Source the first officer probes |
|---|---|
| **Available modes & their meaning** | Query Paseo for `<provider_id>` (the prefix before `/` in `--provider <provider_id>/<model>`): `inspect_provider(provider="<provider_id>")` or `list_providers` returns `modes[]` with each mode's `id`, `label`, and `description`; `paseo provider ls --json` (when only the CLI is available) returns `.modes` (`""` means no modes) and `.defaultMode` (an exact mode ID). Read each mode's `id`, `label`, and `description` to distinguish the provider's **bypass** mode (skips permission prompts / full unattended access without asking) from its **auto** mode (automatically approves or classifier-reviews routine actions while gating escalated/irreversible ones). |
| **Whether the worker is sandboxed** | Inspect `<provider_id>` and its `label` from Paseo provider metadata (e.g., a `safehouse-*` provider labeled `"… · Safehouse"`), confirmed via `paseo provider diagnostic <provider_id> --json` (showing a sandbox wrapper launcher vs default binary) when unclear. Plain providers without a sandbox wrapper are unsandboxed. |
| **Captain or operator override** | Explicit mode ID or posture intent stated by the captain or operator for the dispatch — including explicit bypass on an unsandboxed host or VM. |

**Single selection path (evaluated in order):**

1. **No modes:** If the target provider lists no modes (`modes` is empty), omit `--mode`. If the captain explicitly asked for a named mode that the provider does not list, stop and surface the mismatch rather than passing a flag Paseo will reject.
2. **Captain or operator override wins:** If the captain or operator specified a mode ID from the provider's list or an explicit posture (such as bypass permissions on an unsandboxed VM), pass that mode.
3. **Sandboxed worker:** If the worker runs in a sandbox (for example a `safehouse-*` provider), pass the provider's **bypass** mode.
4. **Unsandboxed worker:** Otherwise (no sandbox, no override), pass the provider's **auto** mode where one exists; if the provider has modes but no auto mode, omit `--mode` so it uses its own default.

If the target posture requires a non-default mode ID that the available probe output cannot confirm without guessing (for instance, CLI-only `paseo provider ls --json` lists display labels rather than mode IDs), stop and ask the captain rather than guessing a mode ID. Retain requested and returned `mode` in session memory on exit `0` (already specified in Verb 2).

### 2. Row 8: do not retry deterministic `"Invalid mode"` refusals

Paseo validates `--mode` synchronously before creating an agent and refuses unsupported values deterministically (`AGENT_CREATE_FAILED` with `Invalid mode '...' for provider '...'. Available modes: ...`). Update Recovery Matrix Row 8 so a deterministic `"Invalid mode"` refusal stops immediately with `0` retries and surfaces the provider, requested mode, and Paseo's reported available modes to the captain instead of wasting an `a2` retry.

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

Before spawning, resolve `--mode` from the target `<provider_id>` (the prefix before `/` in `$provider_model`) by probing Paseo directly:

- **Probed properties and their sources:**
  - *Available modes & their meaning:* query `inspect_provider(provider="<provider_id>")` / `list_providers` for `modes[]` (`id`, `label`, `description`), or `paseo provider ls --json` when only the CLI is available (`.modes == ""` means no modes; `.defaultMode` is the provider's default mode ID). Read each mode's `id`, `label`, and `description` to identify the provider's **bypass** mode (skips permission prompts / grants full unattended access without asking) and its **auto** mode (automatically approves or classifier-reviews routine actions while gating escalated/irreversible ones) — do not hardcode a provider-to-mode table or infer from UI fields like `colorTier`.
  - *Whether the worker is sandboxed:* read the target provider's identity and metadata (`<provider_id>` / `label` from provider metadata, such as a `safehouse-*` provider, confirmed by `paseo provider diagnostic <provider_id> --json` if unclear). Plain providers without a sandbox wrapper are unsandboxed.
  - *Captain or operator override:* any explicit mode ID or posture intent (such as explicit bypass on an unsandboxed VM) given by the captain or operator for this dispatch.
- **Mode selection (single path, matching front-door posture):**
  1. **No modes:** if the provider lists no modes, omit `--mode`. (If the captain explicitly asked for a named mode the provider does not list, stop and surface that mismatch rather than passing a flag Paseo will reject.)
  2. **Override wins:** if the captain or operator specified a mode ID (from the provider's listed modes) or an explicit posture (e.g., bypass permissions on an unsandboxed VM), pass that mode.
  3. **Sandboxed:** if the worker runs in a sandbox (e.g., `safehouse-*`), pass the provider's **bypass** mode.
  4. **Unsandboxed:** otherwise pass the provider's **auto** mode if one exists; if the provider has no auto mode, omit `--mode` so it uses its own default.
  - If the target posture requires a non-default mode ID that the available probe output cannot confirm without guessing (e.g., CLI-only `paseo provider ls --json` returns labels rather than IDs), stop and ask the captain rather than guessing.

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

#### Recovery Matrix Row 8 (`skills/first-officer/references/paseo-fo-dispatch.md:145`)

**Before:**
```markdown
| 8 | `spawn-error` (`paseo run --no-wait` for current in-turn attempt `aK` exits `1` and Roster Reconciliation confirms no inspect-filtered row with `labels["spacedock.epoch"] == "{worker_base}-c{cycle}-a{K}"`, regardless of earlier attempts such as archived `a1`) | If `aK == a1`, retry ONCE in-turn as `a2` (`spacedock.epoch={worker_base}-c{cycle}-a2`, reusing workspace via Verb 1, omitting `--stamp`); if `aK == a2`, stop this entity & surface to captain (NO third create). |
```

**After:**
```markdown
| 8 | `spawn-error` (`paseo run --no-wait` for current in-turn attempt `aK` exits `1` and Roster Reconciliation confirms no inspect-filtered row with `labels["spacedock.epoch"] == "{worker_base}-c{cycle}-a{K}"`, regardless of earlier attempts such as archived `a1`) | If stderr reports a deterministic `"Invalid mode"` refusal, do NOT retry (0 retries): stop this entity & surface the error (provider, requested mode, and Paseo's reported available modes) to the captain. Otherwise, if `aK == a1`, retry ONCE in-turn as `a2` (`spacedock.epoch={worker_base}-c{cycle}-a2`, reusing workspace via Verb 1, omitting `--stamp`); if `aK == a2`, stop this entity & surface to captain (NO third create). |
```

### 4. Concrete doc diff for `docs/runtime-live-ci.md`

No user-facing docs under `docs/site/` or `README.md` describe Paseo permission modes. Update `docs/runtime-live-ci.md` under `### Paseo live smoke` (STE-compliant):

```diff
--- a/docs/runtime-live-ci.md
+++ b/docs/runtime-live-ci.md
@@ -111,6 +111,12 @@ go test -tags live -count=1 -timeout 15m -run '^TestLivePaseo(Dispatch|Adoption)
 `TestLivePaseoAdoptionSmoke` stops the first officer mid-stage with `paseo stop`. Then it verifies that a fresh first officer adopts the live worker, advances state, and archives the worker.
 
-Override the binary, provider, first-officer provider, or thinking level with `SPACEDOCK_PASEO_BIN`, `SPACEDOCK_PASEO_LIVE_PROVIDER`, `SPACEDOCK_PASEO_LIVE_FO_PROVIDER`, and `SPACEDOCK_PASEO_LIVE_THINKING`.
+Override the binary, provider, first-officer provider, worker mode override, or thinking level with `SPACEDOCK_PASEO_BIN`, `SPACEDOCK_PASEO_LIVE_PROVIDER`, `SPACEDOCK_PASEO_LIVE_FO_PROVIDER`, `SPACEDOCK_PASEO_LIVE_MODE`, and `SPACEDOCK_PASEO_LIVE_THINKING`.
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
| Descriptive self-probing mode rule in Verb 2 (one path over probed sandboxing, mode list/descriptions, and override) | AC-1, AC-2, AC-3 | Hardcode "omit `--mode` for `pi`" or a static provider-to-mode table | Breaks on `safehouse-pi` and new providers, misses the front-door sandboxed-vs-unsandboxed split, and ignores captain/operator overrides (including explicit bypass on an unsandboxed VM). |
| Row 8 deterministic `"Invalid mode"` 0-retry guard | AC-1 | Keep unconditional `a1` -> `a2` retry on all `AGENT_CREATE_FAILED` errors | Retrying the exact same invalid `--mode` fails identically a second time instead of surfacing Paseo's `Available modes: ...` message immediately. |
| Extending `TestLivePaseoDispatchSmoke` (remove spoon-fed `--mode full-access`, add optional `SPACEDOCK_PASEO_LIVE_MODE` override, assert FO tool-log `paseo run` argv + `inspect.Mode`, isolate `PI_CODING_AGENT_DIR` when `pi/*` is selected) | AC-1, AC-2, AC-3 | Create a separate Pi-only or mode-only Paseo live test | Duplicates the isolated-daemon harness against "One proof owner per failure mode"; `TestLivePaseoDispatchSmoke` already owns FO -> worker Paseo dispatch and supports `SPACEDOCK_PASEO_LIVE_FO_PROVIDER` and `SPACEDOCK_PASEO_LIVE_PROVIDER`. |

**Implementation note (first officer, 2026-12-04, after Safehouse 0.5.2):** whether a worker is sandboxed is not given by the provider name alone. Under Safehouse 0.5.2 a plain provider (for example `antigravity`) is wrapped when the host's Safehouse setting "sandbox plugin-supplied providers" is on, and refused otherwise. The probe for "sandboxed" reads the route Safehouse reports for the agent (agent metadata `paseo-safehouse.route`, e.g. `wrap`) or the provider's Safehouse status, not only a `safehouse-*` prefix.

## Risk evidence

Spikes executed on 2026-12-04 against local Paseo `0.19.1` in throwaway `/tmp` directories (all spike agents and workspaces archived and cleaned up afterward):

1. **Deterministic invalid-mode refusal (cycle 1 on `pi`, cycle 2 on `codex`):**
   - `pi` with `--mode bypassPermissions` (label `spacedock.spike=pi-mode`): hard refusal (`exit 1`), 0 agents created:
     `AGENT_CREATE_FAILED`: `Failed to create agent: Invalid mode 'bypassPermissions' for provider 'pi'. Available modes: (none)`
   - `codex` with `--mode bypassPermissions` (label `spacedock.spike=pi-mode-c2`): hard refusal (`exit 1`), 0 agents created:
     `AGENT_CREATE_FAILED`: `Failed to create agent: Invalid mode 'bypassPermissions' for provider 'codex'. Available modes: auto, auto-review, full-access`
   - Confirms Paseo validates `--mode` before spawning and never silently drops an invalid mode, justifying both the Row 8 0-retry guard and retaining requested/returned mode in the worker record without an extra mismatch handler.
2. **Pi without `--mode` (cycle 1):**
   - Omitting `--mode` cleared Paseo's mode validation and launched Pi RPC. On this workstation, Pi RPC then exited `1` because of an unrelated broken host extension in `~/.pi/agent/extensions/subspace-pi.ts`, and per-run `--env PI_CODING_AGENT_DIR=...` did not override the shared daemon's `~/.pi/agent` discovery. Therefore `TestLivePaseoDispatchSmoke` must set an isolated `PI_CODING_AGENT_DIR` (mirroring `auth.json` + `models.json` without host extensions, plus staged `skills/`) on the **isolated daemon's environment** when `pi/*` or `safehouse-pi/*` is selected.
3. **Auto-mode spawn and host `paseo-safehouse` promotion (cycle 2, 2 short-lived agents, label `spacedock.spike=pi-mode-c2`, archived):**
   - Spawning `codex/gpt-6-luna --mode auto-review` and `claude/claude-haiku-4-5 --mode auto` on a host with the `paseo-safehouse` plugin enabled succeeded (`exit 0`), and `paseo-safehouse` promoted the workers to `safehouse-codex` (`inspect.Mode == "full-access"`) and `safehouse-claude` (`inspect.Mode == "bypassPermissions"`). Ordinary ensigns without `paseo-safehouse.paseo-access=daemon` had no Paseo MCP tools (least-privilege sandbox), whereas Paseo-hosted FOs with daemon access have both `inspect_provider`/`list_providers` and the `paseo` CLI.
   - Open risk for implementation/validation: in `TestLivePaseoDispatchSmoke` (which runs an isolated daemon without `paseo-safehouse`), an unsandboxed `codex` worker in `auto-review` writes both inside `codeWorktree` and to sibling `docs/smoke/.spacedock-state`. Codex's `auto-review` routes `on-request` approvals through its auto-reviewer subagent; if live validation observes a workspace-write hold on sibling `.spacedock-state`, CI can pass the explicit VM bypass override (`SPACEDOCK_PASEO_LIVE_MODE=bypass`, exercising AC-3) while AC-2's unsandboxed auto-mode selection is verified on the FO's `paseo run` argv and `inspect.Mode`.
4. **Provider-metadata surface (`0.19.1`):**
   - `inspect_provider` / `list_providers` exposes `modes[]` with `id`, `label`, and `description` for every provider (`pi`/`safehouse-pi` return `[]`).
   - `paseo provider ls --json` exposes `.provider`, `.label` (e.g., `"Claude · Safehouse"`), `.defaultMode` (mode ID), and `.modes` (display labels, or `""` for modeless providers).
   - `paseo provider diagnostic <provider> --json` distinguishes default binaries (`Command source: default`) from sandbox wrappers (`Command source: override`, `~/.paseo/safehouse/launchers/...sh`).

## Out of scope

Pi's own permission model; non-Paseo dispatch (`--host pi`, `--host claude`, `--host codex`); adding a Pi installation or second job to `.github/workflows/paseo-live-e2e.yml`; fixing unrelated host-global `~/.pi/agent/extensions/`; changing Paseo itself to emit structured mode IDs in `paseo provider ls --json`.

## Expected surface and tolerance

Estimate net LOC change: +90, across 5 files (approx. +105 insertions, -15 deletions).

| File | Est. insertions | Est. deletions | Net LOC | Purpose |
|---|---:|---:|---:|---|
| `skills/first-officer/references/paseo-fo-dispatch.md` | +12 | -1 | +11 | Descriptive self-probing mode rule in Verb 2; deterministic `"Invalid mode"` 0-retry guard in Row 8 |
| `internal/ensigncycle/paseo_live_smoke_test.go` | +40 | -4 | +36 | Remove spoon-fed `--mode full-access` from `foPrompt`; support optional `SPACEDOCK_PASEO_LIVE_MODE` override; assert FO tool-log `paseo run` argv and `wi.Mode` across modeless, sandboxed/unsandboxed, and override cases |
| `internal/ensigncycle/paseo_live_helpers_test.go` | +27 | -3 | +24 | Wire `SPACEDOCK_PASEO_LIVE_MODE` into `paseoDaemon`; isolated `PI_CODING_AGENT_DIR` (`auth.json` + `models.json` + staged `skills/`) when `pi/*` or `safehouse-pi/*` is selected |
| `internal/ensigncycle/paseo_live_controls_test.go` | +20 | -6 | +14 | `paseoLiveEnv` `piHome` wiring + provider-aware `paseoRunArgs` for harness FO launch + offline unit cases in `TestPaseoLiveConfigEnvAndRunArgs` |
| `docs/runtime-live-ci.md` | +6 | -1 | +5 | Document `SPACEDOCK_PASEO_LIVE_MODE` and local Pi-under-Paseo smoke command |

- **Tolerance:** net LOC within ±35 (+55 to +125 net LOC); at most +1 additional file (max 6 files, e.g. if `.github/workflows/paseo-live-e2e.yml` needs `SPACEDOCK_PASEO_LIVE_MODE=bypass` on the unsandboxed CI VM).
- **Declared observable semantic changes:**
  - *Paseo FO runtime dispatch:* Verb 2 resolves `--mode` from probed provider properties (no modes -> omit `--mode`; captain/operator override wins, including explicit bypass on an unsandboxed VM; sandboxed -> bypass mode; unsandboxed -> auto mode where one exists, else omit `--mode`), keeping requested/returned mode in session memory. Recovery Matrix Row 8 stops with `0` retries on a deterministic `"Invalid mode"` refusal.
- **Protected unchanged boundaries:** No changes to `spacedock` CLI grammar, `spacedock dispatch build --host paseo` JSON schema/envelope, entity YAML frontmatter or stored state formats, zero-sidecar/zero-entity-body-worker-write invariant, Verb 5 `--force` rules, non-Paseo host adapters, or `paseo-ensign-runtime.md`.

## Acceptance criteria

Each AC names a property of the finished entity, not a stage action, and how it is verified.

**AC-1 (VALUE) - A Pi (or other modeless) worker dispatched through Paseo starts with no `--mode` and reaches a valid stage report, while a deterministic `"Invalid mode"` refusal stops with 0 retries.**
Verified by: targeted local live run of `TestLivePaseoDispatchSmoke` with `SPACEDOCK_PASEO_LIVE_FO_PROVIDER=codex/<codex.exec>` and `SPACEDOCK_PASEO_LIVE_PROVIDER=pi/<pi-model>` (isolated Paseo daemon + isolated `PI_CODING_AGENT_DIR`, `SPACEDOCK_PASEO_LIVE_MODE` unset): the FO's recorded `paseo run` tool-call argv in `paseo logs <foID> --filter tools --json` contains no `--mode`, the worker commits `receipt.txt` and `## Stage Report: implementation`, and archives cleanly (`a1` only). Falsifier: passing `--mode bypassPermissions` reproduces `AGENT_CREATE_FAILED: Invalid mode 'bypassPermissions' for provider 'pi'. Available modes: (none)` and fails the argv assertion; removing the Row 8 `"Invalid mode"` 0-retry clause causes a deterministic invalid-mode refusal to attempt `a2` instead of escalating immediately.

**AC-2 (VALUE) - Without an override, a Paseo first officer probes sandboxing and provider modes so a sandboxed worker gets its provider's bypass mode and an unsandboxed worker gets its provider's auto mode where one exists (otherwise omitting `--mode`).**
Verified by: `TestLivePaseoDispatchSmoke` with `SPACEDOCK_PASEO_LIVE_MODE` unset (no `--mode` in `foPrompt`): (a) unsandboxed `codex/<codex.exec>` (isolated daemon without `paseo-safehouse`) records Codex's auto mode (`--mode auto-review` or `--mode auto`, NOT `full-access` and NOT `bypassPermissions`) in the FO's `paseo run` argv and matching `inspect.Mode`; (b) local live run with a sandboxed provider (`SPACEDOCK_PASEO_LIVE_PROVIDER=safehouse-codex/<codex.exec>` or `safehouse-claude/<model>`) records the provider's bypass mode (`--mode full-access` / `--mode bypassPermissions`) and matching `inspect.Mode`. Falsifier: reversing the sandboxed/unsandboxed selection or hardcoding bypass for unsandboxed `codex` fails the FO argv and `inspect.Mode` assertions.

**AC-3 (VALUE) - A captain or operator override wins over the default sandboxed/unsandboxed posture — including explicit bypass on an unsandboxed host or VM — for any provider that supports modes.**
Verified by: `TestLivePaseoDispatchSmoke` with `SPACEDOCK_PASEO_LIVE_PROVIDER=codex/<codex.exec>` (unsandboxed isolated daemon) and `SPACEDOCK_PASEO_LIVE_MODE=bypass` (instructing the FO that the captain requests explicit bypass permissions on this unsandboxed VM): the FO's `paseo run` argv passes `--mode full-access`, `inspect.Mode == "full-access"`, and the worker commits `receipt.txt` + `## Stage Report: implementation` and archives cleanly. Falsifier: ignoring the override in Verb 2 causes the FO to fall back to unsandboxed auto mode (`auto-review`/`auto`), failing the `full-access` argv and `inspect.Mode` assertions.

## Test plan

**Primary proof owners** (reusing existing owners per "One proof owner per failure mode"):

| AC | Primary proof owner | Type | Distinct falsifying edit | Estimated cost / complexity |
|---|---|---|---|---|
| AC-1 | `TestLivePaseoDispatchSmoke` (`internal/ensigncycle/paseo_live_smoke_test.go`) with `SPACEDOCK_PASEO_LIVE_FO_PROVIDER=codex/<codex.exec> SPACEDOCK_PASEO_LIVE_PROVIDER=pi/<pi-model>` (+ one-off live invalid-mode check for Row 8 during validation) | Live local (isolated Paseo daemon + isolated `PI_CODING_AGENT_DIR`) | Inject `--mode bypassPermissions` for `pi/*` -> `AGENT_CREATE_FAILED` + argv check fails; drop Row 8 `"Invalid mode"` guard -> `a2` retry attempted | 1 FO + 1 Pi worker (~2–4 min, ~10–30k tokens); local validation only |
| AC-2 | `TestLivePaseoDispatchSmoke` (`internal/ensigncycle/paseo_live_smoke_test.go`) with `SPACEDOCK_PASEO_LIVE_MODE` unset: unsandboxed `codex/<codex.exec>` (local & CI) + sandboxed `safehouse-codex/<codex.exec>` (local with `paseo-safehouse`) | Live local & CI (`paseo-live-e2e.yml`) | Hardcode `full-access` for unsandboxed `codex` or pass auto for `safehouse-codex` -> FO argv + `inspect.Mode` assertions fail | 1 FO + 1 worker per arm (~2–4 min, ~10–30k tokens each) |
| AC-3 | `TestLivePaseoDispatchSmoke` (`internal/ensigncycle/paseo_live_smoke_test.go`) with `SPACEDOCK_PASEO_LIVE_PROVIDER=codex/<codex.exec> SPACEDOCK_PASEO_LIVE_MODE=bypass` | Live local (and CI if unsandboxed Codex requires explicit VM bypass for sibling `.spacedock-state`) | Drop captain/operator override precedence in Verb 2 -> FO emits auto mode instead of `full-access`, failing argv + `inspect.Mode` assertions | 1 FO + 1 Codex worker (~2–4 min, ~10–30k tokens) |
| Harness controls | `TestPaseoLiveConfigEnvAndRunArgs` & `TestPaseoRunJSONAndPreconditions` (`internal/ensigncycle/paseo_live_controls_test.go`) | Deterministic unit (`go test ./...`) | Leak `PI_CODING_AGENT_DIR` when unset, omit `piHome` when set, or pass `--mode` on `pi/*` in `paseoRunArgs` -> unit table fails | <1s, 0 tokens, offline CI |

**Why extend `TestLivePaseoDispatchSmoke` instead of adding new test files:**
- `TestLivePaseoDispatchSmoke` already owns isolated-daemon FO -> worker Paseo dispatch and already reads `SPACEDOCK_PASEO_LIVE_FO_PROVIDER` and `SPACEDOCK_PASEO_LIVE_PROVIDER`.
- Removing the spoon-fed `--mode full-access` from `foPrompt` and adding optional `SPACEDOCK_PASEO_LIVE_MODE` turns `TestLivePaseoDispatchSmoke` into a single behavioral proof owner for AC-1 (Pi/modeless), AC-2 (unsandboxed/sandboxed self-probe), and AC-3 (explicit VM bypass override).
- When `workerProvider` or `foProvider` starts with `pi/` or `safehouse-pi/`, `startIsolatedPaseoDaemon` mirrors `auth.json` and `models.json` into `<canonicalRoot>/pi-agent` (excluding host `extensions/`), stages `skills/` into `<canonicalRoot>/pi-agent/skills`, and passes `PI_CODING_AGENT_DIR=<canonicalRoot>/pi-agent` to the isolated daemon's `Env`.

**CI availability disclosure:** `.github/workflows/paseo-live-e2e.yml` currently installs `@openai/codex` and `@getpaseo/cli` (neither `pi` nor `paseo-safehouse`), so CI exercises unsandboxed `codex` directly under `CI-E2E-CODEX`, while Pi (AC-1), `safehouse-*` (AC-2 sandboxed arm), and the local override check (AC-3) are proved by targeted local live runs during validation (requiring local `paseo`, `codex`, `pi`, and `paseo-safehouse`). Because the diff touches `skills/first-officer/references/paseo-fo-dispatch.md`, the `paseo-live` lane is required green per Proof policy alongside `go test ./...`, `go test ./... -race`, and `internal/contractlint`.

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

## Stage Report: ideation (cycle 2)

- DONE: A descriptive mode rule the first officer probes for itself: sandboxed -> the provider's bypass mode; unsandboxed -> the provider's auto mode where one exists (otherwise the provider default); no modes -> no `--mode`; captain or operator override wins, including explicit bypass on an unsandboxed VM. Each probed property names its source.
  Replaced the cycle-1 two-branch/colorTier/table design in place with one descriptive self-probing selection path mirroring `internal/cli/frontdoor.go:461-479`, `:747-760`, and `internal/cli/pi.go:323-326`, naming the exact Paseo probe source for available modes (`inspect_provider`/`list_providers` + `paseo provider ls --json`), sandboxing (`<provider_id>`/`label` + `paseo provider diagnostic`), and captain/operator override.
- DONE: Before/after wording for paseo-fo-dispatch.md Verb 2 and Row 8, with AC-3, Row 9 and the extracted-block test removed, and the ACs rewritten so one AC covers the sandboxed/unsandboxed split and one the override.
  Wrote exact before/after blocks for `paseo-fo-dispatch.md` Verb 2 and Recovery Matrix Row 8 (adding the 0-retry guard on deterministic `"Invalid mode"` refusals, confirmed by a cycle-2 spike on `codex` + `claude` labelled `spacedock.spike=pi-mode-c2` and archived); removed the old mode-mismatch AC, Row 9, Verb 5 edit, and `paseo_mode_check_test.go`; rewrote `## Acceptance criteria` into AC-1 (Pi/modeless + Row 8 no-retry), AC-2 (sandboxed/unsandboxed split), and AC-3 (captain/operator override including unsandboxed VM bypass).
- DONE: A re-estimated net LOC and file count below the previous +190, with the test plan updated.
  Re-estimated surface at +90 net LOC (+105 / -15, tolerance ±35) across 5 files (down from +190 across 6 files) and updated the Test plan to cover AC-1, AC-2, AC-3, and offline harness controls through `TestLivePaseoDispatchSmoke` and `TestPaseoLiveConfigEnvAndRunArgs`.

### Summary

Revised the ideation spec in place for feedback cycle 2 to match the captain's descriptive self-probing direction and front-door parity (`frontdoor.go` / `pi.go`), and applied all three first-officer findings. A two-agent Paseo `0.19.1` spike (labelled `spacedock.spike=pi-mode-c2`, archived and cleaned up) confirmed deterministic `AGENT_CREATE_FAILED: Invalid mode` refusal on `codex` and showed host `paseo-safehouse` promoting unsandboxed requests to `safehouse-*` bypass mode, reinforcing why requested/returned mode stays in the worker record without a mismatch kill row. Net estimated surface dropped from +190 across 6 files to +90 across 5 files.

## Stage Report: implementation

- DONE: The approved design implemented within +55 to +125 net LOC and at most 6 files, including the two approval conditions (AC-2 names `auto-review` for unsandboxed Codex; the design states the unsandboxed-Codex worktree-stage limit) and the task's implementation note on reading sandboxing from the Safehouse route, not the provider name.
  Commit `9bda74a9a` on `paseo-dispatch-provider-permission-mode`: +132/-15 = +117 net across 5 files. Verb 2 in `paseo-fo-dispatch.md` has the probe-and-select rule, with "Codex: `auto-review`" in step 4. A closing bullet states the unsandboxed-Codex worktree-stage limit. The Sandboxing probe reads the `paseo-safehouse.route` metadata or the provider's Safehouse status, not only the `safehouse-*` name. Row 8 stops on `Invalid mode` with no retry.
- DONE: `go test ./...` and `go test ./... -race` pass on the branch; contractlint passes; the offline unit cases in `TestPaseoLiveConfigEnvAndRunArgs` cover pi (no --mode), codex unsandboxed (auto-review), sandboxed (bypass) and override.
  Both suites exit 0, and `internal/contractlint` is ok. The `paseoLiveMode` table covers pi, safehouse-pi and pi+bypass (each ""), unsandboxed codex/claude/antigravity (`auto-review`/`auto`/`auto`), sandboxed (`full-access`/`bypassPermissions`), and the override cases. Swapping the sandboxed and unsandboxed branches, or letting pi get a mode, fails the table. `paseoLiveEnv` must set `PI_CODING_AGENT_DIR` only from the isolated Pi home; leaking the parent's value fails the scrub check. `gofmt -l` flags only `internal/release/runtime_live_evidence_workflow_test.go`, which this branch does not touch.
- DONE: The live runs that are feasible on this Mac (TestLivePaseoDispatchSmoke for Codex, and Pi if a working pi with an isolated PI_CODING_AGENT_DIR is available) are run with their output in the report, or their named unavailability is recorded.
  Codex default: PASS (306.9s). The FO recorded `paseo run ... --mode auto-review`, and inspect Mode is `auto-review`. Codex with `SPACEDOCK_PASEO_LIVE_MODE=bypass`: PASS (183.6s), with `--mode full-access` and inspect Mode `full-access`. Pi worker (`pi/openai-codex/gpt-6-luna`) under a Codex FO: PASS (164.9s). Its run has no `--mode`, inspect Mode is `default`, and the isolated agent dir mirrors auth.json and models.json. In all three runs the worker committed `receipt.txt` and the state report and was archived as `a1`. The sandboxed arm (AC-2b) cannot run in the isolated daemon because it has no Safehouse plugin; it is covered only by the unit table.

### Summary

Implemented the probe-and-select mode rule and the Row 8 no-retry guard, and turned `TestLivePaseoDispatchSmoke` into the proof owner for the mode choice. It now asserts the FO's recorded `paseo run --mode` (decoded from `paseo logs --filter tools --json`) and the worker's inspect Mode against a test oracle. It also accepts `SPACEDOCK_PASEO_LIVE_MODE` and isolates `PI_CODING_AGENT_DIR` for Pi runs. Points for the validator:
1. Without Paseo MCP, the Codex FO skipped the rule and spawned with no `--mode`, and the worker ran in Codex `auto`. The CLI gives only mode labels, and the FO did not stop and ask as the rule says. The isolated daemon now sets `daemon.mcp.injectIntoAgents=true`, as the host does, and the next run chose `auto-review`. This is one sample on each side.
2. The unsandboxed `auto-review` worker still wrote the sibling state checkout. I did not check whether that went through an approved escalation, which is what the stated limit implies. CI may not need `SPACEDOCK_PASEO_LIVE_MODE=bypass`, so the CI workflow is unchanged.
3. Harness FO launches now use the operator bypass for every provider that has modes. Antigravity FOs change from no `--mode` to `full-access`; this was not run live.
4. One earlier live failure came from the host: the Codex FO loaded a stale `~/.gemini/config/plugins/spacedock` skill (`contract <2`) and stopped at its version gate.

The copied Codex auth in the artifact dirs was deleted, and logs are in `/tmp/pdpm-live/`.
