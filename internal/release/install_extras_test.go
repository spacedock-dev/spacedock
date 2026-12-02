package release

import (
	"archive/tar"
	"compress/gzip"
	"context"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
	"time"
)

type extrasRun struct {
	t               *testing.T
	home            string
	bin             string
	data            string
	dist            string
	extras          string
	log             string
	pathDir         []string
	launcherVersion string
	stdin           string
	script          string
}

func writeTarGzFiles(t *testing.T, path string, files map[string]string) {
	t.Helper()
	f, err := os.Create(path)
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	gz := gzip.NewWriter(f)
	tw := tar.NewWriter(gz)
	for name, content := range files {
		if err := tw.WriteHeader(&tar.Header{Name: name, Mode: 0o755, Size: int64(len(content)), Typeflag: tar.TypeReg}); err != nil {
			t.Fatal(err)
		}
		if _, err := tw.Write([]byte(content)); err != nil {
			t.Fatal(err)
		}
	}
	if err := tw.Close(); err != nil {
		t.Fatal(err)
	}
	if err := gz.Close(); err != nil {
		t.Fatal(err)
	}
}

const fakeExtrasRows = `alpha|spacedock-dev/alpha|alpha|alpha-tui alpha-client|alpha-tui:spacedock-alpha|bin
beta|spacedock-dev/beta|beta|beta/beta|beta:spacedock-beta|tree`

func scriptWithExtras(t *testing.T, rows string) string {
	t.Helper()
	src, err := os.ReadFile(filepath.Join("..", "..", "install.sh"))
	if err != nil {
		t.Fatal(err)
	}
	table := regexp.MustCompile(`(?s)\nEXTRAS='[^']*'\n`)
	if !table.Match(src) {
		t.Fatal("install.sh declares no EXTRAS table; the fake rows have nowhere to go")
	}
	script := table.ReplaceAllLiteral(src, []byte("\nEXTRAS='"+rows+"'\n"))
	path := filepath.Join(t.TempDir(), "install.sh")
	if err := os.WriteFile(path, script, 0o755); err != nil {
		t.Fatal(err)
	}
	return path
}

func newExtrasRun(t *testing.T, betaVersion string) *extrasRun {
	t.Helper()
	return newExtrasRunWithLauncher(t, betaVersion, "9.9.9")
}

func newExtrasRunWithLauncher(t *testing.T, betaVersion, launcherVersion string) *extrasRun {
	t.Helper()
	osName, arch := goosArch(t)
	root := t.TempDir()
	r := &extrasRun{t: t, home: filepath.Join(root, "home"), bin: filepath.Join(root, "bin"), data: filepath.Join(root, "data"),
		dist: filepath.Join(root, "dist"), extras: filepath.Join(root, "extras"), log: filepath.Join(root, "calls.log"), launcherVersion: launcherVersion}
	for _, d := range []string{r.home, r.bin, r.data, r.dist, r.extras} {
		if err := os.MkdirAll(d, 0o755); err != nil {
			t.Fatal(err)
		}
	}
	spacedock := "#!/bin/sh\necho \"installed-spacedock $*\" >> '" + r.log + "'\necho 'spacedock " + launcherVersion + "'\n"
	writeTarGzFiles(t, filepath.Join(r.dist, "spacedock_"+launcherVersion+"_"+osName+"_"+arch+".tar.gz"), map[string]string{"spacedock": spacedock})
	r.writeChecksums(r.dist)

	r.stageExtras(osName, arch, betaVersion)
	return r
}

func (r *extrasRun) stageExtras(osName, arch, betaVersion string) {
	r.t.Helper()
	versionScript := "#!/bin/sh\necho 0.16.0\n"
	writeTarGzFiles(r.t, filepath.Join(r.extras, "alpha_0.16.0_"+osName+"_"+arch+".tar.gz"), map[string]string{
		"alpha-tui": versionScript, "alpha-client": versionScript})
	matches, _ := filepath.Glob(filepath.Join(r.extras, "beta_*"))
	for _, m := range matches {
		os.Remove(m)
	}
	writeTarGzFiles(r.t, filepath.Join(r.extras, "beta_"+betaVersion+"_"+osName+"_"+arch+".tar.gz"), map[string]string{
		"beta/beta": "#!/bin/sh\necho beta\n"})
	r.writeChecksums(r.extras)
}

