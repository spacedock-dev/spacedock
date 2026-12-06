package cli

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/url"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"

	"github.com/spf13/pflag"

	"github.com/spacedock-dev/spacedock/internal/pilive"
	"github.com/spacedock-dev/spacedock/internal/safehouse"
)

// piLaunchMarkerEnv is the frontdoor launch marker: runPi sets it to 1 in the
// launched child env on every launch shape and the extension gates its
// FO-bootstrap injection on it. Deliberately NOT SPACEDOCK_BIN (fo-install.md
// tells users to set that session-scoped). The wrap forwards it via --env-pass.
const piLaunchMarkerEnv = "PI_SPACEDOCK_LAUNCH"

// piLaunchTasklessEnv marks a TASKLESS frontdoor launch: no operator task argv
// and no resume passthrough — the only launch shape where nothing else
// triggers a first model request, so the extension delivers the FO bootstrap
// as a real first-turn user message via sendUserMessage (which boots the
// greet and persists it in the transcript). Env-only, like the launch marker:
// never argv text, never a returned launch string (AC-3). The value is set
// deterministically — "1" on a taskless launch, "0" otherwise — so an
// operator shell value cannot flip the gate on a taskful launch, and the
// wrap forwards the name via --env-pass alongside piLaunchMarkerEnv.
const piLaunchTasklessEnv = "PI_SPACEDOCK_LAUNCH_TASKLESS"

// piVersionFloor is the declared floor for the load-bearing pi behaviors the
// FO bootstrap mechanism rests on (context-hook injection; <available_skills>
// with absolute per-skill locations; /skill: user-input-only expansion).
// Enforced from the binary's `pi --version` only — never package paths. The
// value is the single pi-live source of truth (internal/pilive), not a copy.
const piVersionFloor = pilive.PiCodingAgentFloor

// piSkillRoutesPerPackage is the number of skill-registration routes each
// registered package contributes: the manifest's `pi.skills` scan AND the
// extension's resources_discover (which historically re-registered the same
// skills/ directory its own manifest already declares). The duplicate
// count is route-aware: packages x routes.
const piSkillRoutesPerPackage = 2

// piSpacedockPackageSource is the published install source for the Spacedock
// package. `spacedock install --host pi` runs `pi install <source>`, which
// registers the package in ~/.pi/agent/settings.json `packages` and places the
// repo in pi's package store. The dev override (--plugin-dir) replaces this with
// a local checkout path so in-tree edits are picked up without reinstall.
const piSpacedockPackageSource = "git:github.com/spacedock-dev/spacedock"

// piSpacedockPackagePin is the source installed for a channel: the ref the plugin
// marketplace resolves, which a pinned `pi update` leaves alone.
func piSpacedockPackagePin(devBranch string) string {
	if devBranch == "main" {
		return piSpacedockPackageSource + "@stable"
	}
	return piSpacedockPackageSource + "@main"
}

type piRuntimeOps interface {
	LookPath(name string) (string, error)
	Stat(path string) error
	Launch(argv []string, env []string) (int, error)
	// PiInstall runs `pi install <source>` and returns its combined output. The
	// real implementation execs `pi`; tests record the source and return canned
	// output. This is the install seam that retires Pi's check-only status.
	PiInstall(source string) (string, error)
	// PiRemove runs `pi remove <source>`. `pi install` over an installed package
	// changes nothing, even for another ref, so moving a ref takes remove then install.
	PiRemove(source string) (string, error)
	ReadExtensionListing(source string) ([]byte, error)
	// SpacedockPackageStatus reports whether the Spacedock package is registered
	// in ~/.pi/agent/settings.json `packages` and whether the ensign (and
	// first-officer) skills are discoverable via the package-root skill scan —
	// the same mechanism pi-subagents' collectSettingsPackageSkillPaths uses.
	// agentDir is the pi agent directory (~/.pi/agent or PI_CODING_AGENT_DIR);
	// home is used to resolve ~ entries.
	SpacedockPackageStatus(agentDir, home string) piPackageStatus
	// PiVersion runs the pi binary's `pi --version` — the binary-level read
	// the launcher floor is enforced from (no package paths); tests fake it.
	PiVersion() (string, error)
}

// piPackageStatus is the result of the package-registration + skill-discovery
// check that replaces the retired repo-path Stat skill checks.
type piPackageStatus struct {
	registered               bool
	ensignDiscoverable       bool
	firstOfficerDiscoverable bool
	source                   string // the settings.json packages entry for spacedock
	packageRoot              string // the resolved package root (first match wins)
	subagentsRegistered      bool   // a package named pi-subagents is in settings.json packages
	// spacedockEntries counts spacedock entries in settings.json (>1 is the
	// duplicate-registration condition); packageRoots lists every spacedock
	// root in settings order — the first is the winner (first-match scan).
	spacedockEntries int
	packageRoots     []string
}

type execPiRuntimeOps struct{}

func (execPiRuntimeOps) LookPath(name string) (string, error) { return exec.LookPath(name) }
func (execPiRuntimeOps) Stat(path string) error               { _, err := os.Stat(path); return err }
func (execPiRuntimeOps) Launch(argv []string, env []string) (int, error) {
	return execHost{}.Launch(argv, env)
}

// resolveFnmMultishellPi resolves a looked-up `pi` path that lives under fnm's
// per-shell multishell symlink farm to its stable node-installation bin, so the
// launched argv[0] points at a path fnm never tears down. fnm creates
// `~/.local/state/fnm_multishells/<pid>_<ts>/bin` per shell and unlinks the
// `<pid>_<ts>` symlink on shell exit; between Go's LookPath and the child Node's
// Module._resolveFilename (milliseconds later) a sibling shell exiting can
// ENOENT the multishell path. The stable install bin's parent
// (`~/.local/share/fnm/node-versions/<ver>/installation/bin`) is a real dir fnm
// never tears down. lookedUp is the result of ops.LookPath("pi"). On any miss,
// resolution failure, or when lookedUp is already the stable path, it returns
// ("", false) so runPi leaves argv[0] untouched (no regression).
func resolveFnmMultishellPi(lookedUp string) (stable string, ok bool) {
	if !strings.Contains(lookedUp, "/fnm_multishells/") {
		return "", false
	}
	binDir := filepath.Dir(lookedUp)
	stableDir, err := filepath.EvalSymlinks(binDir)
	if err != nil {
		return "", false
	}
	stable = filepath.Join(stableDir, "pi")
	if _, err := os.Lstat(stable); err != nil {
		return "", false
	}
	if stable == lookedUp {
		return "", false
	}
	return stable, true
}

