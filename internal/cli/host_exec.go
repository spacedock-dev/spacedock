// ABOUTME: Production hostOps — resolves the installed plugin manifest via
// ABOUTME: `claude/codex plugin list --json`, spawns the host, and shells installs.
package cli

import (
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
)

// execHost backs hostOps with the real host CLIs and process exec.
type execHost struct{ installProgress *installProgress }

var _ hostOps = execHost{}

// pluginListEntry is the subset of `<host> plugin list --json` this binary
// reads: the `plugin@marketplace` id, the resolved install path, and whether the
// plugin is enabled in the host. (Observed schema: the entry carries `id`, not
// separate name/marketplace fields; `enabled` is distinct from `installPath` —
// an installed plugin can be present-but-disabled.)
type pluginListEntry struct {
	ID          string `json:"id"`
	PluginID    string `json:"pluginId"`
	Version     string `json:"version"`
	InstallPath string `json:"installPath"`
	Installed   bool   `json:"installed"`
	Enabled     bool   `json:"enabled"`
	Scope       string `json:"scope"`
}

// PluginInventory normalizes the host's JSON listing for doctor.
func (execHost) PluginInventory(host string) ([]pluginInventoryEntry, error) {
	out, err := exec.Command(host, "plugin", "list", "--json").CombinedOutput()
	if err != nil {
		return nil, fmt.Errorf("%s plugin list --json: %w (%s)", host, err, strings.TrimSpace(string(out)))
	}
	return parsePluginInventory(host, out)
}

func parsePluginInventory(host string, data []byte) ([]pluginInventoryEntry, error) {
	entries, err := parseHostPluginList(host, data)
	if err != nil {
		return nil, err
	}
	inventory := make([]pluginInventoryEntry, 0, len(entries))
	for _, entry := range entries {
		inventory = append(inventory, pluginInventoryEntry{entry.ID, entry.Version, entry.Installed, entry.Enabled})
	}
	return inventory, nil
}

func parseHostPluginList(host string, data []byte) ([]pluginListEntry, error) {
	var raw []pluginListEntry
	switch host {
	case "claude":
		if err := json.Unmarshal(data, &raw); err != nil {
			return nil, fmt.Errorf("parse claude plugin list --json: %w", err)
		}
	case "codex":
		var envelope struct {
			Installed []pluginListEntry `json:"installed"`
		}
		if err := json.Unmarshal(data, &envelope); err != nil {
			return nil, fmt.Errorf("parse codex plugin list --json: %w", err)
		}
		if envelope.Installed == nil {
			return nil, fmt.Errorf("parse codex plugin list --json: missing installed inventory")
		}
		raw = envelope.Installed
	default:
		return nil, fmt.Errorf("plugin inventory is unsupported for host %q", host)
	}
	for i := range raw {
		entry := &raw[i]
		if host == "claude" {
			entry.Installed = entry.InstallPath != ""
		} else {
			entry.ID = entry.PluginID
		}
	}
	return raw, nil
}

// ResolveManifest returns the installed spacedock@spacedock plugin manifest path
// for host, or "" (no error) when no plugin is installed. The two hosts resolve
// differently: Claude reports an installPath in `claude plugin list --json`;
// Codex's `plugin list --json` carries no install path (only an installed flag,
// different schema), so the Codex path confirms the install via the text listing
// and resolves the manifest under the deterministic Codex plugin cache.
func (e execHost) ResolveManifest(host string) (string, error) {
	if host == "codex" {
		return e.resolveCodexManifest()
	}
	return e.resolveClaudeManifest(host)
}

// resolveClaudeManifest shells `claude plugin list --json`, finds the channel's
// plugin id (`spacedock@spacedock` stable / `spacedock@spacedock-edge` edge — the
// binary's devBranch selects it), and returns <installPath>/.claude-plugin/
// plugin.json. Returns "" (no error) when the host reports no matching install or
// no installPath. Matching the channel id (not the hardcoded stable id) is what
// lets an edge binary recognize/refresh an installed edge plugin.
func (execHost) resolveClaudeManifest(host string) (string, error) {
	out, err := exec.Command(host, "plugin", "list", "--json").Output()
	if err != nil {
		return "", fmt.Errorf("%s plugin list --json: %w", host, err)
	}
	var entries []pluginListEntry
	if err := json.Unmarshal(out, &entries); err != nil {
		return "", fmt.Errorf("parse %s plugin list --json: %w", host, err)
	}
	id := channelPluginID(devBranch)
	for _, e := range entries {
		if e.ID == id {
			if e.InstallPath == "" {
				return "", nil
			}
			return filepath.Join(e.InstallPath, manifestSubpath(host)), nil
		}
	}
	return "", nil
}

