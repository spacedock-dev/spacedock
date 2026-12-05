# Sprint paseo-backend

**Target release train:** `0.29.x` (movable line — rebindable without changing member frontmatter).
**Members:** `spacedock status --workflow-dir docs/dev --where sprint=paseo-backend` (drivable: `--where 'sprint-readiness != defer'`).

**Goal.** Dispatching through Paseo is a natural experience: a Paseo-hosted first officer (Claude, Codex, Pi, or Antigravity) dispatches fresh ensigns through Paseo and verifies the work from Git, with no hand-written workarounds. Workers land where the captain expects to find them, start in a permission mode their provider supports, can load the ensign skill on any host, and can reach the code and the state they must write, sandboxed or not.

**Deliverable.** One host-neutral Paseo dispatch path (`spacedock dispatch build --host paseo`, `skills/ensign/references/paseo-ensign-runtime.md`, and CLI-first `skills/first-officer/references/paseo-fo-dispatch.md` wired from `PASEO_AGENT_ID`), proven by a real isolated-daemon live smoke (`TestLivePaseoDispatchSmoke`), followed by restart adoption and recovery (`TestLivePaseoAdoptionSmoke`). [Staff report](staff-report.md)

## Why this sprint exists

Two live probes proved both halves of running Antigravity (`agy`) and Codex through Paseo with zero `agy`-specific Go code:
1. A live `antigravity` FO drove a fresh `safehouse-codex` ensign end-to-end via the `paseo` CLI alone (auto-linking `ParentAgentId` via `PASEO_AGENT_ID`, committing both the code receipt and split-root stage report in 49 s, verified via `paseo wait` and archived).
2. A live sandboxed `antigravity` (`gemini-4-neon`) ensign ran inside Safehouse via Paseo's `launch-wrap-hook` (`9f9f39ce1`) + `paseo-safehouse` (`0ff8d55`, `route: wrap`), read a host-neutral prompt, committed the code receipt (`c24eda1`), and committed its path-scoped split-root stage report (`9b1476c`).

Doing this at the Paseo layer supersedes direct per-host integrations such as `27a` (`agy-runtime-support`, archived) and replaces manual prompt-patching and hand-relayed reports. [Git proof](run-log.md#completion-and-durable-proof) · [Cross-host envelope comparison](run-log.md#cross-host-envelope)

## Design choices

- **One `--host paseo` for all Paseo workers.** Under Paseo, every worker (Codex, Antigravity, Claude, Pi) shares the exact same contract: load the `ensign` skill, commit deliverables to the code worktree and `## Stage Report` path-scoped to the state checkout, and finish the turn with `Done: ...`. No worker-runtime branching in `paseo-fo-dispatch.md`.
- **CLI-first FO transport (5 verbs).** Bind `references/paseo-fo-dispatch.md` to `paseo workspace create`, `paseo run --no-wait`, `paseo wait`, `paseo inspect`/`paseo ls`, and `paseo archive` (MCP optional), selected in `skills/first-officer/SKILL.md` when `PASEO_AGENT_ID` is set or Paseo is explicitly chosen.
- **Completion comes from Git state.** `paseo wait` / finish events only wake the FO; polling with `notifyOnFinish=false` is first-class.
- **Real-daemon live tests, zero fake ACP mocks.** To track fast-moving Paseo honestly without maintaining mocks or pin machinery, `internal/ensigncycle/` runs `TestLivePaseoDispatchSmoke` (and later `TestLivePaseoAdoptionSmoke`) against a real isolated `paseo` daemon (`SPACEDOCK_PASEO_BIN`, default `paseo` on `PATH`, canonical `t.TempDir()`, free port, stopped in `t.Cleanup`).
- **Optional CI lane (like `pi-live`, not required).** Runs `TestLivePaseoDispatchSmoke` with `codex/gpt-6-luna` on the existing Codex subscription (`CODEX_AUTH_JSON`). Locally overridable via `SPACEDOCK_PASEO_LIVE_PROVIDER` (e.g. `antigravity/gemini-4-neon`) and `SPACEDOCK_PASEO_BIN`.
- **Ownership & lifecycle.** Spacedock owns the worktree, assignment, and write scope; Paseo owns the workspace and worker handle (`spacedock.*` labels). Archive verified workers; never archive the FO while a child worker is live.

## Sprint lifecycle checklist

Sprint-level steps only. Members and their state are the query above; per-member progress lives in the driving session's handoffs.

- Scope-lock with the captain, bound to the target train above.
- Carve members (`sprint: paseo-backend`), each through its backlog gate.
- Ideate members; independent preflight staff review before their ideation gates.
- Drive members to merge.
- Pre-cut antipattern audit by a fresh reviewer over the merged sprint, before any tag that carries it.
- Friction ledger kept current ([commander-frictions.md](commander-frictions.md)).
- Release cut (captain authorizes).

## Definition of done

Through the installed binding and `TestLivePaseoDispatchSmoke`, a real Paseo first officer:
- builds a host-neutral `--host paseo` assignment and adopts the stamped worktree;
- dispatches a fresh Paseo worker (`codex/gpt-6-luna` in CI, overridable to `antigravity/gemini-4-neon` locally) and verifies its code and split-root state commits with notifications off;
- archives the verified worker, and adopts a running worker across a first-officer restart without spawning a second one;
- places each worker predictably: a stage without a worktree in the dispatching first officer's own workspace, a worktree stage in one hidden workspace per task, never in another session's workspace;
- starts each worker in a mode its provider supports, following the front door (bypass when sandboxed, auto when not, the captain's override wins), and a Pi worker starts with no mode;
- dispatches workers that load the ensign skill on a host with no skill loader for it, and write a canonical stage report on the first try;
- needs no hand-written note in the assignment for any of the above.

## Related work outside this sprint

- **Upstream Paseo launch-wrapper hook & `paseo-safehouse`:** `task/launch-wrap-hook` (`9f9f39ce1` in `paseo`) + `plugin-provider-sandbox` (`0ff8d55` in `paseo-safehouse`, plus follow-up `symlinked-daemon-home`) enable Safehouse-wrapped `antigravity` workers without `safehouse-*` entries. Until merged to production, `antigravity` workers require the test daemon build; `codex/gpt-6-luna` runs on production Paseo today.
- **Paseo-side findings (resolved):** `modeId=auto` returned `full-access` because `paseo-safehouse` (`server/service.ts`) intentionally forces `full-access` / `danger-full-access` for wrapped Codex sessions (Codex cannot nest macOS Seatbelt inside Safehouse).
- **Antigravity skill freshness:** `~/.gemini/config/plugins/spacedock/` can drift behind the `spacedock` binary; keep `agy` skills aligned via `~/.agents/skills` / `spacedock install` / `paseo-spacedock`.
- **`dispatch build` / FO boot guards:** general Spacedock hardening outside this sprint.
- **Remote workers (`serverId`) & child-to-parent questions:** deferred until the local lane and its live E2E test are proven in daily use (and until Paseo ships a parent-only daemon ACL).

## Out of scope

- Remote workers (`serverId`) and expiring remote push credentials (deferred).
- Child-to-parent mid-run questions (blocked on Paseo parent-only daemon ACL).
- Worker reuse across stages.
- Fake ACP stub servers or Paseo version-pinning machinery.
- Several first officers on one workflow, or leases.
- Direct per-host Antigravity CLI support (`27a` / `agy-runtime-support`, superseded and archived).