// fnmStableSandboxDir computes the safehouse --add-dirs grant that makes the
// sandbox see the stable `pi` Node is handed under wrap, so the sandboxed launch
// resolves and loads the script + its hoisted deps (feedback cycle 2). The
// stable `pi` is a symlink chain: installation/bin/pi ->
// installation/lib/node_modules/@earendil-works/pi-coding-agent/dist/cli.js,
// and in a dev-link (npm link) install @earendil-works/pi-coding-agent is ITSELF
// a symlink out to a monorepo (e.g. ~/git/pi-mono/packages/coding-agent). So the
// real script escapes the fnm installation, and granting just the bin dir (or
// the installation) is insufficient — Node must traverse the chain AND require
// the package's runtime deps, which are hoisted to a workspace/dep root's
// node_modules. realScript is filepath.EvalSymlinks(stable) (the real cli.js).
// Walk up from its dir; grant the first ancestor that (a) contains a node_modules
// dir AND (b) is a workspace root (package.json with a `workspaces` key) — that
// is the dep-hoist root for the script. If no workspace root is found, grant the
// HIGHEST ancestor containing node_modules (the top of the node_modules-bearing
// subtree — the normal `npm i -g` case lands on installation/lib, which covers
// the pi package + all its deps). Returns "" on failure so runPi omits the grant
// (never blocks the launch). Targeted — grants pi's actual code+dep tree, not
// the whole filesystem.
func fnmStableSandboxDir(stable string) string {
	realScript, err := filepath.EvalSymlinks(stable)
	if err != nil || realScript == "" {
		return ""
	}
	dir := filepath.Dir(realScript)
	var highestNodeModules string
	for {
		if info, err := os.Stat(filepath.Join(dir, "node_modules")); err == nil && info.IsDir() {
			if isWorkspaceRoot(dir) {
				return dir
			}
			highestNodeModules = dir
		}
		parent := filepath.Dir(dir)
		if parent == dir {
			break
		}
		dir = parent
	}
	return highestNodeModules
}

// isWorkspaceRoot reports whether dir carries a package.json with a `workspaces`
// key (the monorepo/workspace root signal). A missing or null workspaces entry
// does not count.
func isWorkspaceRoot(dir string) bool {
	data, err := os.ReadFile(filepath.Join(dir, "package.json"))
	if err != nil {
		return false
	}
	var pkg struct {
		Workspaces json.RawMessage `json:"workspaces"`
	}
	if err := json.Unmarshal(data, &pkg); err != nil {
		return false
	}
	ws := strings.TrimSpace(string(pkg.Workspaces))
	return ws != "" && ws != "null"
}

func (execPiRuntimeOps) PiInstall(source string) (string, error) {
	out, err := exec.Command("pi", "install", source).CombinedOutput()
	return string(out), err
}

func (execPiRuntimeOps) PiRemove(source string) (string, error) {
	out, err := exec.Command("pi", "remove", source).CombinedOutput()
	return string(out), err
}

func (execPiRuntimeOps) SpacedockPackageStatus(agentDir, home string) piPackageStatus {
	return piSpacedockPackageStatus(agentDir, home)
}

func (execPiRuntimeOps) PiVersion() (string, error) {
	out, err := exec.Command("pi", "--version").Output()
	return string(out), err
}

type piRuntimeConfig struct {
	repoRoot              string // dev-override only: --plugin-dir / SPACEDOCK_REPO_ROOT
	packageRoot           string
	intercomPackageRoot   string
	extensionPath         string
	intercomBridgePath    string
	subagentsSkill        string
	authPath              string
	openAIAPIKey          string
	sessionDir            string
	agentDir              string
	home                  string
	pluginDirSource       string
	packageRootSource     string
	intercomPackageSource string
	authPathSource        string
	sessionDirSource      string
}

type piCheckResult struct {
	piBinOK                   bool
	piBin                     string
	authOK                    bool
	extensionOK               bool
	subagentsSkillOK          bool
	subagentsIntercomBridgeOK bool
	intercomPackageOK         bool
	intercomSkillOK           bool
	spacedockPackageOK        bool
	// firstOfficerSkillOK / spacedockExtensionOK: the package's first-officer
	// skill is discoverable (AC-5b) and its .pi/extensions/spacedock.ts exists
	// (AC-5a — the FO contract delivery path).
	firstOfficerSkillOK  bool
	spacedockExtensionOK bool
	// piVersionOK: `pi --version` parses at the launcher floor (binary-level).
	piVersionOK bool
	piVersion   string
	// doubleExtensionLoad: repoRoot set (checkout spacedock.ts loads via
	// --extension) AND a spacedock package registered (installed copy loads
	// via package discovery).
	doubleExtensionLoad   bool
	packageStatus         piPackageStatus
	extensionPackages     []piExtensionPackage
	packageRoot           string
	packageRootSource     string
	intercomPackageRoot   string
	intercomPackageSource string
	repoRoot              string
	authPath              string
	sessionDir            string
	extensionPath         string
	intercomBridgePath    string
}