func (r *extrasRun) writeChecksums(dir string) {
	r.t.Helper()
	archives, _ := filepath.Glob(filepath.Join(dir, "*.tar.gz"))
	var lines []string
	for _, a := range archives {
		lines = append(lines, sha256OfFile(r.t, a)+"  "+filepath.Base(a))
	}
	if err := osWriteFile(filepath.Join(dir, "checksums.txt"), strings.Join(lines, "\n")+"\n"); err != nil {
		r.t.Fatal(err)
	}
}

func (r *extrasRun) addProgram(name, body string) string {
	r.t.Helper()
	dir := r.t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, name), []byte("#!/bin/sh\n"+body+"\n"), 0o755); err != nil {
		r.t.Fatal(err)
	}
	r.pathDir = append(r.pathDir, dir)
	return dir
}

func (r *extrasRun) run() (stderr string, code int) {
	r.t.Helper()
	return r.runWith("SPACEDOCK_INSTALL_FROM="+r.dist, "SPACEDOCK_EXTRAS=1", "SPACEDOCK_EXTRAS_FROM="+r.extras)
}

func (r *extrasRun) runWith(env ...string) (stderr string, code int) {
	r.t.Helper()
	script := r.script
	if script == "" {
		script = scriptWithExtras(r.t, fakeExtrasRows)
	}
	ctx, cancel := context.WithTimeout(context.Background(), 12*time.Second)
	defer cancel()
	cmd := exec.CommandContext(ctx, "sh", script)
	cmd.WaitDelay = time.Second
	cmd.Stdin = strings.NewReader(r.stdin)
	cmd.Env = append([]string{
		"PATH=" + strings.Join(append(append([]string{}, r.pathDir...), "/usr/bin", "/bin"), ":"),
		"CI=1", "HOME=" + r.home, "XDG_DATA_HOME=" + r.data, "SPACEDOCK_INSTALL_DIR=" + r.bin,
	}, env...)
	var errOut strings.Builder
	cmd.Stderr = &errOut
	err := cmd.Run()
	if ctx.Err() != nil {
		r.t.Fatalf("installer did not finish within 12 seconds: %s", errOut.String())
	}
	r.t.Logf("install.sh stderr:\n%s", errOut.String())
	if ee, ok := err.(*exec.ExitError); ok {
		return errOut.String(), ee.ExitCode()
	} else if err != nil {
		r.t.Fatal(err)
	}
	return errOut.String(), 0
}

func (r *extrasRun) calls() string {
	data, _ := os.ReadFile(r.log)
	return string(data)
}

func TestInstallPluginsRunThroughTheJustInstalledBinary(t *testing.T) {
	r := newExtrasRun(t, "1.0.1")
	r.addProgram("spacedock", "[ \"$1\" = --version ] || echo 'older copy ran' >> '"+r.log+"'\necho 'spacedock 0.27.2'")
	r.addProgram("claude", "exit 0")

	stderr, code := r.run()
	if code != 0 {
		t.Fatalf("install.sh exited %d", code)
	}
	if got := r.calls(); !strings.Contains(got, "installed-spacedock install --host claude") || strings.Contains(got, "older copy ran") {
		t.Errorf("calls = %q, want the installed spacedock to run `install --host claude` and the older copy not to run", got)
	}
	if !strings.Contains(stderr, "(spacedock 0.27.2) comes first on PATH") {
		t.Errorf("stderr does not name the older copy that comes first:\n%s", stderr)
	}
}