// resolveCodexManifest confirms an installed spacedock plugin id via the text
// `codex plugin list` and resolves the manifest under the Codex plugin cache.
// TWO ids are checked, in this order: `codexLocalPluginID`
// (`spacedock@spacedock-local`, the --plugin-dir dev install, devBranch-
// independent by design — see installCodexLocalPluginDir) first, then the
// channel's own id (`spacedock@spacedock` stable / `spacedock@spacedock-edge`
// edge — the binary's devBranch selects it). Without checking the local id, a
// --plugin-dir install would resolve to NoPluginFound here (the gate reads only
// the channel id), and resolveHealableGate would then try to auto-install the
// real channel plugin on top of a working dev install. Codex's listing carries
// no install path (its `--json` form has one only for the marketplace root, not
// the cached plugin), so the deterministic cache layout is the resolver. Codex
// installs land at
// <CODEX_HOME>/plugins/cache/<marketplace>/<plugin>/<version>/.codex-plugin/plugin.json.
// Returns "" (no error) when neither id is installed or no cached manifest
// exists for the installed one yet.
func (execHost) resolveCodexManifest() (string, error) {
	out, err := exec.Command("codex", "plugin", "list").CombinedOutput()
	if err != nil {
		return "", fmt.Errorf("codex plugin list: %w (%s)", err, strings.TrimSpace(string(out)))
	}
	listing := string(out)
	if codexEntryInstalled(listing, codexLocalPluginID) {
		return codexLocalCacheManifest()
	}
	if !codexEntryInstalled(listing, channelPluginID(devBranch)) {
		return "", nil
	}
	return codexCacheManifest()
}

// codexCacheManifest resolves the channel's cached manifest under the Codex plugin
// cache: <CODEX_HOME>/plugins/cache/<marketplace>/spacedock/<version>/.codex-plugin/
// plugin.json, where <marketplace> is the channel marketplace name (`spacedock`
// stable / `spacedock-edge` edge) and the entry dir is always `spacedock`. It picks
// the semver-greatest version dir and returns that manifest path, or "" (no error)
// when no cached manifest exists yet (absent cache root, no version dir, or the
// manifest file is missing).
func codexCacheManifest() (string, error) {
	return codexCacheManifestAt(channelMarketplace(devBranch), channelEntry(devBranch))
}

// codexLocalCacheManifest is codexCacheManifest's --plugin-dir counterpart: the
// dedicated local marketplace name (devBranch-independent), entry always
// `spacedock`.
func codexLocalCacheManifest() (string, error) {
	return codexCacheManifestAt(codexLocalMarketplaceName, "spacedock")
}

// codexCacheManifestAt resolves the cached manifest under
// <CODEX_HOME>/plugins/cache/<marketplace>/<entry>/, picking the semver-greatest
// version dir. Returns "" (no error) when no cached manifest exists yet (absent
// cache root, no version dir, or the manifest file is missing).
func codexCacheManifestAt(marketplace, entry string) (string, error) {
	cacheRoot := filepath.Join(codexHome(), "plugins", "cache", marketplace, entry)
	versionDir, err := latestVersionDir(cacheRoot)
	if err != nil || versionDir == "" {
		return "", nil
	}
	manifest := filepath.Join(versionDir, manifestSubpath("codex"))
	if _, statErr := os.Stat(manifest); statErr != nil {
		return "", nil
	}
	return manifest, nil
}