func runPi(ctx context.Context, args []string, dir string, env []string, ops piRuntimeOps, stdout, stderr io.Writer) int {
	fd, pluginDirs, err := parsePiFrontDoorArgs(args)
	if err != nil {
		fmt.Fprintf(stderr, "spacedock pi: %v\n", err)
		return 2
	}
	cfg := piRuntimeConfigFromEnv(env, dir, lastString(pluginDirs))
	check := checkPiRuntime(ops, cfg)
	if !piRuntimeLaunchReady(check) {
		fmt.Fprint(stderr, "spacedock pi: Pi runtime is not ready; run `spacedock doctor --host pi` or `spacedock install --host pi`\n")
		printPiDoctorReport(stdout, check)
		return 1
	}
	// Duplicate/double-extension warnings are loud but NON-fatal: resolution
	// stays deterministic (first-match scan), so the launch proceeds.
	for _, warning := range piLaunchWarnings(check) {
		fmt.Fprintf(stderr, "spacedock pi: WARNING %s\n", warning)
	}

	// Translate the de-prefixed safehouse knobs into the safehouse `extra` slot
	// (the same function claude/codex use) and compute the wrap decision identically:
	// a `.safehouse` profile in dir, the bare `--safehouse` flag, or any knob. An
	// unknown key is a hard error (no Launch), mirroring the claude/codex gate. The
	// wrap arm mirrors claude/codex's env-forwarding plumbing (frontdoor.go:345):
	// launcherBinEnvPassFlags() carries SPACEDOCK_BIN through the sandbox via
	// --env-pass and Launch is called with launchEnv(os.Environ()); the pi-specific
	// load-bearing addition is --safehouse-add-dirs <fnm-install-bin-dir> (see the
	// resolution block below) so the sandbox can see the stable `pi` it is handed.
	extra, err := safehouse.TranslateFlags(fd.safehouseFlags)
	if err != nil {
		fmt.Fprintf(stderr, "spacedock pi: %v\n", err)
		return 1
	}
	wrap := safehouse.Present(dir) || fd.forceSafehouse || len(fd.safehouseFlags) > 0

	launchBanner("pi", dir, wrap, envGetenv(env), ops.LookPath, stderr)

	// The Spacedock first-officer/ensign skills are no longer passed as --skill
	// flags: the installed package's .pi/extensions/spacedock.ts extension
	// discovers them for the parent session via resources_discover, and
	// pi-subagents children discover them via the package-root scan. Only the
	// pi-subagents extension + skill are passed explicitly here.

	// The inner argv is byte-identical wrapped or not (PI-SPECIFIC DECISION 1): pi
	// has no per-action permission-prompting flag to suppress, so NO inner
	// permission-mode flag is added on the wrap arm — safehouse isolation alone is
	// the boundary, and the operator's --tools/--exclude-tools passthrough wins.
	// When pi-subagents is registered in settings.json `packages`, pi's own
	// package discovery loads the package's declared pi.extensions entry (the
	// package manifest's own entry, not an assumed source path)
	// as the sole extension specifier — passing the explicit --extension/--skill
	// would register a second specifier for the same extension and collide
	// (Tool "subagent" conflicts). Gate the explicit flags on the package NOT
	// being registered so the only load path is pi's discovery (one specifier).
	argv := []string{"pi"}
	if !check.packageStatus.subagentsRegistered {
		argv = append(argv, "--extension", cfg.extensionPath, "--skill", cfg.subagentsSkill)
	}
	// Dev override (--plugin-dir / SPACEDOCK_REPO_ROOT, i.e. cfg.repoRoot != ""):
	// the Spacedock extension (.pi/extensions/spacedock.ts) is NOT registered in
	// ~/.pi/agent/settings.json `packages` for the dev checkout, so pi does not
	// auto-load it (pi does not auto-discover .pi/extensions/ from cwd — verified
	// empirically). Pass the extension + the checkout's skills explicitly so the
	// parent session loads the Spacedock first-officer/ensign skills via the
	// extension's resources_discover. This is the dev-override equivalent of what
	// `pi install` registers for the installed path. The os.Stat guard makes the
	// addition graceful: if the extension is absent at the resolved path, the
	// flags are not added (no crash, falls back to the installed-path mechanism).
	if cfg.repoRoot != "" {
		spacedockExt := filepath.Join(cfg.repoRoot, ".pi", "extensions", "spacedock.ts")
		spacedockSkills := filepath.Join(cfg.repoRoot, "skills")
		if _, err := os.Stat(spacedockExt); err == nil {
			argv = append(argv, "--extension", spacedockExt, "--skill", spacedockSkills)
		}
	}
	argv = append(argv, fd.passthrough...)
	// The launch prompt is argv-only: pass the operator task, suppress on
	// resume (containsResume). The contract is NOT carried here — pi expands
	// /skill: on user input only, so no argv-embeddable syntax can deliver it;
	// the extension's PI_SPACEDOCK_LAUNCH-gated injection owns that.
	if !containsResume(fd.passthrough) && fd.hasTask {
		argv = append(argv, fd.task)
	}
	// Resolve the fnm per-shell multishell symlink to its stable node-installation
	// bin so execHost.Launch's stdlib exec.LookPath(<absolute>) hands Node a script
	// path fnm never tears down. On any miss/failure argv[0] stays "pi" (current
	// behavior, no regression on non-fnm setups or direct installs). The resolution
	// applies ALWAYS — wrap or not (feedback cycle 2). The prior cycles each did
	// only half: cycle-1 reorder resolved the stable ABSOLUTE path under wrap, but
	// the sandbox's filesystem view does not include ~/.local/share/fnm/
	// node-versions/... (not the workdir, not added) → Node's
	// Module._resolveFilename failed with MODULE_NOT_FOUND on the stable path;
	// cycle-1-revised gated the resolution to !wrap and left the bare "pi" under
	// wrap, but the sandbox PRESERVES the inherited PATH, which carried a stale
	// (tearing-down) fnm_multishells/<pid>_<ts> dir → MODULE_NOT_FOUND on the
	// multishell path. The coupled fix (feedback cycle 2, captain-approved reframe):
	// resolve the stable path ALWAYS, AND under wrap grant the sandbox visibility
	// of pi's ACTUAL code + hoisted deps via --safehouse-add-dirs <grant>. The
	// root cause under safehouse is filesystem VISIBILITY, not only the multishell
	// teardown: the stable `pi` is a symlink chain that escapes the fnm
	// installation (in a dev-link install, out to a monorepo like ~/git/pi-mono),
	// and the .safehouse profile grants only the workdir, so the sandbox sees
	// neither the multishell dir, the installation, nor the dev-link target. The
	// grant is computed by fnmStableSandboxDir from the FULLY RESOLVED real script
	// — the workspace root (package.json with `workspaces`) whose node_modules
	// holds the hoisted runtime deps, or the highest node_modules-bearing ancestor
	// (the normal npm-i-g install lands on installation/lib). Under !wrap the
	// stable path is visible (no sandbox) → deterministic; under wrap the grant
	// makes the resolved code+deps visible → deterministic. The race/visibility
	// gap is closed for both.
	fnmSandboxDir := ""
	if lp, err := ops.LookPath("pi"); err == nil {
		if stable, ok := resolveFnmMultishellPi(lp); ok {
			argv[0] = stable
			fnmSandboxDir = fnmStableSandboxDir(stable)
		}
	}
	if wrap {
		if ok, hint := safehouse.Available(ops.LookPath); !ok {
			fmt.Fprintln(stderr, hint)
			return 1
		}
		// Mirror claude/codex's wrap plumbing (frontdoor.go:345):
		// launcherBinEnvPassFlags() forwards SPACEDOCK_BIN via --env-pass. The
		// pi-specific additions are --safehouse-add-dirs <fnmSandboxDir> (the
		// stable `pi`'s code+deps, see fnmStableSandboxDir) and --env-pass
		// PI_SPACEDOCK_LAUNCH + PI_SPACEDOCK_LAUNCH_TASKLESS so the gated
		// extension's markers survive the sandbox boundary.
		piExtra := append(launcherBinEnvPassFlags(), extra...)
		piExtra = append(piExtra, "--env-pass", piLaunchMarkerEnv, "--env-pass", piLaunchTasklessEnv)
		if fnmSandboxDir != "" {
			piExtra = append(piExtra, "--add-dirs="+fnmSandboxDir)
		}
		argv = safehouse.Wrap(argv, piExtra)
	}
	// PI_SPACEDOCK_LAUNCH=1 on EVERY launch shape: the extension's bootstrap
	// gate. A plain `pi` session carries no marker and receives no bootstrap.
	// PI_SPACEDOCK_LAUNCH_TASKLESS is 1 only when this launch is taskless (no
	// operator task argv, no resume passthrough) — the sole trigger for the
	// extension's first-turn greet send. The value is deterministic ("0" when
	// taskful/resume); os/exec keeps the LAST entry per key, so this append
	// also overrides any operator shell value.
	tasklessValue := "0"
	if !containsResume(fd.passthrough) && !fd.hasTask {
		tasklessValue = "1"
	}
	launchEnvList := append(launchEnv(os.Environ()), piLaunchMarkerEnv+"=1", piLaunchTasklessEnv+"="+tasklessValue)
	suiteVersionHint(ctx, fd, env, stdout)
	code, err := ops.Launch(argv, launchEnvList)
	if err != nil {
		fmt.Fprintf(stderr, "spacedock pi: launch failed: %v\n", err)
		return 1
	}
	return code
}

func runInitWithPi(ctx context.Context, args []string, hostOps hostOps, piOps piRuntimeOps, env []string, stdout, stderr io.Writer) int {
	setup, code := parsePiSetupArgs("install", args, stderr)
	if code != 0 {
		return code
	}
	return runInstallSetup(ctx, args, setup, hostOps, piOps, env, stdout, stderr, nil)
}