// The plugin step's closing doctor looks up the extension programs on PATH, so the
// install directory must come first there even before the user adds it to PATH.
func TestInstallPluginsSeeTheInstallDirectoryFirstOnPath(t *testing.T) {
	r := newExtrasRun(t, "1.0.1")
	osName, arch := goosArch(t)
	pathLog := filepath.Join(t.TempDir(), "path.log")
	spacedock := "#!/bin/sh\n[ \"$1\" = install ] && echo \"$PATH\" >> '" + pathLog + "'\necho 'spacedock " + r.launcherVersion + "'\n"
	writeTarGzFiles(t, filepath.Join(r.dist, "spacedock_"+r.launcherVersion+"_"+osName+"_"+arch+".tar.gz"), map[string]string{"spacedock": spacedock})
	r.writeChecksums(r.dist)
	r.addProgram("claude", "exit 0")

	stderr, code := r.run()
	if code != 0 {
		t.Fatalf("install.sh exited %d", code)
	}
	data, err := os.ReadFile(pathLog)
	if err != nil {
		t.Fatalf("the plugin step did not run: %v", err)
	}
	if first, _, _ := strings.Cut(strings.TrimSpace(string(data)), ":"); first != r.bin {
		t.Errorf("plugin step PATH = %q, want it to start with the install directory %s", strings.TrimSpace(string(data)), r.bin)
	}
	if !strings.Contains(stderr, "note: "+r.bin+" is not on PATH; add it to run 'spacedock' directly") {
		t.Errorf("stderr lacks the hint to add the install directory to PATH:\n%s", stderr)
	}
}

func TestInstallWithoutClaudeSaysHowToAddThePluginsLater(t *testing.T) {
	r := newExtrasRun(t, "1.0.1")
	stderr, code := r.run()
	if code != 0 {
		t.Fatalf("install.sh exited %d", code)
	}
	if strings.Contains(r.calls(), "install --host claude") {
		t.Errorf("plugin install ran without claude on PATH: %q", r.calls())
	}
	if !strings.Contains(stderr, "claude is not on PATH; run `spacedock install --host claude`") {
		t.Errorf("stderr lacks the instruction for later:\n%s", stderr)
	}
}

// A file added inside the installed beta tree survives only when nothing re-extracts it.
func TestInstallExtrasSecondRunLeavesInstalledVersionsAlone(t *testing.T) {
	r := newExtrasRun(t, "1.0.1")
	if _, code := r.run(); code != 0 {
		t.Fatalf("first install exited %d", code)
	}
	marker := filepath.Join(r.data, "beta", "1.0.1", "marker")
	if err := os.WriteFile(marker, []byte("x"), 0o644); err != nil {
		t.Fatal(err)
	}

	stderr, code := r.run()
	if code != 0 {
		t.Fatalf("second install exited %d", code)
	}
	if _, err := os.Stat(marker); err != nil {
		t.Errorf("second run extracted beta 1.0.1 again: %v", err)
	}
	for _, want := range []string{"alpha 0.16.0 unchanged", "beta 1.0.1 unchanged"} {
		if !strings.Contains(stderr, want) {
			t.Errorf("stderr lacks %q:\n%s", want, stderr)
		}
	}
}

func TestInstallTreeExtraKeepsNewAndPreviousVersionOnly(t *testing.T) {
	r := newExtrasRun(t, "1.0.0")
	if _, code := r.run(); code != 0 {
		t.Fatalf("first install exited %d", code)
	}
	if err := os.MkdirAll(filepath.Join(r.data, "beta", "0.9.0"), 0o755); err != nil {
		t.Fatal(err)
	}
	osName, arch := goosArch(t)
	r.stageExtras(osName, arch, "1.0.1")

	if _, code := r.run(); code != 0 {
		t.Fatalf("update install exited %d", code)
	}
	entries, err := os.ReadDir(filepath.Join(r.data, "beta"))
	if err != nil {
		t.Fatal(err)
	}
	var got []string
	for _, e := range entries {
		got = append(got, e.Name())
	}
	if strings.Join(got, ",") != "1.0.0,1.0.1" {
		t.Errorf("beta versions on disk = %v, want [1.0.0 1.0.1]", got)
	}
	target, err := os.Readlink(filepath.Join(r.bin, "beta"))
	if err != nil || !strings.Contains(target, filepath.Join("beta", "1.0.1")) {
		t.Errorf("beta link = %q (%v), want it to point into 1.0.1", target, err)
	}
}

