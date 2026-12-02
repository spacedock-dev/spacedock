---
id: me9b87pvgnqp2dbv7fskc3xn
title: The filing journey's grader matches only a real spacedock call
status: backlog
source: "Runtime Live E2E run 46843608754 (v0.29.0-pre1 candidate 6055ec015, 2026-12-02): claude-live sonnet failed TestLiveCommonFiling on a grader false positive; filed on MetaFO's approval as first officer"
started:
completed:
verdict:
score:
worktree:
issue:
pr:
mod-block:
---

The live filing journey fails only when the first officer really previews an id with `status --next-id`, so a release run is not blocked by a first officer that reads or greps text containing that flag.

## Problem

`assertFilingCommands` (`internal/ensigncycle/claude_live_runner_test.go:614-618`) fails the journey when any recorded Bash command matches `nextIDInvocation = regexp.MustCompile(`--next-id\b`)` (`internal/ensigncycle/shared_filing_test.go:46`). It matches the whole command text, not a `spacedock` invocation.

Evidence, run https://github.com/spacedock-dev/spacedock/actions/runs/46843608754, artifact `runtime-live-e2e-claude-live-claude-sonnet-5-5`, `claude-shared-scenarios/filing/claude-stream.jsonl`:
- The first officer's first command was `grep -n -i "create\|--next-id\|atomic" first-officer-shared-core.md`, a read of a reference file.
- It then filed correctly: `printf … | ${SPACEDOCK_BIN:-spacedock} new wire-the-thing; git status --short; ls; ls .spacedock-state 2>/dev/null` (the shell line exited 2 from GNU `ls` on the missing `.spacedock-state`; `spacedock new` built from 6055ec015 exits 0 on the same fixture), then `state commit` exited 0.
- It never ran `status --next-id`. The grader reported `filing-command-not-observed: filing previewed --next-id instead of using the atomic new path`, and the release run concluded failure.

## Proposed approach

{Ideation fills this in. Candidate: match `--next-id` only inside a parsed `spacedock` (or `${SPACEDOCK_BIN:-spacedock}`) invocation, the way `commandFilesViaNew` recognizes the `new` call.}

## Risk evidence

Backlog: the false positive is shown by the run above; the grader source is cited. Other journeys may use the same whole-text matching; ideation checks them.

## Out of scope

The first officer's conduct; the `v0.29.0-pre1` cut itself.

## Expected surface and tolerance

Estimate net LOC change: {ideation}, across {M} files.

## Acceptance criteria

Each AC names a property of the finished entity, not a stage action, and how it is verified.

**AC-1 - A recorded command that only mentions `--next-id` inside another program's arguments does not fail the filing grade, and a real `spacedock status --next-id` call still does.**
Verified by: a unit test of `assertFilingCommands` with the run's exact command list (grep first, then the `new` line): it passes; adding `spacedock status --next-id` makes it fail. On the current grader the first case fails. Falsifier: restoring whole-text matching.

## Test plan

{Ideation fills this in.}

### Feedback Cycles
