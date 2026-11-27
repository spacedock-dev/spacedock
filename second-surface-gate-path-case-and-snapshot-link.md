---
id: a4mftkkhm67m4kknnzhek0va
title: Close the letter-case archive path and the Markdown-link snapshot holes
status: backlog
source: "Third detached audit of second-surface-gate-decisions (2026-11-26), filed on CL's approval of its validation gate as the follow-up for two narrow holes"
group: A-second-surface-gate
started:
completed:
verdict:
score:
worktree:
issue:
pr:
mod-block:
---

`gate read --current` and the live presentation oracle give the same answer for every spelling of an archived path and for every rendering of the snapshot line, so a second surface never sees an archived review as open and a captain always sees the full digest.

## Problem

Two holes that the third detached audit reproduced on candidate `13beec7b4` of `second-surface-gate-decisions` (report `/tmp/audit3-second-surface-gate-decisions.md`, findings 1 and 2):

1. On a case-insensitive disk (macOS default), an archived entity whose path is typed with a different letter case (for example `_ARCHIVE/` or a state-root component in another case) is not classified as archived. `gate read --current` returns `state: open` and the archived review, or `state: closed` for a closed pending attempt. `internal/gates/current.go` compares the real paths from `filepath.EvalSymlinks`, which keeps the spelling it was given. No spacedock command, `archive:` reference or dispatch produces such a path; a person or a surface that types one does.
2. The live presentation oracle (`internal/ensigncycle/second_surface_gate_oracle_test.go`) accepts a `Reviewed snapshot:` line that is a Markdown link whose visible text is the Briefing id and whose destination holds the digest. The rendered line shows no digest to the captain, while the oracle returns the expected pair.

## Proposed approach

{Ideation fills this in. Candidate fixes named by the validator and the audit: compare the entity's ancestor directories with `<stateRoot>/_archive` using `os.SameFile`; require the snapshot line's id and digest as visible text, with no link syntax.}

## Risk evidence

Backlog: both holes were reproduced on the unmodified candidate by the third audit. The cycle-3 validator classified hole 1 as a deferred risk (no supported caller produces the path); the audit classified both as Material. CL approved the parent's validation gate with these two holes as this follow-up.

## Out of scope

Delivery of the parent task; the other deferred risks and polish items of the parent's audits.

## Expected surface and tolerance

Estimate net LOC change: {ideation}, across {M} files.

## Acceptance criteria

Each AC names a property of the finished entity, not a stage action, and how it is verified.

**AC-1 - Every spelling of one archived entity's path that resolves to the same file gives `attempt: null` from `gate read --current`.**
Verified by: a CLI test on a case-insensitive temporary volume or a fixture that skips where case-sensitive, with the archive directory and a state-root component in another letter case; it fails on `13beec7b4`. Falsifier: reverting to a lexical comparison of `EvalSymlinks` results.

**AC-2 - The presentation oracle rejects a snapshot line whose digest is not visible text.**
Verified by: an oracle unit test with a Markdown link carrying the digest in its destination; it passes the oracle at `13beec7b4` and fails after. Falsifier: stripping link syntax before matching.

## Test plan

{Ideation fills this in.}

### Feedback Cycles