// codexEntryInstalled reports whether the `codex plugin list` text output marks
// the given plugin id as installed. The listing renders a column-aligned table
// (PLUGIN STATUS VERSION PATH header) with one space-padded row per plugin as
// `<id>  <status>  <ver>  <path>`, where an installed row's status is
// `installed,` (or `installed`) and a not-installed row's is `not installed`.
// (Older codex rendered the status in parens — `<id> (installed[, enabled])` —
// which this still tolerates.) The match is field-based: the id must be a
// whitespace-delimited field, and the next field, stripped of surrounding `()`
// and a trailing `,`, must equal `installed` exactly. Field equality (not a
// substring scan) rejects a marketplace PATH cell that contains the bare
// marketplace word; reading the next field rejects `not installed`.
func codexEntryInstalled(listing, id string) bool {
	for _, line := range strings.Split(listing, "\n") {
		fields := strings.Fields(line)
		for i, f := range fields {
			if f != id {
				continue
			}
			if i+1 < len(fields) && strings.Trim(fields[i+1], "(),") == "installed" {
				return true
			}
		}
	}
	return false
}

// codexHome returns the Codex config/cache root: $CODEX_HOME when set, else
// ~/.codex (matching the Codex CLI's own resolution).
func codexHome() string {
	if h := os.Getenv("CODEX_HOME"); h != "" {
		return h
	}
	home, err := os.UserHomeDir()
	if err != nil {
		return ".codex"
	}
	return filepath.Join(home, ".codex")
}

// latestVersionDir returns the semver-greatest immediate subdirectory of root
// (the installed plugin's version dir). Returns "" (no error) when root is absent
// or has no subdirectories. Codex installs a single version, but a stale cache
// may hold several; a semver compare picks the most recent install — a lexical
// compare would wrongly order `0.10.0` before `0.9.0`.
func latestVersionDir(root string) (string, error) {
	entries, err := os.ReadDir(root)
	if err != nil {
		if os.IsNotExist(err) {
			return "", nil
		}
		return "", err
	}
	latest := ""
	for _, e := range entries {
		if e.IsDir() && (latest == "" || compareVersion(e.Name(), latest) > 0) {
			latest = e.Name()
		}
	}
	if latest == "" {
		return "", nil
	}
	return filepath.Join(root, latest), nil
}

// compareVersion orders dotted plugin version names (e.g. `0.12.1`) numerically
// per component, so `0.10.0` sorts after `0.9.0`. It returns -1, 0, or 1. A
// component that does not parse as an integer falls back to a lexical compare of
// that component, so non-numeric names still order deterministically.
func compareVersion(a, b string) int {
	as, bs := strings.Split(a, "."), strings.Split(b, ".")
	for i := 0; i < len(as) || i < len(bs); i++ {
		var av, bv string
		if i < len(as) {
			av = as[i]
		}
		if i < len(bs) {
			bv = bs[i]
		}
		an, aerr := strconv.Atoi(av)
		bn, berr := strconv.Atoi(bv)
		if aerr == nil && berr == nil {
			if an != bn {
				if an < bn {
					return -1
				}
				return 1
			}
			continue
		}
		if av != bv {
			if av < bv {
				return -1
			}
			return 1
		}
	}
	return 0
}

// manifestSubpath returns the per-host manifest location under an install root.
func manifestSubpath(host string) string {
	if host == "codex" {
		return filepath.Join(".codex-plugin", "plugin.json")
	}
	return filepath.Join(".claude-plugin", "plugin.json")
}

// channelEntry is the marketplace ENTRY name the binary installs. It is always
// `spacedock` — equal to the plugin's own plugin.json `name` — on every channel,
// because the host (codex confirmed, claude by construction) rejects a marketplace
// entry whose name differs from the manifest name. The channel is NOT the entry
// name; it is the marketplace name (see channelMarketplace).
func channelEntry(devBranch string) string {
	return "spacedock"
}

// channelMarketplace maps the binary's devBranch stamp to the marketplace NAME the
// channel resolves from: a stable binary (devBranch=main) resolves the `spacedock`
// marketplace; an edge binary (any other devBranch, e.g. next) resolves
// `spacedock-edge`. The standalone marketplace repo exposes both names as distinct
// marketplace.json sources, each with the single `spacedock` entry pinned to that
// channel's version (stable to a release tag, edge tracking next HEAD). Encoding
// the channel here — not in the entry name — keeps the entry equal to the manifest
// `name`, so the host name-match passes on both channels.
func channelMarketplace(devBranch string) string {
	if devBranch == "main" {
		return "spacedock"
	}
	return "spacedock-edge"
}