func TestInstallExtrasRepairsAPartialInstall(t *testing.T) {
	for _, missing := range []string{"alpha-client", "spacedock-alpha"} {
		t.Run(missing, func(t *testing.T) {
			r := newExtrasRun(t, "1.0.1")
			if _, code := r.run(); code != 0 {
				t.Fatalf("first install exited %d", code)
			}
			if err := os.Remove(filepath.Join(r.bin, missing)); err != nil {
				t.Fatal(err)
			}

			stderr, code := r.run()
			if code != 0 {
				t.Fatalf("second install exited %d", code)
			}
			if _, err := os.Stat(filepath.Join(r.bin, missing)); err != nil {
				t.Errorf("%s is still missing after the second run: %v", missing, err)
			}
			if strings.Contains(stderr, "alpha 0.16.0 unchanged") {
				t.Errorf("a partial install was reported unchanged:\n%s", stderr)
			}
		})
	}
}

func TestInstallTreeExtraKeepsOtherVersionsWhenThisDirectoryHasNoLink(t *testing.T) {
	r := newExtrasRun(t, "1.0.1")
	other := filepath.Join(r.data, "beta", "0.9.0")
	if err := os.MkdirAll(other, 0o755); err != nil {
		t.Fatal(err)
	}

	if _, code := r.run(); code != 0 {
		t.Fatalf("install exited %d", code)
	}
	if _, err := os.Stat(other); err != nil {
		t.Errorf("a first install into this directory removed a version it never linked: %v", err)
	}
}

func TestInstallWithNoExtensionTableRowInstallsOnlySpacedock(t *testing.T) {
	r := newExtrasRun(t, "1.0.1")
	cmd := exec.Command("sh", scriptWithExtras(t, ""))
	cmd.Env = []string{
		"PATH=/usr/bin:/bin", "CI=1", "HOME=" + r.home, "XDG_DATA_HOME=" + r.data,
		"SPACEDOCK_INSTALL_DIR=" + r.bin, "SPACEDOCK_INSTALL_FROM=" + r.dist,
		"SPACEDOCK_EXTRAS=1", "SPACEDOCK_EXTRAS_FROM=" + r.extras,
	}
	out, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("install.sh failed: %v\n%s", err, out)
	}
	if strings.Contains(string(out), "failed to install") || strings.Contains(string(out), "installed alpha") {
		t.Errorf("an empty table installed or failed an extension:\n%s", out)
	}
	if entries, _ := os.ReadDir(r.data); len(entries) != 0 {
		t.Errorf("an empty table wrote under the data directory: %v", entries)
	}
}