func runInstallSetup(ctx context.Context, args []string, setup setupArgs, hostOps hostOps, piOps piRuntimeOps, env []string, stdout, stderr io.Writer, progress *installProgress) int {
	host, checkOnly, pluginDir := setup.host, setup.check, setup.pluginDir
	if host != "pi" {
		if pluginDir != "" {
			// codex's `--plugin-dir` builds a local marketplace from the checkout and
			// installs it under the dedicated `spacedock-local` marketplace name (never
			// the binary's own channel — see codexLocalMarketplaceName), through the
			// same shared helper `spacedock codex --plugin-dir` calls. claude has no
			// such install path — its --plugin-dir is an ephemeral launch override, not
			// an install.
			if host == "codex" {
				if err := installCodexLocalPluginDirWithProgress(hostOps, pluginDir, stderr, progress); err != nil {
					fmt.Fprintf(stderr, "spacedock install: %v\n", err)
					return 1
				}
				return 0
			}
			fmt.Fprintln(stderr, "spacedock install: --plugin-dir is not supported for claude; use SPACEDOCK_REPO_ROOT or run from the Spacedock checkout")
			return 2
		}
		return runInitWithProgress(ctx, args, hostOps, stdout, stderr, progress)
	}
	cfg := piRuntimeConfigFromEnv(env, cwd(), pluginDir)
	if !checkOnly {
		source := piSpacedockPackagePin(devBranch)
		if pluginDir != "" {
			source = pluginDir
			progress.skip("Remove Pi Spacedock package", "local checkout selected")
		} else {
			remove := progress.start("Remove Pi Spacedock package")
			_, err := piOps.PiRemove(piSpacedockPackageSource)
			remove.end(err, true)
		}
		install := progress.start("Install Pi Spacedock package")
		out, err := piOps.PiInstall(source)
		install.end(err, false)
		if strings.TrimSpace(out) != "" {
			fmt.Fprint(stdout, out)
		}
		if err != nil {
			fmt.Fprintf(stderr, "spacedock install: pi install %q failed: %v\n", source, err)
			return 1
		}
		installPiExtensionsWithProgress(piOps, cfg.agentDir, stdout, extensions, progress)
	} else {
		progress.skip("Install Pi packages", "check only")
	}
	runtime := progress.start("Check Pi runtime")
	check := checkPiRuntimeWithProgress(piOps, cfg, progress)
	switch {
	case piDoctorHealthy(check), !checkOnly && piRuntimeLaunchReady(check):
		// install declares readiness with piRuntimeLaunchReady (auth is not
		// required to install); only --check holds the run to doctor health.
		runtime.end(nil, false)
	case checkOnly:
		runtime.outcome("Failed", "; runtime setup incomplete")
	default:
		runtime.outcome("Warning", "; runtime setup incomplete; continuing")
	}
	if checkOnly {
		printPiDoctorReport(stdout, check)
		return piDoctorExit(check)
	}
	printPiDoctorReport(stdout, check)
	if piRuntimeLaunchReady(check) {
		fmt.Fprintf(stdout, "Pi runtime ready.\n  pi-subagents: %s (source: %s)\n  pi-intercom: %s (source: %s)\n  Spacedock package: %s\n", check.packageRoot, check.packageRootSource, check.intercomPackageRoot, check.intercomPackageSource, check.packageStatus.source)
		printPiSupervisorTalkbackBoundary(stdout)
		return 0
	}
	fmt.Fprintf(stdout, "Pi runtime setup incomplete.\n\n"+
		"Required next steps:\n"+
		"  1. Install Pi and authenticate so %s exists.\n"+
		"  2. Install the subagent substrate, for example: pi install npm:pi-subagents\n"+
		"  3. Install the supervisor-talkback substrate, for example: pi install npm:pi-intercom or npm install pi-intercom into the Pi npm root.\n"+
		"  4. Install the Spacedock package: spacedock install --host pi\n"+
		"  5. If pi-subagents or pi-intercom are installed outside the default locations, set PI_SUBAGENTS_PACKAGE_ROOT and PI_INTERCOM_PACKAGE_ROOT.\n"+
		"  6. Re-run: spacedock doctor --host pi\n\n", check.authPath)
	printPiSupervisorTalkbackBoundary(stdout)
	return 0
}

func runDoctorWithPi(ctx context.Context, args []string, hostOps hostOps, piOps piRuntimeOps, env []string, stdout, stderr io.Writer) int {
	setup, code := parsePiSetupArgs("doctor", args, stderr)
	host, pluginDir := setup.host, setup.pluginDir
	if code != 0 {
		return code
	}
	if host != "pi" {
		doctorCode := runDoctor(ctx, args, hostOps, stdout, stderr)
		if host == "claude" {
			if note := envScrubDoctorNote(env); note != "" {
				fmt.Fprint(stdout, note)
			}
		}
		return doctorCode
	}
	cfg := piRuntimeConfigFromEnv(env, cwd(), pluginDir)
	check := checkPiRuntime(piOps, cfg)
	printPiDoctorReport(stdout, check)
	selfPath, _ := resolvedLauncherBin()
	if report, ok := piVersionReport(versionInputs{env: env, dir: cwd(), lookPath: piOps.LookPath, selfPath: selfPath}); ok {
		printVersionReport(stdout, report)
	}
	return piDoctorExit(check)
}

func parsePiFrontDoorArgs(args []string) (fd frontDoorArgs, pluginDirs []string, err error) {
	fs := pflag.NewFlagSet("spacedock-pi", pflag.ContinueOnError)
	fs.SetOutput(io.Discard)
	pluginDir := fs.StringArray("plugin-dir", nil, "Load local Spacedock skill checkout")
	noUpdateCheck := fs.Bool("no-update-check", false, "Skip the daily Spacedock release check")
	// The safehouse subset mirrors bindFrontDoorFlags' safehouse flags (same names
	// for operator muscle-memory transfer across hosts). --skip-compat-check / --no-install
	// are NOT registered: pi has no version gate, so advertising them would mislead.
	forceSafehouse := fs.Bool("safehouse", false, "Force the safehouse sandbox wrap even without a .safehouse profile in the directory")
	enable := fs.StringArray("safehouse-enable", nil, "Enable a safehouse capability (KEY[,KEY]); repeatable; e.g. --safehouse-enable ssh,docker")
	addDirs := fs.StringArray("safehouse-add-dirs", nil, "Grant safehouse read-write access to a directory; repeatable")
	addDirsRO := fs.StringArray("safehouse-add-dirs-ro", nil, "Grant safehouse read-only access to a directory; repeatable")
	appendProfile := fs.StringArray("safehouse-append-profile", nil, "Append a safehouse policy file; repeatable; relative paths use the launch directory")
	if err := fs.Parse(args); err != nil {
		return frontDoorArgs{}, nil, err
	}
	fd.forceSafehouse = *forceSafehouse
	fd.noUpdateCheck = *noUpdateCheck
	for _, v := range *enable {
		fd.safehouseFlags = append(fd.safehouseFlags, "enable="+v)
	}
	for _, v := range *addDirs {
		fd.safehouseFlags = append(fd.safehouseFlags, "add-dirs="+v)
	}
	for _, v := range *addDirsRO {
		fd.safehouseFlags = append(fd.safehouseFlags, "add-dirs-ro="+v)
	}
	for _, v := range *appendProfile {
		fd.safehouseFlags = append(fd.safehouseFlags, "append-profile="+v)
	}
	positionals := fs.Args()
	dash := fs.ArgsLenAtDash()
	var taskTokens []string
	if dash < 0 {
		taskTokens = positionals
	} else {
		taskTokens = positionals[:dash]
		fd.passthrough = positionals[dash:]
	}
	if len(taskTokens) > 0 {
		fd.task = strings.Join(taskTokens, " ")
		fd.hasTask = true
	}
	return fd, *pluginDir, nil
}