// channelPluginID is the `<entry>@<marketplace>` plugin id for the channel devBranch
// selects: `spacedock@spacedock` (stable) or `spacedock@spacedock-edge` (edge). The
// entry (before the `@`) is always `spacedock`; the suffix is the channel
// marketplace NAME (the marketplace.json `name`).
func channelPluginID(devBranch string) string {
	return channelEntry(devBranch) + "@" + channelMarketplace(devBranch)
}

// codexLocalMarketplaceName is the FIXED marketplace name a codex `--plugin-dir`
// dev install registers under — distinct from either real channel's marketplace
// name (`spacedock` / `spacedock-edge`) and independent of the binary's
// devBranch. A dedicated name removes, by construction, the collision a shared
// channel name used to create: codex refuses `plugin marketplace add` when a
// name is already registered from a DIFFERENT source (measured live: exit 1,
// "already added from a different source; remove it before adding this
// source"), which a real channel install (git source) and a local dev install
// (a staged local path) would otherwise both trip over the SAME channel name.
// Captain-ruled fix, option (c) — see the entity's "Design change" note.
const codexLocalMarketplaceName = "spacedock-local"

// codexLocalPluginID is the plugin id a codex `--plugin-dir` dev install always
// answers to, on every channel — the entry stays `spacedock` (equal to the
// manifest name, same as every channel); only the marketplace name is
// dedicated.
const codexLocalPluginID = "spacedock@" + codexLocalMarketplaceName

// otherChannelMarketplace returns the marketplace NAME of the Spacedock channel
// devBranch does NOT select — the sibling channel a codex install must also stay
// clear of (Codex's skill namespace is global, so both channels cannot resolve
// at once; see codexInstallArgvSequence).
func otherChannelMarketplace(devBranch string) string {
	if devBranch == "main" {
		return "spacedock-edge"
	}
	return "spacedock"
}

// channelMarketplaceSource is the marketplace add source the channel installs from:
// a stable binary (devBranch=main) installs from the bare repo `spacedock-dev/marketplace`,
// whose root marketplace.json is named `spacedock`; an edge binary (any other devBranch)
// installs from `spacedock-dev/marketplace@edge`, the `edge` branch whose root
// marketplace.json is named `spacedock-edge`. The `@edge` ref is what makes the host
// register a marketplace NAMED `spacedock-edge`, so the channel id `spacedock@spacedock-edge`
// then resolves — a bare-source add registers `spacedock` and the edge id lookup fails.
// An explicit SPACEDOCK_MARKETPLACE_SOURCE override (marketplaceSource != the production
// default) replaces the source verbatim on every channel: the operator's chosen
// local/alternate marketplace is already the complete marketplace they want, so no
// channel ref is appended.
func channelMarketplaceSource(devBranch string) string {
	if marketplaceSource != defaultMarketplaceSource {
		return marketplaceSource
	}
	if devBranch == "main" {
		return marketplaceSource
	}
	return marketplaceSource + "@edge"
}

// Launch spawns argv as a child and stays resident as its parent: the launcher
// inherits the real terminal (interactive `claude --agent …`), forwards
// externally-targeted signals while letting terminal signals reach the host
// through the shared foreground process group, waits, and returns the host's
// propagated exit code. The host is NOT placed in its own process group (no
// Setpgid), so it owns the controlling TTY and the kernel delivers
// terminal-generated signals to it directly. The returned int is the host's exit
// code (signal-death rendered as 128+signum on unix); a non-nil error is a
// *launch* failure (host binary not found, fork failure), never a non-zero host
// exit.
func (execHost) Launch(argv []string, env []string) (int, error) {
	bin, err := exec.LookPath(argv[0])
	if err != nil {
		return 1, err
	}
	cmd := exec.Command(bin, argv[1:]...)
	cmd.Stdin = os.Stdin
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr
	cmd.Env = env
	// Arm signal handling BEFORE Start so no terminal signal races the launcher's
	// default disposition (a default SIGINT would kill the launcher before the
	// host is even up); a signal arriving during fork/exec queues on the buffered
	// channel. Begin forwarding only AFTER Start returns, so the go-statement that
	// spawns the pump carries a happens-before edge from Start's write of
	// cmd.Process to the goroutine's read of it (forwarding before that edge would
	// race Start's write). Unix-only; both are no-ops on other platforms.
	forward, stop := forwardHostSignals(cmd)
	defer stop()
	if err := cmd.Start(); err != nil {
		return 1, err
	}
	forward()
	waitErr := cmd.Wait()
	return hostExitCode(cmd.ProcessState, waitErr), nil
}