// stubCurl serves install.sh's release lookups and downloads from the staged
// directories and logs every URL, so a run without SPACEDOCK_INSTALL_FROM stays
// offline. STUB_ROUTE is the canned spacedock.md answer (empty fails the route);
// STUB_API, STUB_REDIRECT and STUB_FAIL_REPO control direct lookup failures.
// STUB_RELEASES_PAGE_2=fail fails only the second release page.
// The stub git prints STUB_TAGS.
func (r *extrasRun) stubCurl(osName, arch string) (log string) {
	r.t.Helper()
	log = filepath.Join(r.t.TempDir(), "urls.log")
	stable := filepath.Join(r.dist, "spacedock_"+r.launcherVersion+"_"+osName+"_"+arch+".tar.gz")
	src, err := os.ReadFile(stable)
	if err != nil {
		r.t.Fatal(err)
	}
	if err := os.WriteFile(strings.TrimSuffix(stable, ".tar.gz")+"_edge.tar.gz", src, 0o644); err != nil {
		r.t.Fatal(err)
	}
	r.writeChecksums(r.dist)
	body := `#!/bin/sh
out=""; url=""; compressed=""
while [ $# -gt 0 ]; do
	case "$1" in
		-o) out="$2"; shift ;;
		-A) ua="$2"; shift ;;
		-w) shift ;;
		--compressed) compressed=1 ;;
		-*) ;;
		*) url="$1" ;;
	esac
	shift
done
echo "$url" >> '` + log + `'
[ -z "$compressed" ] || echo "$url" >> '` + log + `.compressed'
repo="${url#https://api.github.com/repos/}"; repo="${repo#https://github.com/}"; repo="${repo%%/releases*}"
case "$url" in https://spacedock.md/latest-release/*) product="${url##*/}"; repo="spacedock-dev/${product%%\?*}" ;; esac
case "$repo" in
	spacedock-dev/spacedock) tag=v` + r.launcherVersion + ` ;; spacedock-dev/alpha|spacedock-dev/subspace) tag=v0.16.0 ;; *) tag=v1.0.1 ;;
esac
case "$url" in
	https://spacedock.md/latest-release/*)
		echo "$ua" >> '` + log + `.ua'
		route="$STUB_ROUTE"; [ "${product%%\?*}" = spacedock ] || [ -z "$STUB_EXTENSION_ROUTE" ] || route="$STUB_EXTENSION_ROUTE"
		[ -n "$route" ] || exit 22
		if [ "${url##*prerelease=}" = 1 ]; then
			json="[{\"tag_name\": \"$route\"}]"; effective="$url"
			[ "$route" != html ] || json='<html>"tag_name": "v8.8.8"</html>'
			[ "$route" != foreign ] || { json='[{"tag_name": "v8.8.8"}]'; effective=https://other.example/x; }
			printf '%s\n%s' "$json" "$effective"
		else
			to="https://github.com/$repo/releases/tag/$route"
			[ "$route" != foreign ] || to=https://other.example/releases/tag/v8.8.8
			printf '%s' "$to"
		fi ;;
	https://raw.githubusercontent.com/spacedock-dev/marketplace/main/.claude-plugin/marketplace.json)
		[ "$STUB_LISTING" != fail ] || exit 22
		alpha='{"name":"alpha","version":"0.16.0"},'; [ "$STUB_LISTING" != noalpha ] || alpha=""
		printf '{"name":"spacedock","plugins":[%s{"name":"beta","version":"%s"}]}\n' "$alpha" "${STUB_LISTED_BETA:-1.0.1}" ;;
	https://api.github.com/*)
		[ "$STUB_API" = fail ] || [ "$repo" = "$STUB_FAIL_REPO" ] && exit 22
		case "$url" in
			*'?per_page=100&page=1') [ -z "${STUB_RELEASES_PAGE_1:-}" ] || { printf '%s\n' "$STUB_RELEASES_PAGE_1"; exit 0; } ;;
			*'?per_page=100&page=2')
				[ "$STUB_RELEASES_PAGE_2" != fail ] || exit 22
				printf '%s\n' "${STUB_RELEASES_PAGE_2:-[]}"
				exit 0 ;;
		esac
		[ "$STUB_API" != null ] || { printf '[{"tag_name":null}]\n'; exit 0; }
		[ "$STUB_API" != traversal ] || tag='v1.2.3/../../evil'
		printf '[{"tag_name": "%s"}]\n' "$tag" ;;
	https://github.com/*/releases/latest)
		[ "$STUB_REDIRECT" = fail ] || [ "$repo" = "$STUB_FAIL_REPO" ] && exit 22
		case "$STUB_REDIRECT" in
			foreign) printf 'https://other.example/releases/tag/v8.8.8'; exit 0 ;;
			nested) tag='v1.2.3/releases/tag/v8.8.8' ;;
			traversal) tag='v1.2.3/../../evil' ;;
		esac
		if [ "$STUB_REDIRECT" = norelease ]; then printf 'https://github.com/%s/releases' "$repo"; else printf 'https://github.com/%s/releases/tag/%s' "$repo" "$tag"; fi ;;
	https://github.com/*/releases/download/*)
		dir='` + r.extras + `'; [ "$repo" = spacedock-dev/spacedock ] && dir='` + r.dist + `'
		cp "$dir/${url##*/}" "$out" ;;
	*) exit 22 ;;
esac
`
	dir := r.addProgram("curl", "")
	if err := os.WriteFile(filepath.Join(dir, "curl"), []byte(body), 0o755); err != nil {
		r.t.Fatal(err)
	}
	r.addProgram("git", `echo "$*" >> '`+log+`.git'
while [ "${1:-}" = -c ]; do shift 2; done
case "$1" in
	clone)
		[ -z "$STUB_GIT_LISTED_BETA" ] && exit 0
		for last; do :; done
		mkdir -p "$last/.claude-plugin"
		printf '{"plugins":[{"name":"alpha","version":"0.16.0"},{"name":"beta","version":"%s"}]}\n' "$STUB_GIT_LISTED_BETA" > "$last/.claude-plugin/marketplace.json" ;;
	*) for t in $STUB_TAGS; do printf 'abc123\trefs/tags/%s\n' "$t"; done ;;
esac`)
	return log
}