type setupArgs struct {
	host, pluginDir string
	check, verbose  bool
}

func parsePiSetupArgs(command string, args []string, stderr io.Writer) (setupArgs, int) {
	setup := setupArgs{host: "claude"}
	for i := 0; i < len(args); i++ {
		switch args[i] {
		case "--host":
			if i+1 >= len(args) {
				fmt.Fprintf(stderr, "spacedock %s: --host requires a value (claude, codex, or pi)\n", command)
				return setupArgs{}, 2
			}
			setup.host = args[i+1]
			i++
		case "--check", "--verbose":
			if command != "install" {
				fmt.Fprintf(stderr, "spacedock %s: unknown argument %q\n", command, args[i])
				return setupArgs{}, 2
			}
			if args[i] == "--check" {
				setup.check = true
			} else {
				setup.verbose = true
			}
		case "--plugin-manifest":
			if command != "doctor" {
				fmt.Fprintf(stderr, "spacedock %s: unknown argument %q\n", command, args[i])
				return setupArgs{}, 2
			}
			if i+1 >= len(args) {
				fmt.Fprintln(stderr, "spacedock doctor: --plugin-manifest requires a path")
				return setupArgs{}, 2
			}
			i++
		case "--plugin-dir":
			// Accepted for both install (pi dev-override source) and doctor.
			// Non-pi install rejects it in runInitWithPi; non-pi doctor rejects
			// it via the re-parse in runDoctor.
			if i+1 >= len(args) {
				fmt.Fprintf(stderr, "spacedock %s: --plugin-dir requires a path\n", command)
				return setupArgs{}, 2
			}
			setup.pluginDir = args[i+1]
			i++
		default:
			fmt.Fprintf(stderr, "spacedock %s: unknown argument %q\n", command, args[i])
			return setupArgs{}, 2
		}
	}
	return setup, 0
}

// resolvePiSubagentsEntries resolves the pi-subagents extension and intercom
// bridge entry paths from the package's own package.json — the artifact pi
// itself reads — rather than assuming a TypeScript source layout the installed
// package does not ship. The extension is the first pi.extensions entry; the
// bridge is the exports["./intercom-bridge"] subpath, either a bare target
// string or an object whose "default" condition holds the target. Both are
// resolved relative to packageRoot. A missing or unparseable manifest, or a
// missing declaration, yields "" so the probes fail closed instead of falling
// back to a guessed path.
func resolvePiSubagentsEntries(packageRoot string) (extensionPath, intercomBridgePath string) {
	raw, err := os.ReadFile(filepath.Join(packageRoot, "package.json"))
	if err != nil {
		return "", ""
	}
	var manifest struct {
		Pi struct {
			Extensions []string `json:"extensions"`
		} `json:"pi"`
		Exports map[string]json.RawMessage `json:"exports"`
	}
	if err := json.Unmarshal(raw, &manifest); err != nil {
		return "", ""
	}
	resolve := func(subpath string) string {
		if subpath == "" {
			return ""
		}
		return filepath.Join(packageRoot, filepath.FromSlash(subpath))
	}
	if len(manifest.Pi.Extensions) > 0 {
		extensionPath = resolve(manifest.Pi.Extensions[0])
	}
	if raw := manifest.Exports["./intercom-bridge"]; len(raw) > 0 {
		var target string
		if json.Unmarshal(raw, &target) != nil {
			var conditions struct {
				Default string `json:"default"`
			}
			if json.Unmarshal(raw, &conditions) == nil {
				target = conditions.Default
			} else {
				target = ""
			}
		}
		intercomBridgePath = resolve(target)
	}
	return extensionPath, intercomBridgePath
}

func piRuntimeConfigFromEnv(env []string, dir, pluginDir string) piRuntimeConfig {
	_ = dir
	envMap := envMap(env)
	home := envMap["HOME"]
	if home == "" {
		home = os.Getenv("HOME")
	}
	// repoRoot is the dev-override path only (--plugin-dir / SPACEDOCK_REPO_ROOT).
	// The cwd fallback is removed (D5c): the installed package is discovered via
	// the package-root scan regardless of cwd, and repoRoot is no longer needed
	// for skill discovery (the retired --skill flags were its only consumer).
	repo := pluginDir
	pluginDirSource := "--plugin-dir"
	if repo == "" {
		repo = envMap["SPACEDOCK_REPO_ROOT"]
		pluginDirSource = "SPACEDOCK_REPO_ROOT"
	}
	agentDir := envMap["PI_CODING_AGENT_DIR"]
	authPathSource := "PI_CODING_AGENT_DIR"
	if agentDir == "" {
		agentDir = filepath.Join(home, ".pi", "agent")
		authPathSource = "default ~/.pi/agent"
	}
	// The launch path must use the same resolution as the host it launches: an
	// exported override wins, else the package registered in the agent
	// directory's settings.json (pi's own discovery), else the default home
	// layout. The winning source is carried so the operator can see which root
	// resolved.
	pkg := envMap["PI_SUBAGENTS_PACKAGE_ROOT"]
	pkgSource := "PI_SUBAGENTS_PACKAGE_ROOT"
	if pkg == "" {
		if root, src := resolveRegisteredPiRoot(agentDir, home, "pi-subagents"); root != "" {
			pkg, pkgSource = root, "settings.json "+src
		} else {
			pkg = filepath.Join(home, ".pi", "agent", "npm", "node_modules", "pi-subagents")
			pkgSource = "default ~/.pi/agent/npm/node_modules/pi-subagents"
		}
	}
	intercomPkg := envMap["PI_INTERCOM_PACKAGE_ROOT"]
	intercomPkgSource := "PI_INTERCOM_PACKAGE_ROOT"
	if intercomPkg == "" {
		if root, src := resolveRegisteredPiRoot(agentDir, home, "pi-intercom"); root != "" {
			intercomPkg, intercomPkgSource = root, "settings.json "+src
		} else {
			intercomPkg = filepath.Join(home, ".pi", "agent", "npm", "node_modules", "pi-intercom")
			intercomPkgSource = "default ~/.pi/agent/npm/node_modules/pi-intercom"
		}
	}
	authPath := filepath.Join(agentDir, "auth.json")
	sessionDir := envMap["PI_CODING_AGENT_SESSION_DIR"]
	sessionDirSource := "PI_CODING_AGENT_SESSION_DIR"
	if sessionDir == "" {
		sessionDir = filepath.Join(home, ".pi", "agent", "sessions")
		sessionDirSource = "default ~/.pi/agent/sessions"
	}
	extensionPath, intercomBridgePath := resolvePiSubagentsEntries(pkg)
	return piRuntimeConfig{
		repoRoot:              repo,
		packageRoot:           pkg,
		intercomPackageRoot:   intercomPkg,
		extensionPath:         extensionPath,
		intercomBridgePath:    intercomBridgePath,
		subagentsSkill:        filepath.Join(pkg, "skills", "pi-subagents"),
		authPath:              authPath,
		openAIAPIKey:          envMap["OPENAI_API_KEY"],
		sessionDir:            sessionDir,
		agentDir:              agentDir,
		home:                  home,
		pluginDirSource:       pluginDirSource,
		packageRootSource:     pkgSource,
		intercomPackageSource: intercomPkgSource,
		authPathSource:        authPathSource,
		sessionDirSource:      sessionDirSource,
	}
}