// installStep is one entry in the install upgrade sequence: an argv to pass to
// the host CLI and a per-step tolerateExit flag. When tolerateExit is true,
// Install treats a non-zero exit as recoverable (appends output, continues);
// otherwise the non-zero exit aborts Install with a wrapped error. The flag is
// co-located with the argv so the tolerance decision is visible to tests via
// installArgvSequence rather than hidden in Install's control flow.
type installStep struct {
	operation    string
	argv         []string
	tolerateExit bool
	reportExit   bool
	ifInstalled  string
	afterFailure bool // run only if the preceding command failed
}

// retiredRouteAID is the retired route-A plugin id from round 1's collapse (the
// entry-name shape `spacedock-edge@spacedock`, superseded by the channel-in-
// marketplace-name shape `spacedock@spacedock-edge` / `spacedock@spacedock`). Its
// migration step below is unconditional (not gated by devBranch) because a
// route-A holder needs migrating on any subsequent claude install/heal run,
// stable or edge — round 1's AC-4.
const retiredRouteAID = "spacedock-edge@spacedock"

// installArgvSequence gives the commands that `Install` runs for claude. No step
// uses `plugin marketplace remove`. That command names a marketplace which also
// holds unrelated plugins, and probe 1 measured that it uninstalls all of them.
//
// The sibling and retired uninstalls come before the marketplace add. Claude tracks
// an installed plugin through its marketplace record, so a removed record leaves the
// uninstall with nothing to act on. The sibling uninstall keeps one channel on the
// host. Both channels use the entry name `spacedock` and the same skill names. If
// both stay installed, the plugin that serves is unpredictable. The channel's own
// uninstall comes after the add, so an add Claude refuses leaves that plugin installed.
//
// The cleanup steps are tolerated. Claude exits 1 on a fresh box and on an
// already-current source. No stable stderr shape separates those cases from a real
// failure. An absent sibling alone gives two different non-zero shapes. The pinning
// steps stay fail-fast, because they report a broken install.
func installArgvSequence(source, devBranch string, fresh bool) []installStep {
	id := channelPluginID(devBranch)
	steps := []installStep{
		uninstallStep("other-channel Spacedock", "spacedock@"+otherChannelMarketplace(devBranch)),
		uninstallStep("retired Spacedock", retiredRouteAID),
		{operation: "marketplace add", argv: []string{"plugin", "marketplace", "add", source}},
		{operation: "marketplace refresh", argv: []string{"plugin", "marketplace", "update", channelMarketplace(devBranch)}, tolerateExit: true, afterFailure: fresh},
		uninstallStep("current-channel Spacedock", id),
		{operation: "Spacedock plugin install", argv: []string{"plugin", "install", id}},
	}
	if addsExtensionMarketplace(devBranch) {
		steps = append(steps,
			installStep{operation: "extension marketplace add", argv: []string{"plugin", "marketplace", "add", extensionMarketplaceSource()}, tolerateExit: true, reportExit: true},
			installStep{operation: "extension marketplace refresh", argv: []string{"plugin", "marketplace", "update", extensionMarketplace}, tolerateExit: true},
		)
	}
	for _, ext := range extensions {
		extID := extensionPluginID(ext.name)
		// Claude's `plugin install` does nothing for an installed plugin, hence the update.
		steps = append(steps,
			uninstallStep(ext.name+" edge", edgeCopyID(ext.name)),
			installStep{operation: ext.name + " plugin install", argv: []string{"plugin", "install", extID}, tolerateExit: true},
			installStep{operation: ext.name + " plugin update", argv: []string{"plugin", "update", extID}, tolerateExit: true, reportExit: true, afterFailure: fresh},
		)
	}
	return steps
}

