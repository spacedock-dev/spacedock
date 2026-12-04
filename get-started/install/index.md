---
title: "Installation"
description: "Your agents are waiting on you. Spacedock brings you the calls that need you, keeps your agents on the goal, and lets you decide in one place."
doc_version: "0.20.2"
last_updated: "2026-12-04 08:56:26"
---

# Installation

Spacedock works with Claude Code and Codex.

## Install Spacedock

`brew trust spacedock-dev/tap brew install --cask spacedock-dev/tap/spacedock` copy

`curl -fsSL https://raw.githubusercontent.com/spacedock-dev/spacedock/main/install.sh | sh export PATH="${SPACEDOCK_INSTALL_DIR:-$HOME/.local/bin}:$PATH"` copy

The installer looks up releases at `spacedock.md` with User-Agent `spacedock-install/<version|unknown> (<os>; <arch>[; ci][; internal])`. The version identifies the installed Spacedock binary. If the version probe fails or takes more than two seconds, the installer uses `unknown`. The installer uses GitHub directly if the route fails or takes more than five seconds.

PostHog counts each lookup without the caller's IP address. Plausible uses the caller's IP address to count the lookup but does not store it. CI lookups are not counted. The installer adds `; ci` when `CI` is `1`, `true`, `yes`, or `on`, regardless of case or surrounding whitespace. Set `SPACEDOCK_INTERNAL=1` to add `; internal`.

## Set up your agent

`spacedock install --host claude` copy

Run `/reload-plugins` or start a new session.

`spacedock install --host codex` copy

Start a new session.

Add `--verbose` to see which host operation is running and how long each operation took. The timing lines go to stderr. They cover host setup and its checks, starting after the Spacedock binary is available.

## Confirm setup

`spacedock doctor` copy

In Codex, run `spacedock doctor --host codex`. Follow the instructions in the doctor output.

## Keep it up to date

Run `spacedock update` to update your installed programs and plugins. On Homebrew, it can repair an installed Compass program and its plugins when all participating managers offer the same stable release. If a prerequisite is missing, it tells you what it kept and why. If a step fails after an update, it shows the installed versions. Correct the reported problem and run `spacedock update` again.

Upgrade Spacedock itself with `brew upgrade --cask spacedock` or `brew upgrade --cask spacedock@next`, according to the cask you installed.

Interactive launches check once a day for a newer Spacedock and show a hint when one is available. The check asks `spacedock.md`, which redirects to GitHub's releases API. Neither request carries an identifier in its URL or headers, though both servers see the connecting IP address like any request. Use `--no-update-check` on `claude`, `codex` or `pi`, or set `SPACEDOCK_NO_UPDATE_CHECK=1`, to skip it.

[Your first review](../../review/use/).

## Sitemap

- [Documentation home](/docs/)