func checkPiRuntime(ops piRuntimeOps, cfg piRuntimeConfig) piCheckResult {
	return checkPiRuntimeWithProgress(ops, cfg, nil)
}

func checkPiRuntimeWithProgress(ops piRuntimeOps, cfg piRuntimeConfig, progress *installProgress) piCheckResult {
	bin, err := ops.LookPath("pi")
	res := piCheckResult{
		piBinOK:               err == nil,
		piBin:                 bin,
		packageRoot:           cfg.packageRoot,
		packageRootSource:     cfg.packageRootSource,
		intercomPackageRoot:   cfg.intercomPackageRoot,
		intercomPackageSource: cfg.intercomPackageSource,
		repoRoot:              cfg.repoRoot,
		authPath:              cfg.authPath,
		sessionDir:            cfg.sessionDir,
	}
	res.extensionPath = cfg.extensionPath
	res.intercomBridgePath = cfg.intercomBridgePath
	res.authOK = ops.Stat(cfg.authPath) == nil || strings.TrimSpace(cfg.openAIAPIKey) != ""
	res.extensionOK = res.extensionPath != "" && ops.Stat(res.extensionPath) == nil
	res.subagentsSkillOK = ops.Stat(filepath.Join(cfg.subagentsSkill, "SKILL.md")) == nil
	res.subagentsIntercomBridgeOK = res.intercomBridgePath != "" && ops.Stat(res.intercomBridgePath) == nil
	res.intercomPackageOK = ops.Stat(cfg.intercomPackageRoot) == nil
	res.intercomSkillOK = ops.Stat(filepath.Join(cfg.intercomPackageRoot, "skills", "pi-intercom", "SKILL.md")) == nil
	// The retired repo-path Stat checks (firstOfficerOK/ensignOK) are replaced by
	// spacedockPackageOK: the package is registered AND ensign is discoverable via
	// the package-root skill scan — the real discovery contract, not a filesystem
	// coincidence at a cwd-derived path.
	status := ops.SpacedockPackageStatus(cfg.agentDir, cfg.home)
	res.packageStatus = status
	res.extensionPackages = piExtensionPackages(cfg.agentDir, cfg.home)
	res.spacedockPackageOK = status.registered && status.ensignDiscoverable
	// Dev-override double-extension load: a static consequence of runPi's
	// dev-override argv block (checkout via --extension, installed copy via
	// package discovery). Flagged, not left to emergent behavior.
	res.doubleExtensionLoad = cfg.repoRoot != "" && status.registered
	// Dev override: --plugin-dir / SPACEDOCK_REPO_ROOT points at a local
	// Spacedock checkout. When the package is not registered in settings.json
	// (e.g. a fresh pi-home), the dev-override checkout satisfies the gate if
	// it contains the ensign skill (skills/ensign/SKILL.md). This restores the
	// documented dev-override launch path that the package-OK gate
	// inadvertently broke. When repoRoot is empty, spacedockPackageOK still
	// requires the registered package (the install-managed contract).
	if !res.spacedockPackageOK && cfg.repoRoot != "" &&
		ops.Stat(filepath.Join(cfg.repoRoot, "skills", "ensign", "SKILL.md")) == nil {
		res.spacedockPackageOK = true
		res.packageStatus = piPackageStatus{
			registered:               true,
			ensignDiscoverable:       true,
			firstOfficerDiscoverable: ops.Stat(filepath.Join(cfg.repoRoot, "skills", "first-officer", "SKILL.md")) == nil,
			source:                   cfg.repoRoot + " (dev override)",
			packageRoot:              cfg.repoRoot,
			subagentsRegistered:      res.packageStatus.subagentsRegistered,
		}
	}
	// The package's extension + first-officer skill are the FO contract's
	// delivery path (AC-5): the ready gate refuses when either is missing.
	if res.packageStatus.packageRoot != "" {
		res.spacedockExtensionOK = ops.Stat(filepath.Join(res.packageStatus.packageRoot, ".pi", "extensions", "spacedock.ts")) == nil
		res.firstOfficerSkillOK = res.packageStatus.firstOfficerDiscoverable
	}
	// pi version floor: read at the BINARY level only (`pi --version`; no
	// package paths). A sub-floor binary fails the same not-ready path — it
	// IS the stale old-org install signal.
	versionProbe := progress.start("Read Pi version")
	version, err := ops.PiVersion()
	versionProbe.end(err, true)
	if err == nil {
		res.piVersion = strings.TrimSpace(version)
		res.piVersionOK = piVersionAtLeast(res.piVersion, piVersionFloor)
	}
	return res
}

func piRuntimeLaunchReady(c piCheckResult) bool {
	return c.piBinOK && c.extensionOK && c.subagentsSkillOK && c.subagentsIntercomBridgeOK && c.intercomPackageOK && c.intercomSkillOK && c.spacedockPackageOK && c.firstOfficerSkillOK && c.spacedockExtensionOK && c.piVersionOK
}

// piVersionAtLeast reports whether version parses at or above floor (the
// binary prints a bare semver). Unparseable output fails closed.
func piVersionAtLeast(version, floor string) bool {
	parse := func(v string) (int, int, int, bool) {
		m := regexp.MustCompile(`(\d+)\.(\d+)(?:\.(\d+))?`).FindStringSubmatch(v)
		if m == nil {
			return 0, 0, 0, false
		}
		major, _ := strconv.Atoi(m[1])
		minor, _ := strconv.Atoi(m[2])
		patch := 0
		if m[3] != "" {
			patch, _ = strconv.Atoi(m[3])
		}
		return major, minor, patch, true
	}
	vm, vn, vp, ok := parse(version)
	if !ok {
		return false
	}
	fm, fn, fp, ok := parse(floor)
	if !ok {
		return false
	}
	if vm != fm {
		return vm > fm
	}
	if vn != fn {
		return vn > fn
	}
	return vp >= fp
}

// piLaunchWarnings returns the non-fatal launch warnings for a ready runtime:
// duplicate spacedock registration (route-aware count) and the dev-override
// double-extension load, each naming the roots and the `pi remove` remedy.
func piLaunchWarnings(c piCheckResult) []string {
	var warnings []string
	if s := c.packageStatus; s.spacedockEntries > 1 {
		roots := make([]string, 0, len(s.packageRoots))
		for i, root := range s.packageRoots {
			if i == 0 {
				roots = append(roots, root+" (wins, first match)")
				continue
			}
			roots = append(roots, root)
		}
		warnings = append(warnings, fmt.Sprintf(
			"Spacedock is registered %d times in pi settings.json (%s): route-aware, up to %d skill registrations per skill name — each package registers via the manifest pi.skills scan AND the extension's resources_discover. First match wins: %s. Remedy: `pi remove` the stale entry.",
			s.spacedockEntries, strings.Join(roots, "; "), s.spacedockEntries*piSkillRoutesPerPackage, s.packageRoot))
	}
	if c.doubleExtensionLoad {
		warnings = append(warnings, fmt.Sprintf(
			"dev override active (%s) AND a Spacedock package registered (%s): both extension copies load — the checkout's spacedock.ts via --extension, the installed one via package discovery. Remedy: `pi remove` the stale entry or drop the dev override.",
			c.repoRoot, c.packageStatus.packageRoot))
	}
	return warnings
}