func uninstallStep(name, id string) installStep {
	return installStep{operation: name + " plugin removal", argv: []string{"plugin", "uninstall", id}, tolerateExit: true, reportExit: true, ifInstalled: id}
}

// codexInstallArgvSequence is the codex analog of installArgvSequence: no step
// ever spells `plugin marketplace remove` either (codex cascades the same
// dependent-uninstall harm as claude on that command, probe 1 — measured against
// the captain's real codex config, which has `subspace@spacedock` installed
// alongside Spacedock). Codex's global skill namespace still means every
// Spacedock provider must be exclusive, so exclusivity is carried entirely by
// `plugin remove` (content-level, not marketplace-level): remove the sibling
// channel's plugin (tolerated — channel exclusivity), the selected channel's own
// plugin (tolerated — cache hygiene: without this, stale version dirs accumulate
// under the cache and latestVersionDir's fallback can misorder them), AND the
// dedicated `--plugin-dir` dev id (tolerated — the round-trip case: a captain who
// used `--plugin-dir` and now runs a normal channel install must not end up with
// both `spacedock@spacedock-local` and the channel id installed at once, or
// $spacedock:* resolves ambiguously; see codexPluginDirInstallArgvSequence for
// the reverse direction). The marketplace add carries the source
// channelMarketplaceSource resolved (no `--ref` flag — any channel ref is part of
// the source string): the bare repo for stable (root marketplace.json named
// `spacedock`), `<repo>@edge` for edge (the `edge` branch whose root
// marketplace.json is named `spacedock-edge`, so the add registers
// `spacedock-edge` and the channel id `spacedock@spacedock-edge` resolves) —
// fail-fast, the real-failure backstop. `plugin marketplace upgrade` re-pins the
// snapshot non-destructively (probe 4; tolerated — a local-path source errors
// harmlessly at exit 0, still tolerated for forward safety). The entry is always
// `spacedock`; the version pin lives in the marketplace manifest. `plugin add`
// unconditionally re-clones content (probe 8) and stays fail-fast.
func codexInstallArgvSequence(source, devBranch string) []installStep {
	id := channelPluginID(devBranch)
	steps := []installStep{
		{operation: "other-channel Spacedock plugin removal", argv: []string{"plugin", "remove", "spacedock@" + otherChannelMarketplace(devBranch)}, tolerateExit: true},
		{operation: "current-channel Spacedock plugin removal", argv: []string{"plugin", "remove", id}, tolerateExit: true},
		{operation: "local Spacedock plugin removal", argv: []string{"plugin", "remove", codexLocalPluginID}, tolerateExit: true},
		{operation: "marketplace add", argv: []string{"plugin", "marketplace", "add", source}},
		{operation: "marketplace refresh", argv: []string{"plugin", "marketplace", "upgrade", channelMarketplace(devBranch)}, tolerateExit: true},
		{operation: "Spacedock plugin install", argv: []string{"plugin", "add", id}},
	}
	if addsExtensionMarketplace(devBranch) {
		steps = append(steps,
			installStep{operation: "extension marketplace add", argv: []string{"plugin", "marketplace", "add", extensionMarketplaceSource()}, tolerateExit: true, reportExit: true},
			installStep{operation: "extension marketplace refresh", argv: []string{"plugin", "marketplace", "upgrade", extensionMarketplace}, tolerateExit: true},
		)
	}
	// Codex's `plugin add` on an installed plugin moves it to the listing's version,
	// so the same step installs and updates.
	for _, ext := range extensions {
		steps = append(steps,
			installStep{operation: ext.name + " edge plugin removal", argv: []string{"plugin", "remove", edgeCopyID(ext.name)}, tolerateExit: true},
			installStep{operation: ext.name + " plugin install", argv: []string{"plugin", "add", extensionPluginID(ext.name)}, tolerateExit: true, reportExit: true},
		)
	}
	return steps
}