func TestInstallExtrasRunOnEveryChannelUnlessNone(t *testing.T) {
	cases := []struct {
		name      string
		env       []string
		extension bool
	}{
		{"stable installs them", []string{"SPACEDOCK_CHANNEL=stable"}, true},
		{"edge installs them", []string{"SPACEDOCK_CHANNEL=edge"}, true},
		{"stable with none installs none", []string{"SPACEDOCK_CHANNEL=stable", "SPACEDOCK_EXTRAS=none"}, false},
		{"edge with none installs none", []string{"SPACEDOCK_CHANNEL=edge", "SPACEDOCK_EXTRAS=none"}, false},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			r := newExtrasRun(t, "1.0.1")
			r.addProgram("claude", "exit 0")
			osName, arch := goosArch(t)
			log := r.stubCurl(osName, arch)

			stderr, code := r.runWith(tc.env...)
			if code != 0 {
				t.Fatalf("install.sh exited %d", code)
			}
			urls, _ := os.ReadFile(log)
			if !strings.Contains(stderr, "installed spacedock") {
				t.Errorf("spacedock itself was not installed:\n%s", stderr)
			}
			_, linkErr := os.Stat(filepath.Join(r.bin, "spacedock-alpha"))
			asked := strings.Contains(string(urls), "spacedock-dev/alpha/")
			if tc.extension != (linkErr == nil) || tc.extension != asked {
				t.Errorf("extension wanted=%v, but spacedock-alpha linked=%v and its release asked=%v\nurls:\n%s\nstderr:\n%s",
					tc.extension, linkErr == nil, asked, urls, stderr)
			}
			pluginStep := strings.Contains(r.calls(), "install --host claude")
			if tc.extension != pluginStep || (!tc.extension && strings.Contains(stderr, "Claude Code")) {
				t.Errorf("plugin step wanted=%v, but it ran=%v\ncalls:\n%s\nstderr:\n%s", tc.extension, pluginStep, r.calls(), stderr)
			}
		})
	}
}

