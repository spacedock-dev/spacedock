---
title: spacedock install --host codex leaves Codex able to load the Spacedock skills
status: validation
source: "CL, 2026-12-04: field report from a Pi first officer on another host; install reported success and doctor reported the plugin installed, but Codex had no Spacedock skills"
started: 2026-12-05T07:00:25Z
completed:
verdict:
score:
sprint: paseo-backend
worktree: .worktrees/spacedock-ensign-codex-install-places-spacedock-skills
issue:
pr:
mod-block:
id: c1xh3pb50kjq2w2hx4155gr4
gates:
    version: 1
    records:
        - id: gate:c1xh3pb50kjq2w2hx4155gr4:backlog
          stage: backlog
          attempts:
            - id: gate-attempt:c1xh3pb50kjq2w2hx4155gr4-backlog-1
              briefing:
                id: briefing:c1xh3pb50kjq2w2hx4155gr4:backlog:attempt-1:revision-1
                digest: sha256:ae1a624ec2a886410890e6cdbb221b39a45a9ae4ca97718ab748cea2f65130bf
                room-ref: '@review/backlog/briefing-1'
              resolution:
                type: Resolution
                id: resolution:spacedock:c1xh3pb50kjq2w2hx4155gr4:backlog:1
                briefing: briefing:c1xh3pb50kjq2w2hx4155gr4:backlog:attempt-1:revision-1
                by: agent:first-officer
                at: "2026-12-05T07:00:07.956832Z"
                decision: approve
                reason: Approve backlog under CL's conn for the 0.29.0-pre1 tasks (Paseo-related and Codex install).
                conn:
                    quote: you have the conn for the tasks toward 0.29pre1 (paseo related, worker_key, codex install), when fable-5.2 review the validation
                    source: CL, direct chat with the first officer, 2026-12-04
              application:
                target-stage: ideation
                state: consumed
        - id: gate:c1xh3pb50kjq2w2hx4155gr4:ideation
          stage: ideation
          attempts:
            - id: gate-attempt:c1xh3pb50kjq2w2hx4155gr4-ideation-1
              briefing:
                id: briefing:c1xh3pb50kjq2w2hx4155gr4:ideation:attempt-1:revision-1
                digest: sha256:4562f173a19fd693b61b94a2d02ee9bfdfdbdeeffa4b2e6558c4f5d40809a0b8
                room-ref: '@review/ideation/briefing-1'
              resolution:
                type: Resolution
                id: resolution:spacedock:c1xh3pb50kjq2w2hx4155gr4:ideation:1
                briefing: briefing:c1xh3pb50kjq2w2hx4155gr4:ideation:attempt-1:revision-1
                by: agent:first-officer
                at: "2026-12-05T07:12:18.369906Z"
                decision: approve
                reason: 'Approve ideation under the conn, with two conditions: (1) reuse the existing Codex plugin inventory (codex plugin list --json) for the installed/enabled/recorded checks, and add the config.toml line scan only if the inventory cannot see the recorded-but-empty-cache state; (2) cap the change at about +200 net (approved band was +219 to +359; implementation reports against +200 and stops to ask if it cannot fit).'
                conn:
                    quote: you have the conn for the tasks toward 0.29pre1 (paseo related, worker_key, codex install), when fable-5.2 review the validation
                    source: CL, direct chat with the first officer, 2026-12-04
              application:
                target-stage: implementation
                state: consumed
---

After `spacedock install --host codex` reports success, a Codex session on that host can load the Spacedock skills, and `spacedock doctor` fails when it cannot.

## Problem

Field report (2026-12-04, from a Pi first officer dispatching through Paseo on another host): `spacedock install --host codex` reported success and `spacedock doctor` reported the Codex plugin installed, but `~/.codex/skills` held only `cache` and `~/.codex/plugins` was empty. Codex workers on that host had no ensign skill, and improvised their Stage Report format (companion task `paseo-assignment-names-ensign-skill-path`). Only the Pi runtime had the skills.

A clean throwaway reproduction on this Mac (`codex-cli 0.173.0`, `/tmp/sd-main/spacedock` `0.29.0-pre1+dev.519b4d9.dirty`) confirmed that Codex loads plugin skills from `$CODEX_HOME/plugins/cache/<marketplace>/<plugin>/<version>/skills/` (not `$CODEX_HOME/skills/`), and exposed the exact gap between what `install`/`doctor` check and what Codex actually loads:

