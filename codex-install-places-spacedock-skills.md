---
title: spacedock install --host codex leaves Codex able to load the Spacedock skills
status: ideation
source: "CL, 2026-12-04: field report from a Pi first officer on another host; install reported success and doctor reported the plugin installed, but Codex had no Spacedock skills"
started: 2026-12-05T07:00:25Z
completed:
verdict:
score:
sprint: paseo-backend
worktree:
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
---

After `spacedock install --host codex` reports success, a Codex session on that host can load the Spacedock skills, and `spacedock doctor` fails when it cannot.

## Problem

Field report (2026-12-04, from a Pi first officer dispatching through Paseo on another host): `spacedock install --host codex` reported success and `spacedock doctor` reported the Codex plugin installed, but `~/.codex/skills` held only `cache` and `~/.codex/plugins` was empty. Codex workers on that host had no ensign skill, and improvised their Stage Report format (companion task `paseo-assignment-names-ensign-skill-path`). Only the Pi runtime had the skills.

So install and doctor disagree with what Codex can actually load. Any worker another first officer dispatches on that host repeats the problem.

## Proposed approach

{Ideation fills this in. First reproduce on a clean Codex home: what install writes, where Codex looks for plugin skills in its current version, and what doctor checks. Then make doctor check the path Codex reads, and install place the skills there (or fail).}

## Risk evidence

Backlog: field report only; not reproduced on this Mac, where `~/.codex/plugins` has a `cache` entry. The host's Codex version is unknown.

## Out of scope

The Paseo assignment's skill path (companion task); other hosts.

## Expected surface and tolerance

Estimate net LOC change: {ideation}, across {M} files.

## Acceptance criteria

Each AC names a property of the finished entity, not a stage action, and how it is verified.

**AC-1 - On a clean Codex home, `spacedock install --host codex` leaves the Spacedock skills where Codex loads them.**
Verified by: an install E2E on a fresh `CODEX_HOME`: a Codex session lists the `spacedock:ensign` skill afterwards. Falsifier: the field host's state (empty `plugins`, no skills) fails it.

**AC-2 - `spacedock doctor` fails when Codex cannot load the Spacedock skills.**
Verified by: a doctor fixture with the plugin recorded but its skill files absent: doctor exits non-zero and names the missing path.

## Test plan

{Ideation fills this in.}

### Feedback Cycles