// The script on main can be newer than the latest stable launcher. Older stable
// launchers must keep their binary-only install until the combined stack ships.
func TestInstallExtrasRespectStableLauncherBoundary(t *testing.T) {
	cases := []struct {
		name      string
		version   string
		channel   string
		local     bool
		extension bool
	}{
		{name: "default stable 0.27.3", version: "0.27.3"},
		{name: "local stable 0.27.3", version: "0.27.3", local: true},
		{name: "stable 0.28.0", version: "0.28.0", extension: true},
		{name: "local stable 0.28.0", version: "0.28.0", local: true, extension: true},
		{name: "stable 0.29.0", version: "0.29.0", extension: true},
		{name: "stable 1.0.0", version: "1.0.0", extension: true},
		{name: "edge unchanged", version: "0.28.0-pre4", channel: "edge", extension: true},
		{name: "older edge unchanged", version: "0.27.3", channel: "edge", extension: true},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			r := newExtrasRunWithLauncher(t, "1.0.1", tc.version)
			r.addProgram("claude", "exit 0")
			osName, arch := goosArch(t)
			log := r.stubCurl(osName, arch)
			var env []string
			if tc.channel != "" {
				env = append(env, "SPACEDOCK_CHANNEL="+tc.channel)
			}
			if tc.local {
				env = append(env, "SPACEDOCK_INSTALL_FROM="+r.dist, "SPACEDOCK_EXTRAS=1", "SPACEDOCK_EXTRAS_FROM="+r.extras)
			}
			stderr, code := r.runWith(env...)
			if code != 0 {
				t.Fatalf("install.sh exited %d:\n%s", code, stderr)
			}
			if _, err := os.Stat(filepath.Join(r.bin, "spacedock")); err != nil {
				t.Fatalf("launcher was not installed: %v", err)
			}
			urls, _ := os.ReadFile(log)
			for _, name := range []string{"alpha-tui", "alpha-client", "spacedock-alpha", "beta", "spacedock-beta"} {
				_, err := os.Stat(filepath.Join(r.bin, name))
				if installed := err == nil; installed != tc.extension {
					t.Errorf("%s installed=%v, want %v", name, installed, tc.extension)
				}
			}
			if !tc.extension {
				if strings.Contains(string(urls), "spacedock-dev/alpha/") || strings.Contains(string(urls), "spacedock-dev/beta/") {
					t.Errorf("binary-only install looked up extension releases:\n%s", urls)
				}
				if entries, _ := os.ReadDir(r.data); len(entries) != 0 {
					t.Errorf("binary-only install wrote extension data: %v", entries)
				}
			}
			if pluginStep := strings.Contains(r.calls(), "install --host claude"); pluginStep != tc.extension {
				t.Errorf("plugin bootstrap ran=%v, want %v; calls=%q", pluginStep, tc.extension, r.calls())
			}
		})
	}
}

func TestInstallExtrasInstallTheListedVersionWhateverGitHubListsNewest(t *testing.T) {
	for _, tc := range []struct{ channel, newest string }{
		{"stable", "v1.2.0"},
		{"edge", "v1.1.0-beta.1"},
	} {
		t.Run(tc.channel, func(t *testing.T) {
			r := newExtrasRun(t, "1.0.1")
			r.addProgram("claude", "exit 0")
			osName, arch := goosArch(t)
			log := r.stubCurl(osName, arch)

			stderr, code := r.runWith("SPACEDOCK_CHANNEL="+tc.channel, "STUB_EXTENSION_ROUTE="+tc.newest)
			urls, _ := os.ReadFile(log)
			if code != 0 || !strings.Contains(stderr, "installed beta v1.0.1") {
				t.Fatalf("exit=%d, want beta installed at the listed 1.0.1:\n%s", code, stderr)
			}
			if strings.Contains(string(urls), "download/"+tc.newest) {
				t.Errorf("a download was requested at the newest release %s:\n%s", tc.newest, urls)
			}
			if n := strings.Count(string(urls), "https://spacedock.md/latest-release/beta"); n != 1 {
				t.Errorf("the counted route was requested %d times for beta, want once:\n%s", n, urls)
			}
		})
	}
}

func TestInstallExtrasReplaceAProgramThatIsAheadOfTheListing(t *testing.T) {
	r := newExtrasRun(t, "1.1.0-beta.1")
	r.addProgram("claude", "exit 0")
	osName, arch := goosArch(t)
	r.stubCurl(osName, arch)
	writeTarGzFiles(t, filepath.Join(r.extras, "beta_1.0.1_"+osName+"_"+arch+".tar.gz"), map[string]string{
		"beta/beta": "#!/bin/sh\necho beta\n"})
	r.writeChecksums(r.extras)

	if stderr, code := r.runWith("SPACEDOCK_CHANNEL=edge", "STUB_LISTED_BETA=1.1.0-beta.1"); code != 0 || !strings.Contains(stderr, "installed beta v1.1.0-beta.1") {
		t.Fatalf("setup: exit=%d, want beta at 1.1.0-beta.1:\n%s", code, stderr)
	}
	stderr, code := r.runWith("SPACEDOCK_CHANNEL=edge", "STUB_LISTED_BETA=1.0.1")
	if code != 0 || !strings.Contains(stderr, "installed beta v1.0.1") {
		t.Fatalf("exit=%d, want beta replaced by the listed 1.0.1:\n%s", code, stderr)
	}
	if target, err := os.Readlink(filepath.Join(r.bin, "beta")); err != nil || !strings.Contains(target, filepath.Join("beta", "1.0.1")) {
		t.Errorf("beta links to %q (%v), want the 1.0.1 tree", target, err)
	}
}