// extensionMarketplace is the marketplace every extension plugin installs from, on
// every channel: each extension's own release keeps its listing there current.
const extensionMarketplace = "spacedock"

// addsExtensionMarketplace is false on stable, where the channel marketplace is the
// extension marketplace: adding it again from another source would re-point it, and
// Codex refuses.
func addsExtensionMarketplace(devBranch string) bool {
	return len(extensions) > 0 && channelMarketplace(devBranch) != extensionMarketplace
}

func extensionPluginID(name string) string {
	return name + "@" + extensionMarketplace
}

// edgeCopyID is the id an extension plugin had when the edge marketplace listed it.
// A machine that installed that copy keeps it beside the spacedock one unless
// removed first; the removal is tolerated because a clean machine has none.
func edgeCopyID(name string) string {
	return name + "@spacedock-edge"
}

// codexPluginDirInstallArgvSequence is the `--plugin-dir` dev-install analog of
// codexInstallArgvSequence, targeting the dedicated codexLocalMarketplaceName
// instead of a real channel. Because the local marketplace's name never
// collides with either real channel's name (unlike the pre-fix shape, which
// borrowed channelMarketplace(devBranch)), no step here — or in
// codexInstallArgvSequence above — ever needs a conditional `marketplace
// remove`: a real channel install and a local dev install can never contend for
// the same marketplace registration, so the "no install step ever removes a
// marketplace" rule holds with NO exception. Plugin-level exclusivity still
// applies (codex's skill namespace is global): remove BOTH real channel ids
// (tolerated) plus any prior local install (tolerated — cache hygiene, same
// reasoning as codexInstallArgvSequence's own-channel remove) before
// add/upgrade/install under the local name.
func codexPluginDirInstallArgvSequence(source string) []installStep {
	return []installStep{
		{operation: "stable Spacedock plugin removal", argv: []string{"plugin", "remove", "spacedock@spacedock"}, tolerateExit: true},
		{operation: "edge Spacedock plugin removal", argv: []string{"plugin", "remove", "spacedock@spacedock-edge"}, tolerateExit: true},
		{operation: "local Spacedock plugin removal", argv: []string{"plugin", "remove", codexLocalPluginID}, tolerateExit: true},
		{operation: "marketplace add", argv: []string{"plugin", "marketplace", "add", source}},
		{operation: "local marketplace refresh", argv: []string{"plugin", "marketplace", "upgrade", codexLocalMarketplaceName}, tolerateExit: true},
		{operation: "local Spacedock plugin install", argv: []string{"plugin", "add", codexLocalPluginID}},
	}
}

// Install shells the host plugin upgrade sequence (cleanup/refresh-then-pin) for
// claude or codex, returning combined output. Each host uses its own verb
// vocabulary (claude `uninstall`/`install`; codex `remove`/`add`), supplied by
// installArgvSequence / codexInstallArgvSequence; devBranch selects the channel
// entry both install. Neither sequence ever spells `plugin marketplace remove` —
// the cleanup/refresh steps are tolerated (their non-zero exits on a fresh-box or
// already-current case are appended to combined output and the loop continues);
// the pinning steps (marketplace add, plugin install/add) are fail-fast and
// surface real install failures.
func (e execHost) Install(host, source, devBranch string) (string, error) {
	var steps []installStep
	var installed map[string]bool
	switch host {
	case "claude":
		list := e.installProgress.start("List Claude Code user plugins before install")
		var builtinsOnly bool
		var err error
		installed, builtinsOnly, err = claudeUserPluginIDs(host)
		list.end(err, true)
		// A previously registered catalog can be stale even when it has no installed plugins.
		fresh := builtinsOnly && devBranch == "main" && source == defaultMarketplaceSource && e.claudeHasNoMarketplaces(host)
		steps = installArgvSequence(source, devBranch, fresh)
	case "codex":
		steps = codexInstallArgvSequence(source, devBranch)
	default:
		return "", fmt.Errorf("programmatic install is supported for claude and codex, not %q", host)
	}
	return e.runInstallSteps(host, steps, installed)
}