func piDoctorHealthy(c piCheckResult) bool {
	return piRuntimeLaunchReady(c) && c.authOK
}

func piDoctorExit(c piCheckResult) int {
	if piDoctorHealthy(c) {
		return 0
	}
	return 1
}

func printPiDoctorReport(w io.Writer, c piCheckResult) {
	fmt.Fprintln(w, "Pi runtime check")
	printPiCheck(w, c.piBinOK, "pi CLI", c.piBin, "install Pi and ensure `pi` is on PATH")
	printPiCheck(w, c.authOK, "Pi auth", c.authPath, "run `pi` login/auth flow; live tests copy this file into an isolated PI_CODING_AGENT_DIR")
	printPiCheck(w, c.extensionOK, "pi-subagents extension", c.extensionPath, "run `pi install npm:pi-subagents` or set PI_SUBAGENTS_PACKAGE_ROOT")
	printPiCheck(w, c.subagentsSkillOK, "pi-subagents skill", filepath.Join(c.packageRoot, "skills", "pi-subagents"), "run `pi install npm:pi-subagents` or set PI_SUBAGENTS_PACKAGE_ROOT")
	fmt.Fprintf(w, "INFO Pi auth/session dirs: auth=%s session=%s\n", c.authPath, c.sessionDir)
	if c.packageRootSource != "" {
		fmt.Fprintf(w, "INFO pi-subagents root: %s (source: %s)\n", c.packageRoot, c.packageRootSource)
	}
	if c.intercomPackageSource != "" {
		fmt.Fprintf(w, "INFO pi-intercom root: %s (source: %s)\n", c.intercomPackageRoot, c.intercomPackageSource)
	}
	fmt.Fprintln(w, "Supervisor-talkback setup prerequisites")
	printPiCheck(w, c.subagentsIntercomBridgeOK, "pi-subagents intercom bridge", c.intercomBridgePath, "run `pi install npm:pi-subagents` or set PI_SUBAGENTS_PACKAGE_ROOT to a package root containing the intercom bridge")
	printPiCheck(w, c.intercomPackageOK, "pi-intercom package root", c.intercomPackageRoot, "set PI_INTERCOM_PACKAGE_ROOT to the installed pi-intercom package root")
	printPiCheck(w, c.intercomSkillOK, "pi-intercom skill", filepath.Join(c.intercomPackageRoot, "skills", "pi-intercom"), "install pi-intercom or set PI_INTERCOM_PACKAGE_ROOT to a package root containing skills/pi-intercom/SKILL.md")
	printPiCheck(w, c.spacedockPackageOK, "Spacedock package", piPackageReportPath(c.packageStatus), "run `spacedock install --host pi` to install the Spacedock package (or `spacedock install --host pi --plugin-dir <checkout>` for a dev override)")
	for _, p := range c.extensionPackages {
		printPiCheck(w, p.ok, p.title+" package", p.where, "run `spacedock install --host pi` to install it at the ref the extension marketplace lists")
	}
	printPiCheck(w, c.spacedockExtensionOK, "Spacedock extension", filepath.Join(piPackageReportPath(c.packageStatus), ".pi", "extensions", "spacedock.ts"), "run `spacedock install --host pi` to reinstall the Spacedock package (its .pi/extensions/spacedock.ts delivers the FO contract)")
	printPiCheck(w, c.firstOfficerSkillOK, "Spacedock first-officer skill (package discovery)", filepath.Join(piPackageReportPath(c.packageStatus), "skills", "first-officer"), "run `spacedock install --host pi` to reinstall the Spacedock package")
	if c.piVersionOK {
		fmt.Fprintf(w, "OK pi version: %s (floor %s)\n", c.piVersion, piVersionFloor)
	} else {
		fmt.Fprintf(w, "MISSING pi version: %s (floor %s)\n", c.piVersion, piVersionFloor)
		fmt.Fprintln(w, "  remedy: upgrade Pi — `npm install -g @earendil-works/pi-coding-agent` (pi now publishes as @earendil-works; a sub-floor binary is the stale @mariozechner-org install)")
	}
	if s := c.packageStatus; s.spacedockEntries > 1 {
		fmt.Fprintf(w, "WARN duplicate Spacedock registration: %d package entries (%s) — route-aware, up to %d skill registrations per skill name (manifest pi.skills scan + extension resources_discover); first match wins: %s\n", s.spacedockEntries, strings.Join(s.packageRoots, "; "), s.spacedockEntries*piSkillRoutesPerPackage, s.packageRoot)
		fmt.Fprintln(w, "  remedy: `pi remove` the stale entry")
	}
	if c.doubleExtensionLoad {
		fmt.Fprintf(w, "WARN dev-override double extension: %s loads via --extension AND the registered package's spacedock.ts loads via package discovery (%s)\n", filepath.Join(c.repoRoot, ".pi", "extensions", "spacedock.ts"), c.packageStatus.packageRoot)
		fmt.Fprintln(w, "  remedy: `pi remove` the stale entry or drop the dev override")
	}
	printPiSupervisorTalkbackBoundary(w)
}

func piPackageReportPath(s piPackageStatus) string {
	if s.packageRoot != "" {
		return s.packageRoot
	}
	if s.source != "" {
		return s.source
	}
	return ""
}

func printPiSupervisorTalkbackBoundary(w io.Writer) {
	fmt.Fprintln(w, "NOTE: These checks verify necessary supervisor-talkback setup prerequisites only; they are insufficient to prove live child talkback.")
	fmt.Fprintln(w, "NOTE: Live proof still requires the cq-style progress -> decision -> supervisor reply -> child resume -> durable marker probe for pi-intercom-supervisor-talkback.")
}

func printPiCheck(w io.Writer, ok bool, label, path, remedy string) {
	status := "OK"
	if !ok {
		status = "MISSING"
	}
	if path != "" {
		fmt.Fprintf(w, "%s %s: %s\n", status, label, path)
	} else {
		fmt.Fprintf(w, "%s %s\n", status, label)
	}
	if !ok {
		fmt.Fprintf(w, "  remedy: %s\n", remedy)
	}
}

func lastString(v []string) string {
	if len(v) == 0 {
		return ""
	}
	return v[len(v)-1]
}

func envMap(env []string) map[string]string {
	m := map[string]string{}
	for _, kv := range env {
		k, v, ok := strings.Cut(kv, "=")
		if ok {
			m[k] = v
		}
	}
	return m
}