func TestInstallExtrasInstallNothingWhenTheListingCannotBeRead(t *testing.T) {
	r := newExtrasRun(t, "1.0.1")
	r.addProgram("claude", "exit 0")
	osName, arch := goosArch(t)
	r.stubCurl(osName, arch)

	stderr, code := r.runWith("SPACEDOCK_CHANNEL=stable", "STUB_LISTING=fail")
	if code != 1 || !strings.Contains(stderr, "could not read the spacedock marketplace listing for alpha") {
		t.Errorf("exit=%d, want 1 naming the listing:\n%s", code, stderr)
	}
	for _, name := range []string{"alpha-tui", "beta"} {
		if _, err := os.Lstat(filepath.Join(r.bin, name)); err == nil {
			t.Errorf("%s was installed without a readable listing", name)
		}
	}
}

func TestInstallExtrasStableRefusesAPrereleaseTheListingNames(t *testing.T) {
	r := newExtrasRun(t, "1.0.1")
	r.addProgram("claude", "exit 0")
	osName, arch := goosArch(t)
	log := r.stubCurl(osName, arch)
	writeTarGzFiles(t, filepath.Join(r.extras, "beta_1.1.0-beta.1_"+osName+"_"+arch+".tar.gz"), map[string]string{
		"beta/beta": "#!/bin/sh\necho beta\n"})
	r.writeChecksums(r.extras)

	stderr, code := r.runWith("SPACEDOCK_CHANNEL=stable", "STUB_LISTED_BETA=1.1.0-beta.1")
	want := "refused beta 1.1.0-beta.1: the spacedock marketplace listing names a prerelease, and the stable channel never installs one"
	if code != 1 || !strings.Contains(stderr, want) {
		t.Errorf("exit=%d, want 1 and %q:\n%s", code, want, stderr)
	}
	if _, err := os.Lstat(filepath.Join(r.bin, "beta")); err == nil {
		t.Error("stable installed the prerelease the listing names")
	}
	if urls, _ := os.ReadFile(log); strings.Contains(string(urls), "1.1.0-beta.1") {
		t.Errorf("stable requested the prerelease:\n%s", urls)
	}
}

func TestInstallExtrasReadTheListingOverGitBeforeTheCachedRawFile(t *testing.T) {
	r := newExtrasRun(t, "1.0.1")
	r.addProgram("claude", "exit 0")
	osName, arch := goosArch(t)
	log := r.stubCurl(osName, arch)
	writeTarGzFiles(t, filepath.Join(r.extras, "beta_1.0.2_"+osName+"_"+arch+".tar.gz"), map[string]string{
		"beta/beta": "#!/bin/sh\necho beta\n"})
	r.writeChecksums(r.extras)

	stderr, code := r.runWith("SPACEDOCK_CHANNEL=stable", "STUB_GIT_LISTED_BETA=1.0.2")
	urls, _ := os.ReadFile(log)
	if code != 0 || !strings.Contains(stderr, "installed beta v1.0.2") {
		t.Fatalf("exit=%d, want beta at the git listing's 1.0.2, not the raw file's 1.0.1:\n%s", code, stderr)
	}
	if strings.Contains(string(urls), "raw.githubusercontent.com/spacedock-dev/marketplace") {
		t.Errorf("the raw listing was read although git served it:\n%s", urls)
	}
}