// claudeUserPluginIDs lists the ids installed at user scope, where `plugin uninstall`
// acts. A plugin whose marketplace listing is gone is still listed, with an errors
// field. The second result is true if every scope contains only bundled plugins.
// An unreadable inventory returns nil, false, and an error.
func claudeUserPluginIDs(host string) (map[string]bool, bool, error) {
	out, err := exec.Command(host, "plugin", "list", "--json").Output()
	if err != nil {
		return nil, false, err
	}
	var entries []pluginListEntry
	if err := json.Unmarshal(out, &entries); err != nil {
		return nil, false, err
	}
	if entries == nil {
		return nil, false, fmt.Errorf("Claude Code plugin inventory is null")
	}
	ids := map[string]bool{}
	builtinsOnly := true
	for _, e := range entries {
		// Claude includes its bundled plugins even in a brand-new profile.
		if !strings.HasSuffix(e.ID, "@builtin") || e.InstallPath != "" {
			builtinsOnly = false
		}
		if e.Scope == "" || e.Scope == "user" {
			ids[e.ID] = true
		}
	}
	return ids, builtinsOnly, nil
}

func (e execHost) claudeHasNoMarketplaces(host string) bool {
	// An interrupted install may leave caches or a checkout without a registration.
	if os.Getenv("CLAUDE_CODE_PLUGIN_CACHE_DIR") != "" || os.Getenv("CLAUDE_CODE_PLUGIN_SEED_DIR") != "" {
		return false
	}
	config := os.Getenv("CLAUDE_CONFIG_DIR")
	if config == "" {
		home, err := os.UserHomeDir()
		if err != nil {
			return false
		}
		config = filepath.Join(home, ".claude")
	}
	if !filepath.IsAbs(config) {
		return false
	}
	if _, err := os.Lstat(filepath.Join(config, "plugins")); !os.IsNotExist(err) {
		return false
	}
	list := e.installProgress.start("List Claude Code marketplaces before install")
	out, err := exec.Command(host, "plugin", "marketplace", "list", "--json").Output()
	if err != nil {
		list.end(err, true)
		return false
	}
	var markets []json.RawMessage
	err = json.Unmarshal(out, &markets)
	list.end(err, true)
	return err == nil && markets != nil && len(markets) == 0
}

// InstallCodexLocalPluginDir shells the codex `--plugin-dir` dev-install
// sequence (codexPluginDirInstallArgvSequence) against source — the persistent
// local marketplace WriteCodexLocalMarketplace builds — returning combined
// output.
func (e execHost) InstallCodexLocalPluginDir(source string) (string, error) {
	return e.runInstallSteps("codex", codexPluginDirInstallArgvSequence(source), nil)
}

// runInstallSteps shells argv steps against host in order, tolerating a
// tolerateExit step's non-zero exit (appended to combined output, loop
// continues) and returning a wrapped error on a fail-fast step's non-zero exit.
// Shared by Install and InstallCodexLocalPluginDir so the loop is written once.
func (e execHost) runInstallSteps(host string, steps []installStep, installed map[string]bool) (string, error) {
	var sb strings.Builder
	var previousErr error
	for _, step := range steps {
		label := hostTitle(host) + " " + step.operation
		if installed != nil && step.ifInstalled != "" && !installed[step.ifInstalled] {
			e.installProgress.skip(label, "not installed at user scope")
			continue
		}
		if step.afterFailure && previousErr == nil {
			e.installProgress.skip(label, "preceding command succeeded")
			continue
		}
		operation := e.installProgress.start(label)
		cmd := exec.Command(host, step.argv...)
		out, err := cmd.CombinedOutput()
		previousErr = err
		operation.end(err, step.tolerateExit)
		sb.Write(out)
		if err != nil {
			if step.tolerateExit {
				if step.reportExit {
					fmt.Fprintf(&sb, "spacedock install: %s %s failed: %v", host, strings.Join(step.argv, " "), err)
					if msg := strings.TrimSpace(string(out)); msg != "" {
						sb.WriteString(": " + strings.TrimSpace(msg[strings.LastIndex(msg, "\n")+1:]))
					}
					sb.WriteString("\n")
				}
				continue
			}
			return sb.String(), fmt.Errorf("%s %s: %w", host, strings.Join(step.argv, " "), err)
		}
	}
	return sb.String(), nil
}