// piSpacedockPackageStatus replicates the package-registration + skill-discovery
// contract that pi-subagents' collectSettingsPackageSkillPaths uses over
// ~/.pi/agent/settings.json `packages` — the real discovery check, not a Stat
// of a cwd-derived path. It also counts spacedock entries for the
// route-aware duplicate condition (packages x registration routes).
func piSpacedockPackageStatus(agentDir, home string) piPackageStatus {
	if agentDir == "" {
		return piPackageStatus{}
	}
	data, err := os.ReadFile(filepath.Join(agentDir, "settings.json"))
	if err != nil {
		return piPackageStatus{}
	}
	var settings struct {
		Packages []json.RawMessage `json:"packages"`
	}
	if json.Unmarshal(data, &settings) != nil {
		return piPackageStatus{}
	}
	var st piPackageStatus
	var spacedockRoots []string
	for _, raw := range settings.Packages {
		src := piPackageSourceFromEntry(raw)
		if src == "" {
			continue
		}
		root := resolveSettingsPackageRoot(src, agentDir, home)
		if root == "" {
			continue
		}
		name, skillPaths := readPackagePiSkills(root)
		if name == "spacedock" {
			// First match wins (pi's skill scan is first-match by skill
			// name); every entry counts toward the duplicate condition.
			spacedockRoots = append(spacedockRoots, root)
			if !st.registered {
				st.registered = true
				st.source = src
				st.packageRoot = root
				for _, sp := range skillPaths {
					dir := filepath.Join(root, sp)
					if piSkillFileExists(dir, "ensign") {
						st.ensignDiscoverable = true
					}
					if piSkillFileExists(dir, "first-officer") {
						st.firstOfficerDiscoverable = true
					}
				}
			}
		} else if name == "pi-subagents" {
			st.subagentsRegistered = true
		}
	}
	st.spacedockEntries = len(spacedockRoots)
	st.packageRoots = spacedockRoots
	return st
}

// resolveRegisteredPiRoot resolves the package `name` registered in
// agentDir/settings.json `packages` to its filesystem root and source label,
// applying the same resolution pi's own package discovery uses. It returns
// empty strings when no entry names the package, so the caller falls back to
// the default home layout.
func resolveRegisteredPiRoot(agentDir, home, name string) (root, source string) {
	if agentDir == "" {
		return "", ""
	}
	data, err := os.ReadFile(filepath.Join(agentDir, "settings.json"))
	if err != nil {
		return "", ""
	}
	var settings struct {
		Packages []json.RawMessage `json:"packages"`
	}
	if json.Unmarshal(data, &settings) != nil {
		return "", ""
	}
	for _, raw := range settings.Packages {
		src := piPackageSourceFromEntry(raw)
		if src == "" {
			continue
		}
		candidate := resolveSettingsPackageRoot(src, agentDir, home)
		if candidate == "" {
			continue
		}
		if pkgName, _ := readPackagePiSkills(candidate); pkgName == name {
			return candidate, src
		}
	}
	return "", ""
}

func piPackageSourceFromEntry(raw json.RawMessage) string {
	var s string
	if json.Unmarshal(raw, &s) == nil {
		return s
	}
	var obj struct {
		Source string `json:"source"`
	}
	if json.Unmarshal(raw, &obj) == nil {
		return obj.Source
	}
	return ""
}

func readPackagePiSkills(root string) (name string, skills []string) {
	data, err := os.ReadFile(filepath.Join(root, "package.json"))
	if err != nil {
		return "", nil
	}
	var pkg struct {
		Name string `json:"name"`
		Pi   struct {
			Skills []string `json:"skills"`
		} `json:"pi"`
	}
	if json.Unmarshal(data, &pkg) != nil {
		return "", nil
	}
	return pkg.Name, pkg.Pi.Skills
}

func piSkillFileExists(dir, skill string) bool {
	_, err := os.Stat(filepath.Join(dir, skill, "SKILL.md"))
	return err == nil
}

// resolveSettingsPackageRoot replicates pi-subagents' resolveSettingsPackageRoot:
// it resolves a settings.json `packages` entry to a filesystem package root,
// handling git:, npm:, file:, ~, absolute, and relative path sources.
func resolveSettingsPackageRoot(source, baseDir, home string) string {
	s := strings.TrimSpace(source)
	if s == "" {
		return ""
	}
	if strings.HasPrefix(s, "git:") {
		host, repoPath := parseGitPackagePath(strings.TrimSpace(strings.TrimPrefix(s, "git:")))
		if host == "" || repoPath == "" {
			return ""
		}
		return filepath.Join(baseDir, "git", host, repoPath)
	}
	if strings.HasPrefix(s, "npm:") {
		name := parseNpmPackageName(strings.TrimSpace(strings.TrimPrefix(s, "npm:")))
		if name == "" {
			return ""
		}
		return filepath.Join(baseDir, "npm", "node_modules", name)
	}
	norm := strings.TrimPrefix(s, "file:")
	if norm == "~" {
		return home
	}
	if strings.HasPrefix(norm, "~/") {
		return filepath.Join(home, norm[2:])
	}
	if filepath.IsAbs(norm) {
		return norm
	}
	if norm == "." || norm == ".." || strings.HasPrefix(norm, "./") || strings.HasPrefix(norm, "../") {
		return filepath.Join(baseDir, norm)
	}
	return ""
}

var scpGitRe = regexp.MustCompile(`^git@([^:]+):(.+)$`)

// parseGitPackagePath replicates pi-subagents' parseGitPackagePath, returning the
// host and normalized repo path for a git: package source.
func parseGitPackagePath(spec string) (host, repoPath string) {
	spec = strings.TrimSpace(spec)
	if spec == "" {
		return "", ""
	}
	if m := scpGitRe.FindStringSubmatch(spec); m != nil {
		host = m[1]
		repoPath = m[2]
	} else if u, err := url.Parse(spec); err == nil && u.IsAbs() && u.Host != "" {
		host = u.Hostname()
		repoPath = strings.TrimPrefix(u.Path, "/")
	} else if i := strings.Index(spec, "/"); i > 0 {
		host = spec[:i]
		repoPath = spec[i+1:]
	} else {
		return "", ""
	}
	repoPath = stripGitRef(repoPath)
	repoPath = strings.TrimSuffix(repoPath, ".git")
	repoPath = strings.TrimPrefix(repoPath, "/")
	if !isSafePackagePath(host) || !isSafePackagePath(repoPath) || len(strings.Split(repoPath, "/")) < 2 {
		return "", ""
	}
	return host, repoPath
}

// parseNpmPackageName replicates pi-subagents' parseNpmPackageName: it extracts
// the package name (without @version) from an npm: source.
func parseNpmPackageName(spec string) string {
	spec = strings.TrimSpace(spec)
	if spec == "" {
		return ""
	}
	re := regexp.MustCompile(`^(@?[^@]+(?:/[^@]+)?)(?:@(.+))?$`)
	m := re.FindStringSubmatch(spec)
	name := spec
	if m != nil && m[1] != "" {
		name = m[1]
	}
	if !isSafePackagePath(name) {
		return ""
	}
	return name
}

// stripGitRef replicates pi-subagents' stripGitRef: it strips a @ref or #ref
// suffix (the first @ or #, whichever comes first) from a repo path.
func stripGitRef(repoPath string) string {
	at := strings.Index(repoPath, "@")
	hash := strings.Index(repoPath, "#")
	var idx int = -1
	if at >= 0 && (hash < 0 || at < hash) {
		idx = at
	} else if hash >= 0 {
		idx = hash
	}
	if idx < 0 {
		return repoPath
	}
	return repoPath[:idx]
}

// isSafePackagePath replicates pi-subagents' isSafePackagePath: a path is safe
// when it is non-empty, not absolute, and has no "." or ".." segments.
func isSafePackagePath(value string) bool {
	if value == "" || filepath.IsAbs(value) {
		return false
	}
	for _, part := range strings.Split(value, string(filepath.Separator)) {
		if part == "" || part == "." || part == ".." {
			return false
		}
	}
	return true
}