1. **`spacedock doctor --host codex` checks only `.codex-plugin/plugin.json` version compatibility (`internal/cli/host_exec.go:144-192`, `internal/cli/init.go:104-143`), never skill loadability:**
   - **Missing skill files:** `codexCacheManifestAt` stats only `.codex-plugin/plugin.json`. Removing `skills/` or `skills/ensign/SKILL.md` under the cached plugin root leaves `doctor --host codex` printing `OK: spacedock binary ... and plugin ... are compatible.` and exiting `0`, while `codex debug prompt-input` drops `spacedock:ensign`.
   - **Disabled plugin:** `codexEntryInstalled` (`host_exec.go:205-218`) matches `installed` in `installed, disabled`, and `printSiblingConflict` ignores a disabled selected plugin. With `enabled = false` in `$CODEX_HOME/config.toml`, `doctor --host codex` prints `OK` and exits `0`, while `codex debug prompt-input` loads zero Spacedock skills.
   - **Recorded plugin with empty/missing cache (the field host's empty `plugins/` state):** When `[plugins."spacedock@..."]` is recorded in `$CODEX_HOME/config.toml` (or in `PluginInventory`) while `$CODEX_HOME/plugins/cache/...` is empty or missing, `resolveCodexManifest` returns `""`, `ManifestVerdict` returns `NoPluginFound`, and `doctor --host codex` exits `0` (and `Versions` prints `No problems found.`).
2. **`spacedock install --host codex` exits `0` even when post-install verification finds no loadable plugin/skills (`internal/cli/init.go:80-88`):**
   - `runInitWithProgress` delegates straight to `runDoctorWithProgress`, where `NoPluginFound` exits `0`. If `codex plugin add` exits `0` without landing an enabled plugin with skills under `$CODEX_HOME/plugins/cache/...` (for example on `features.plugins = false`, an incompatible Codex version, or a broken cache write), `spacedock install --host codex` reports success (exit `0`).

**Fresh-VM reproduction (2026-12-05, run by MetaFO on CL's word, bare `boldsoftware/exeuntu`, Ubuntu 24.04.5 x86_64, user `exedev`, `CODEX_HOME` unset, codex-cli 0.173.0 preinstalled; logs on the Mac at `/tmp/spacedock-codex-repro*.log`):** the empty plugin cache did not reproduce on either channel. Stable: `install.sh` (0.28.1), then `spacedock install --host codex`, both exit 0; cache populated under `~/.codex/plugins/cache/spacedock/`; Codex lists `spacedock:*`. Edge: the `d5820a308` build's `install --host codex` exit 0; switched to `spacedock@spacedock-edge`, cache under `plugins/cache/spacedock-edge/spacedock/0.29.0-pre1/skills/`; Codex lists the skills; `doctor` OK. So the field host's empty cache is specific to that host (candidates: Codex workers run under a different HOME or CODEX_HOME than the install, or the cache was removed later). This task's value stands as making that state fail loudly; the root cause needs the reporting host's environment. Also observed: the candidate's `doctor` against a stable-only install reports the edge plugin missing ("Problems found: 2") and exits 0.

## Proposed approach

Keep Codex's native plugin-cache install mechanism (`codex plugin marketplace add` + `codex plugin add`, which `codex-cli 0.173.0` loads natively as namespaced `spacedock:*` skills from `$CODEX_HOME/plugins/cache/<marketplace>/spacedock/<version>/skills/`). Do **not** copy or symlink skills into `$CODEX_HOME/skills/` — Codex loads `$CODEX_HOME/skills/` without the `spacedock:` namespace, which would collide with plugin skills and drift from `codex plugin remove` / channel switches.

Instead, close both halves of the verification gap in `internal/cli/`:

1. **Add Codex skill-readiness verification (`internal/cli/codex_skills.go`):**
   - Define `codexRequiredSkills = []string{"ensign", "first-officer"}`.
   - Add `checkCodexSkillReadiness(resolved string, inventory []pluginInventoryEntry, codexHomeDir string) string`:
     - **When `resolved != ""`** (a cached `.codex-plugin/plugin.json` resolved):
       1. Determine the active plugin ID (`codexLocalPluginID` if `resolved` is under `<codexHome>/plugins/cache/spacedock-local/`, else `channelPluginID(devBranch)`). If `inventory` reports that ID with `Installed: true` and `Enabled: false`, return a failure naming the plugin ID and `<codexHome>/config.toml`.
       2. Resolve the plugin root (`filepath.Dir(filepath.Dir(resolved))` when parent is `.codex-plugin`, else `filepath.Dir(resolved)`) and read the optional `"skills"` field from `plugin.json` (defaulting to `"./skills"`, matching Codex's own fallback verified in spike Case 5; reject path traversal outside `pluginRoot`). Stat `<skillsRoot>/ensign/SKILL.md` and `<skillsRoot>/first-officer/SKILL.md` as regular files; if either is absent, return a failure naming the exact missing file path and `spacedock install --host codex`.
     - **When `resolved == ""`** (no cached manifest resolved):
       1. Check whether a Spacedock plugin is recorded either in `inventory` (`codexLocalPluginID` or `channelPluginID(devBranch)` with `Installed: true`) or in `<codexHome>/config.toml` under a `[plugins."spacedock@..."]` table header (stdlib line scan; no third-party TOML dependency).
       2. If recorded, return a failure naming the recorded plugin ID, where it is recorded, and the missing expected path `<codexHome>/plugins/cache/<marketplace>/spacedock` (plus `spacedock install --host codex`).
       3. If not recorded anywhere, return `""` (genuinely unconfigured host).
2. **Wire skill-readiness and post-install non-empty enforcement into `doctor` and `install` (`internal/cli/init.go`):**
   - Factor `runDoctorWithProgress` over an internal `runDoctorChecked(..., requireInstalled bool)` helper (`runDoctor` and `--check` pass `false`; `runInitWithProgress`'s non-`--check` `codex` arm passes `true`).
   - When `host == "codex"` (and `--plugin-manifest` was not explicitly passed):
     - Run `checkCodexSkillReadiness(resolved, inventory, codexHome())` under a `"Check Codex Spacedock skills"` progress span. If non-empty, write it to `stderr` and return exit `1`.
     - If `requireInstalled && result.Verdict == contract.NoPluginFound`, write a `MISSING:` error to `stderr` naming `<codexHome>/plugins/cache/<channelMarketplace>/spacedock` and return exit `1`.

### Before / after behavior

| Scenario | Before | After |
|---|---|---|
| Clean `CODEX_HOME` + `spacedock install --host codex` | Installs to `$CODEX_HOME/plugins/cache/<mkt>/spacedock/<ver>/`, exits `0` without checking skills or enablement. | Installs to `$CODEX_HOME/plugins/cache/<mkt>/spacedock/<ver>/`, verifies manifest + enabled + `skills/ensign/SKILL.md` & `skills/first-officer/SKILL.md`, exits `0`. |
| `spacedock install --host codex` where `codex plugin add` exits `0` but leaves no cached plugin/skills (or `features.plugins = false`) | Prints `no installed Spacedock plugin found...` and exits `0`. | Writes `MISSING:` naming `$CODEX_HOME/plugins/cache/<mkt>/spacedock` to `stderr` and exits `1`. |
| `spacedock doctor --host codex` with manifest intact, `skills/` or `skills/ensign/SKILL.md` absent | Prints `OK: ... are compatible.` and exits `0`. | Writes `MISSING:` naming the exact missing `SKILL.md` path to `stderr` and exits `1`. |
| `spacedock doctor --host codex` with `[plugins."spacedock@..."]` in `config.toml` (or in `codex plugin list`) and empty `$CODEX_HOME/plugins/` | Prints `no installed Spacedock plugin found...` and exits `0`. | Writes `MISSING:` naming the recorded plugin ID and missing `$CODEX_HOME/plugins/cache/<mkt>/spacedock` path to `stderr` and exits `1`. |
| `spacedock doctor --host codex` with plugin `installed, disabled` (`enabled = false`) | Prints `OK: ... are compatible.` and exits `0`. | Writes `DISABLED:` naming the plugin ID and `$CODEX_HOME/config.toml` to `stderr` and exits `1`. |
| `spacedock doctor --host codex` on a genuinely unconfigured `CODEX_HOME` (nothing recorded) | Prints `no installed Spacedock plugin found...` and exits `0`. | Unchanged (`NoPluginFound`, exit `0`). |

### Mechanism justification

- **Codex skill-readiness check (`checkCodexSkillReadiness`):**
  - *Value AC served:* AC-2 (and AC-1 post-install verification).
  - *Simplest alternative considered:* Only stat `skills/` inside `codexCacheManifestAt` and return `""` when missing.
  - *Why insufficient:* Returning `""` turns a broken/incomplete install into `NoPluginFound` (exit `0`) instead of failing non-zero and naming the missing path, and it misses both the `enabled = false` state and the field-host state (recorded in `config.toml`, empty `plugins/`).
- **Post-install `requireInstalled` guard in `runInitWithProgress` (`case "codex"`):**
  - *Value AC served:* AC-1 (prevents `spacedock install --host codex` from reporting success when Codex has no loadable Spacedock skills).
  - *Simplest alternative considered:* Rely on `codex plugin add` exit code alone.
  - *Why insufficient:* If Codex exits `0` while writing to a different path or with `features.plugins = false`, `install` currently falls through to `NoPluginFound` (exit `0`). A post-install check directly verifies the on-disk state Codex reads.
- **Keep native Codex plugin cache (no copy into `$CODEX_HOME/skills/`):**
  - *Value AC served:* AC-1 (Codex loads namespaced `spacedock:ensign` / `spacedock:first-officer`).
  - *Simplest alternative considered:* Copy `skills/*` into `$CODEX_HOME/skills/`.
  - *Why insufficient:* Spike-verified on `codex-cli 0.173.0` that plugin skills load natively from `$CODEX_HOME/plugins/cache/<mkt>/spacedock/<ver>/skills/` under the `spacedock:` namespace; copying into `$CODEX_HOME/skills/` strips the namespace and drifts from plugin removal/channel switching.

### Documentation diff

None required: `docs/site/get-started/install.md:66` already directs Codex users to `spacedock doctor --host codex` and follow its output without enumerating internal checks, and `docs/runtime-support.md:82` already describes `doctor --host <host>` as manifest/package/runtime health verification. The new failure diagnostics are self-contained on `stderr`.

## Risk evidence

Spike executed on a fresh throwaway `HOME` and `CODEX_HOME` under `/tmp/codex-install-places-spacedock-skills-repro/{home,codex_home}` (deleted after capture; `~/.codex` untouched) using `/tmp/sd-main/spacedock` (`0.29.0-pre1+dev.519b4d9.dirty`, edge channel `spacedock@spacedock-edge`) and `/opt/homebrew/bin/codex` (`codex-cli 0.173.0`, feature `plugins` stable=true):

1. **Pre-install baseline (`codex debug prompt-input "hello"`):**
   - `### Skill roots`: only `r0 = /private/tmp/codex-install-places-spacedock-skills-repro/codex_home/skills/.system` (`imagegen`, `openai-docs`, `skill-creator`, `skill-installer`). No `spacedock:*`.
2. **After `spacedock install --host codex --verbose` (exit `0`):**
   - Exact files written under `$CODEX_HOME`:
     - `$CODEX_HOME/config.toml` (`[marketplaces.spacedock-edge]`, `[marketplaces.spacedock]`, `[plugins."spacedock@spacedock-edge"] enabled = true`, plus `subspace@spacedock` and `compass@spacedock`)
     - `$CODEX_HOME/.tmp/marketplaces/spacedock-edge/.claude-plugin/marketplace.json`
     - `$CODEX_HOME/plugins/cache/spacedock-edge/spacedock/0.29.0-pre1/.codex-plugin/plugin.json` (`"skills": "./skills/"`)
     - `$CODEX_HOME/plugins/cache/spacedock-edge/spacedock/0.29.0-pre1/skills/{ensign,first-officer,...}/SKILL.md`
     - `$CODEX_HOME/skills/` contained only `.system/` (created by Codex itself, never written by `spacedock install`).
   - **`codex debug prompt-input "hello"` after install:**
     - `### Skill roots` included `r3 = /private/tmp/codex-install-places-spacedock-skills-repro/codex_home/plugins/cache/spacedock-edge/spacedock/0.29.0-pre1/skills`.
     - `### Available skills` listed `spacedock:ensign (file: r3/ensign/SKILL.md)` and `spacedock:first-officer (file: r3/first-officer/SKILL.md)`.
   - Side observation (out of scope): full git clones in `$CODEX_HOME/plugins/cache` totaled 88 MiB (53 MiB in `spacedock/0.29.0-pre1/.git`, 20 MiB in `compass/3.5.0`).
3. **Broken-state probes against `/tmp/sd-main/spacedock doctor --host codex` and `codex debug prompt-input`:**
   - **Removed `skills/` (manifest intact):** `doctor` printed `OK` and exited `0`; `prompt-input` had `spacedock:ensign: False`.
   - **Removed `skills/ensign/SKILL.md` only:** `doctor` printed `OK` and exited `0`; `prompt-input` had `spacedock:ensign: False`, `spacedock:first-officer: True`.
   - **Emptied `$CODEX_HOME/plugins/` (keeping `config.toml` `[plugins."spacedock@spacedock-edge"] enabled = true`):** `codex plugin list --json` returned `{"installed":[]}`; `doctor` printed `no installed Spacedock plugin found...` + `No problems found.` and exited `0`; `prompt-input` had `spacedock:ensign: False`.
   - **Set `enabled = false` in `config.toml`:** `codex plugin list` printed `installed, disabled`; `doctor` printed `OK` and exited `0`; `prompt-input` had `spacedock:ensign: False`.
   - **Set `-c features.plugins=false`:** `codex plugin list --json` returned `{"installed":[]}`; `prompt-input` had `spacedock:ensign: False`.
   - **Removed `"skills"` key from `.codex-plugin/plugin.json`:** `prompt-input` still loaded `spacedock:ensign: True` (Codex defaults to `./skills/`).
4. **Residual risk:** The field host's exact Codex version and `CODEX_HOME` environment were not captured in the field report. If a host runs a Codex version whose `plugin add` does not populate `$CODEX_HOME/plugins/cache/<mkt>/spacedock/<ver>/skills/`, this fix guarantees both `spacedock install --host codex` and `spacedock doctor --host codex` fail loudly naming the missing path instead of silently exiting `0`.

## Out of scope

The Paseo assignment's skill path (companion task); other hosts (`claude`, `pi`); shrinking Codex's remote git-clone cache size.

## Expected surface and tolerance

Estimate net LOC change: +289, across 6 files.

- Insertions: ~298; deletions: ~9 (net +289).
- Tolerance: ±70 net LOC (+219 to +359), ±2 files (4 to 8 files).
- Expected files:
  - `internal/cli/codex_skills.go` (new): ~+95 / -0 — Codex skill-file, `config.toml` recording, and enablement readiness helpers.
  - `internal/cli/init.go`: ~+25 / -3 — wire `checkCodexSkillReadiness` into `runDoctorChecked` and enforce post-install `requireInstalled` on `install --host codex`.
  - `internal/cli/frontdoor_test.go`: ~+8 / -1 — add `skills/{ensign,first-officer}/SKILL.md` to `writeVersionedManifest` so existing healthy-plugin unit fixtures remain healthy.
  - `internal/cli/init_test.go`: ~+25 / -2 — update `not-installed`/`not-installed-edge` fixtures to populate `manifestAfterInstall`, add `install-leaves-no-plugin` failure test.
  - `internal/cli/codex_skills_test.go` (new): ~+90 / -0 — deterministic unit/fixture tests for AC-2 (missing skill file, recorded in `config.toml` with empty `plugins/`, recorded in inventory with missing cache, disabled plugin, clean unconfigured host).
  - `internal/cli/install_behavior_codex_test.go`: ~+55 / -3 — add `ensign`/`first-officer` skills to `buildCodexMarketplaceAtVersion` and add AC-1 fresh-`CODEX_HOME` `runInit` + `codex debug prompt-input` E2E test with falsifier assertion.
- Declared observable semantic changes:
  - **CLI exit code & stderr (`spacedock doctor --host codex`):** Now exits `1` (was `0`) and prints a `MISSING:` or `DISABLED:` diagnostic naming the missing path or `config.toml` when the Codex Spacedock plugin is recorded/resolved but Codex cannot load its core skills (`skills/ensign/SKILL.md`, `skills/first-officer/SKILL.md`, missing cache for a recorded plugin, or `enabled = false`). Unchanged (`NoPluginFound`, exit `0`) when no Spacedock plugin is recorded at all, and unchanged for `--plugin-manifest`.
  - **CLI exit code & stderr (`spacedock install --host codex`, without `--check`):** Now exits `1` (was `0`) and prints `MISSING:` naming the expected cache path if `ops.Install` completes without leaving a resolvable, enabled plugin with loadable skills on disk.
  - **Command grammar / stored formats / authority:** Unchanged.

## Acceptance criteria

Each AC names a property of the finished entity, not a stage action, and how it is verified.

**AC-1 - On a clean Codex home, `spacedock install --host codex` leaves the Spacedock skills where Codex loads them.**
Verified by: an offline hermetic E2E in `internal/cli/install_behavior_codex_test.go` running `runInit` (`--host codex`) against a local marketplace on a fresh isolated `CODEX_HOME`, then running `codex debug prompt-input "probe"` and asserting `spacedock:ensign:` and `spacedock:first-officer:` appear in Codex's model-visible skill list (plus a unit test in `internal/cli/init_test.go` proving `install --host codex` exits non-zero if `ops.Install` leaves no plugin/skills on disk). Falsifier: the field host's state (emptying `$CODEX_HOME/plugins`, no skills) fails both `codex debug prompt-input` and `spacedock doctor --host codex`.

**AC-2 - `spacedock doctor` fails when Codex cannot load the Spacedock skills.**
Verified by: deterministic fixtures in `internal/cli/codex_skills_test.go` driving `runDoctor` (`--host codex`) across isolated `CODEX_HOME` states — (a) plugin manifest present with `skills/ensign/SKILL.md` absent, (b) plugin recorded in `$CODEX_HOME/config.toml` (or `PluginInventory`) with `$CODEX_HOME/plugins` empty, and (c) plugin installed with `enabled = false` — asserting non-zero exit (`1`) and that `stderr` names the missing path (or `config.toml` when disabled), while a genuinely unconfigured `CODEX_HOME` preserves non-fatal `NoPluginFound` (exit `0`).

## Test plan

- **Existing primary proof owners:**
  - `internal/cli/install_behavior_codex_test.go` (`TestCodexPluginInstallIsHostNative`) already drives `execHost{}.Install("codex", ...)` on an isolated `CODEX_HOME` with a local marketplace, and `internal/cli/codex_plugin_dir_test.go` (`TestInstallCodexLocalPluginDirLeavesOnePromptInputProvider`) already proves the offline `codex debug prompt-input "probe"` oracle pattern (zero auth, ~1s). Neither currently tests `runInit --host codex` end-to-end for `spacedock:ensign` loading, nor doctor's failure on missing/disabled skills.
- **AC-1 checks (hermetic local-CLI E2E + deterministic unit):**
  1. `TestCodexInstallMakesSpacedockSkillsLoadable` (`internal/cli/install_behavior_codex_test.go`, local `codex` CLI, skips if `codex` absent on `PATH`, ~2s, offline): sets isolated `CODEX_HOME` (`t.Setenv("CODEX_HOME", ...)`), runs `runInit` with `--host codex` against a local marketplace containing `.codex-plugin/plugin.json` + `skills/{ensign,first-officer}/SKILL.md`, asserts exit `0`, runs `codex debug prompt-input "probe"` and asserts `spacedock:ensign:` and `spacedock:first-officer:` are listed. Then empties `$CODEX_HOME/plugins` (the field-host state) and asserts both `codex debug prompt-input` omits `spacedock:ensign:` and `runDoctor` (`--host codex`) exits non-zero naming `$CODEX_HOME/plugins/cache/spacedock/spacedock`.
     - *Falsifying edit:* Removing `skills/ensign/SKILL.md` from the local marketplace fixture (or skipping `plugin add` in `codexInstallArgvSequence`) makes both `runInit` and the `prompt-input` assertion fail.
  2. `TestInitCodexInstallReadiness/install-leaves-no-plugin` (`internal/cli/init_test.go`, deterministic unit, <10ms): sets isolated `CODEX_HOME`, runs `runInit` (`--host codex`) with `&fakeHost{}` (install returns nil, `ResolveManifest` still returns `""`), asserts exit `1` and `stderr` names `$CODEX_HOME/plugins/cache/...`.
     - *Falsifying edit:* Changing `runDoctorChecked`'s `requireInstalled` argument back to `false` in `runInitWithProgress` causes exit `0` and fails the test.
- **AC-2 checks (deterministic unit/fixture tests in `internal/cli/codex_skills_test.go`, <20ms, zero network, isolated `CODEX_HOME`):**
  1. `missing-ensign-skill`: `fakeHost` returns a compatible manifest whose `skills/ensign/SKILL.md` is absent; asserts `runDoctor --host codex` exits `1` and `stderr` contains the exact missing `skills/ensign/SKILL.md` path.
     - *Falsifying edit:* Dropping `checkCodexSkillFiles` from `checkCodexSkillReadiness` causes `runDoctor` to exit `0` with `OK` and fails the test.
  2. `recorded-in-config-empty-plugins`: `$CODEX_HOME/config.toml` contains `[plugins."spacedock@spacedock"]\nenabled = true` while `$CODEX_HOME/plugins/` is empty and `fakeHost.manifest == ""`; asserts `runDoctor --host codex` exits `1` and `stderr` names `$CODEX_HOME/plugins/cache/spacedock/spacedock`.
     - *Falsifying edit:* Dropping `codexRecordedPluginInConfig` causes `runDoctor` to exit `0` (`NoPluginFound`) and fails the test.
  3. `recorded-in-inventory-missing-cache`: `fakeHost.manifest == ""` while `fakeHost.inventory` reports `spacedock@spacedock` `Installed: true`; asserts `runDoctor --host codex` exits `1` and `stderr` names `$CODEX_HOME/plugins/cache/spacedock/spacedock`.
     - *Falsifying edit:* Dropping the `inventory` check on the `resolved == ""` branch causes `runDoctor` to exit `0` and fails the test.
  4. `installed-but-disabled`: compatible manifest + skills present, `fakeHost.inventory` reports `spacedock@spacedock` `Installed: true, Enabled: false`; asserts `runDoctor --host codex` exits `1` and `stderr` names `spacedock@spacedock` and `config.toml`.
     - *Falsifying edit:* Dropping the `!entry.Enabled` check causes `runDoctor` to exit `0` with `OK` and fails the test.
  5. `unconfigured-codex-home`: empty `CODEX_HOME` (no `config.toml`, empty `inventory`, `manifest == ""`); asserts `runDoctor --host codex` exits `0` with `NoPluginFound` (guards against breaking clean-machine `doctor`).
     - *Falsifying edit:* Unconditionally failing `NoPluginFound` in standalone `doctor` causes exit `1` and fails the test.
- **Regression suite:** `go test ./...`, `go test ./... -race`, `gofmt -w ./cmd ./internal`. Every new test sets `t.Setenv("CODEX_HOME", t.TempDir())` so operator `~/.codex` is never read.
- **Estimated cost/complexity:** Low — pure Go stdlib + existing hermetic `codex debug prompt-input` harness; no live LLM calls or manual validation needed.

### Feedback Cycles

- 2026-12-04, implementation size (first officer under CL's conn): net +230 against the ~+200 condition, accepted. Production is +77; the excess is tests. The config.toml header check is kept because a probe showed `codex plugin list` reports nothing installed when the plugin is recorded with an empty cache.

## Stage Report: ideation

- DONE: A reproduction on a fresh throwaway CODEX_HOME under /tmp (never the user's ~/.codex): what `spacedock install --host codex` writes, where the installed Codex version loads plugin skills from, and what `spacedock doctor` checks; recorded with exact paths.
  Exercised `/tmp/sd-main/spacedock install --host codex --verbose`, `spacedock doctor --host codex`, and `codex debug prompt-input` (`codex-cli 0.173.0`) under `/tmp/codex-install-places-spacedock-skills-repro/{home,codex_home}` (deleted afterwards); recorded exact `$CODEX_HOME/config.toml`, `.tmp/marketplaces/`, and `plugins/cache/spacedock-edge/spacedock/0.29.0-pre1/skills/` paths and all 6 probe outcomes in `## Risk evidence`.
- DONE: The cause of the gap between install/doctor and what Codex loads, with the proposed fix and its before/after behaviour.
  Documented in `## Problem` and `## Proposed approach`: `resolveCodexManifest` / `runDoctorWithProgress` check only `.codex-plugin/plugin.json` version compatibility (missing skill files, `enabled = false`, and recorded-plugin/empty-cache all exit `0`), and `runInitWithProgress` exits `0` on post-install `NoPluginFound`; proposed `checkCodexSkillReadiness` + post-install `requireInstalled` guard with a full before/after table and mechanism justifications.
- DONE: A test plan for AC-1 and AC-2 with falsifying edits, and a net LOC estimate.
  Recorded `Estimate net LOC change: +289, across 6 files.` (+298 insertions, -9 deletions, ±70 net LOC / ±2 files tolerance) in `## Expected surface and tolerance`, and named primary proof owners plus per-check falsifying edits for AC-1 (`codex debug prompt-input` E2E + post-install unit) and AC-2 (5 deterministic doctor fixtures) in `## Test plan`.

### Summary

Reproduced `spacedock install --host codex`, `spacedock doctor --host codex`, and `codex debug prompt-input` on a clean throwaway `CODEX_HOME` under `/tmp` (deleted after probing) without touching `~/.codex`, code, or Go builds. Proved that `codex-cli 0.173.0` natively loads namespaced `spacedock:*` skills from `$CODEX_HOME/plugins/cache/<marketplace>/spacedock/<version>/skills/`, and identified the exact verification gaps that let `doctor` and `install` report exit `0` when skills are missing, the plugin is disabled, or the plugin cache is empty. Updated the entity spec with the spike evidence, minimal fix, before/after behavior, expected surface (+289 net LOC across 6 files), and falsifiable AC-1/AC-2 test plan.

## Stage Report: implementation

- DONE: AC-1 and AC-2 proven by tests that fail on base 519b4d93a and pass on the branch: doctor fails, naming the path, for skills removed, plugin disabled, and plugin recorded with an empty cache; install exits non-zero when its post-install check finds no loadable skills.
  Commit d5820a308. Red run against base behavior: all failing cases below exited 0; on the branch they exit 1 naming the path. Grouped by claim:
  - AC-2 doctor (`TestDoctorCodexFailsWhenSkillsUnloadable`, `codex_skills_test.go`): `missing-ensign-skill` checks that stderr names `<root>/skills/ensign/SKILL.md`; `installed-but-disabled` checks it names `$CODEX_HOME/config.toml`; `recorded-in-config-empty-plugins` and `recorded-in-inventory-missing-cache` check it names `$CODEX_HOME/plugins/cache/spacedock/spacedock`; `unconfigured-codex-home` keeps exit 0. Each case fails if the matching branch of `codexSkillsProblem` (skill stat, `!entry.Enabled`, config.toml header scan, inventory check) is removed. The unconfigured case fails if `NoPluginFound` is made fatal for plain doctor.
  - AC-1 install guard (`TestInitCodexInstallReadiness/install-leaves-no-plugin`): the install seam succeeds but nothing resolves, so install exits 1 naming the cache path. Fails if `runInitWithProgress` passes `requireInstalled=false`.
  - AC-1 E2E (`TestCodexInstallMakesSpacedockSkillsLoadable`, real `codex-cli`, fresh CODEX_HOME under t.TempDir, offline local marketplace): `runInit --host codex` exits 0, and `codex debug prompt-input` then lists `spacedock:ensign:` and `spacedock:first-officer:`. After emptying `plugins/`, Codex drops `spacedock:ensign`, and `runDoctor` exits 1 naming the cache path. Fails if the fixture's skills or the `plugin add` step go away.
  - Real binary check (`/tmp/codex-install-places-spacedock-skills-probe`): with a config.toml-only record, `doctor --host codex` exits 1 with `MISSING: no spacedock@spacedock-edge plugin is cached at …/plugins/cache/spacedock-edge/spacedock`. `/tmp/sd-main/spacedock` exits 0 on the same home.
- DONE: The two approval conditions met: the existing plugin inventory reused (config.toml scan only if shown necessary), and net LOC about +200 or less; `go test ./...` and `-race` on touched packages pass.
  Inventory: the disabled and recorded checks reuse `PluginInventory` through `installedPlugin`. The config.toml header check (`[plugins."<id>"]`, one `strings.Contains`) was added because a probe on a /tmp CODEX_HOME showed `codex plugin list` and `--json` both report nothing when the plugin is recorded with no cache. Size: 7 files, +238/-8, net +230, which is 30 over the ~+200 cap. Production code is +77 net (`codex_skills.go` +65, `init.go` +12); tests are +153. I cut it from +273 by dropping the `plugin.json` `"skills"` field parsing (Codex and our manifest both use `./skills`) and folding the post-install MISSING into the shared helper. Going lower would mean dropping proof or comments, so the FO should decide whether +230 is acceptable. `go test ./...` passed (exit 0) and `go test -race ./internal/cli` passed (490s). `gofmt` is clean on touched files; `internal/release/runtime_live_evidence_workflow_test.go` is already unformatted on base and was left alone.

### Summary

`doctor --host codex` now fails, naming the path, when Codex cannot load the Spacedock skills: a missing required SKILL.md, a disabled plugin, or a recorded plugin with no cache. A genuinely unconfigured CODEX_HOME still exits 0. `install --host codex` also fails when it leaves no cached plugin. The new `internal/cli/codex_skills.go` holds the check, and doctor/install reach it through `runDoctorChecked(requireInstalled)`. TestMain now pins CODEX_HOME to a temp dir so no test reads the operator's `~/.codex`.

Two things for the FO. First, net +230 is over the ~+200 target; that needs an FO call. Second, a pre-existing deferred risk outside this surface: `doctor` always appends the Versions footer (`cli.go:557`), which prints `No problems found.` even when doctor exits 1. A base version mismatch shows the same thing. It would promote to material if operators read that footer as the verdict, as happened in the field report.

## Stage Report: validation

- DONE: AC-1 and AC-2 re-proven independently at d5820a308: each doctor broken-state case and the install-leaves-nothing case exit 0 on base 519b4d93a and exit 1 naming the path on the branch; one falsifying edit per AC turns its test red; the real-Codex end-to-end test reproduced on a throwaway CODEX_HOME.
  Real binaries (base and branch built from `git archive` exports under /tmp), `codex-cli 0.173.0`, a local offline marketplace, `SPACEDOCK_DEV_BRANCH=main`, and a throwaway CODEX_HOME per state. A fresh install exits 0 on both, and `codex debug prompt-input` lists `spacedock:ensign:` and `spacedock:first-officer:`.
  - Doctor, base exit 0 and branch exit 1, naming the path, with Codex confirmed not loading the skills in each state: `skills/ensign/SKILL.md` removed, `first-officer` removed, `skills/` removed, `ensign/SKILL.md` replaced by a directory, `enabled = false` (names `config.toml`), `plugins/*` emptied or `plugins/` deleted with config.toml still recording the plugin (names `…/plugins/cache/spacedock/spacedock`), disabled plus empty, and `.codex-plugin/plugin.json` removed (Codex still lists `installed, enabled`, so the inventory branch is live). Control: an unconfigured home exits 0 on both.
  - Install leaves nothing: a `codex` shim whose `plugin add` exits 0 without writing. Base install exits 0; the branch exits 1 with `MISSING: … plugins/cache/spacedock/spacedock`. (`features.plugins = false` is not a valid probe here: `codex plugin add` already exits 1 on base and the branch.)
  - Tests on base: the branch's test files copied into the base export (plus a one-line `codexRequiredSkills` var so it compiles). Four doctor cases fail with `exit = 0, want 1`, as do `install-leaves-no-plugin` and the E2E doctor step; `unconfigured-codex-home` passes.
  - Falsifiers on the branch export, each failing only its target case: skill stat disabled → `missing-ensign-skill`; `!entry.Enabled` dropped → `installed-but-disabled`; config.toml scan dropped → `recorded-in-config-empty-plugins` and the E2E; inventory record dropped → `recorded-in-inventory-missing-cache`; install passing `requireInstalled=false` → `install-leaves-no-plugin`; E2E fixture without the ensign skill → `TestCodexInstallMakesSpacedockSkillsLoadable`; NoPluginFound made fatal → `unconfigured-codex-home`. The restored export passes.
- DONE: The config.toml header check judged necessary or not (reproduce the `codex plugin list` blind spot), the hermetic CODEX_HOME change checked so no test reads ~/.codex, and the misleading "No problems found." footer classified.
  The config.toml check is necessary. When config.toml records `[plugins."spacedock@spacedock"] enabled = true` and `plugins/` is empty, `codex plugin list` shows `not installed` and `--json` shows `"installed": []`. Without the scan, this field-host state is NoPluginFound with exit 0, and dropping the scan turns the real-Codex E2E red. Hermeticity: I ran the Codex/doctor/install tests in `internal/cli` with HOME set to a throwaway home holding a fake `.codex`. With the branch's TestMain, nothing was written there. With TestMain's `CODEX_HOME` line removed, a codex child created `$HOME/.codex/tmp`. So the change does keep codex children out of the operator's home. The only remaining `CODEX_HOME=""` test, `TestCodexHomeDefault`, computes a path and reads nothing. Footer: reproduced. In the field-host state the branch writes MISSING to stderr and exits 1, while stdout ends `No problems found.`. The footer comes from `versions.go:358` and ignores the doctor verdict: base on a too-old plugin exits 1, and its footer counts only the two extension problems. Classification: pre-existing, deferred risk, not material (see Findings).
- DONE: `go test ./...` and `go test -race` on touched packages pass, net LOC and files reported, and a PASSED or REJECTED recommendation.
  In the worktree at d5820a308: `go test ./... -count=1` exits 0 (22 packages ok), and `go test -race -count=1 ./internal/cli` passes in 408s. `gofmt -l` reports nothing on the 7 touched files. Surface: 7 files, +238/−8, net +230 (production +77). This is inside ideation's tolerance (+219 to +359, 4 to 8 files); the FO accepted the overshoot of the ~+200 condition in Feedback Cycles. Recommendation: PASSED.

### Findings (no material findings)

1. Deferred risk, pre-existing (the footer ignores the doctor verdict). Trigger: in a failing state such as the field host's, doctor exits 1 with `MISSING:` on stderr, but stdout ends `No problems found.`. AC-2 still holds, because it requires a non-zero exit and the path. The install guide says to "follow the instructions in the doctor output", and the output includes `Run spacedock install --host codex`. Promote to material if an agent or skill treats the footer as the verdict. Fix option: count the doctor exit code in the footer.
2. Polish. With `features.plugins = false` and an existing cache, the message reads "no … plugin is cached at X" while X exists. The exit code is right; the stated cause is wrong. Install in that state already fails at `codex plugin add` on base and the branch.
3. Deferred risk, not probed live. If `spacedock@spacedock-local` is installed but disabled while the channel plugin is enabled, the resolver picks the local plugin (pre-existing order), and doctor would report DISABLED. Install removes the other plugin ids first, so this state needs manual dual installs. Promote if a supported flow keeps both ids installed.

### Summary

I reproduced every AC claim at d5820a308 on real base and branch binaries with throwaway CODEX_HOMEs, using `codex debug prompt-input` to confirm what Codex loads. The base tests fail red, each falsifier fails only its target, `go test ./...` passes, and `-race ./internal/cli` passes. The config.toml scan is needed for the field-host state, and the TestMain change keeps codex children out of `~/.codex`. The three findings are non-blocking: two deferred risks and one polish item. Recommend PASSED. The throwaway /tmp exports and homes were deleted after the run, and the candidate's commits and working tree are unchanged.
