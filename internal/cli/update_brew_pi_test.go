package cli

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/spacedock-dev/spacedock/internal/testgit"
)

func TestBrewUpdateKeepsPiSubspaceWhenRepairIsRefused(t *testing.T) {
	root := stageBrewRepair(t, "spacedock", "3.0.1", "3.0.1", "")
	bin := filepath.Join(root, "bin")
	if err := os.Remove(filepath.Join(bin, "spacedock-compass")); err != nil {
		t.Fatal(err)
	}
	writeProgram(t, filepath.Join(bin, "spacedock-review"), "1.2.0")

	market := filepath.Join(root, "market")
	const listing = ".claude-plugin/marketplace.json"
	const published = `{"name":"spacedock","plugins":[{"name":"subspace","version":"1.1.0","source":{"source":"url","url":"https://github.com/example-fixture/subspace.git","ref":"v1.1.0"}}]}`
	testgit.InitRepo(t, market, "-q", "-b", "main")
	commitFixtureFile(t, market, listing, published, "Published Subspace release")
	const marketRepo = "example-fixture/market"
	const marketRemote = "https://github.com/" + marketRepo + ".git"
	rewriteGitHubRemotes(t, map[string]string{marketRemote: market})
	t.Setenv("SPACEDOCK_MARKETPLACE_SOURCE", marketRepo)
	t.Setenv("SPACEDOCK_EXTENSION_MARKETPLACE_SOURCE", market)
	claude := filepath.Join(root, "claude-profile")
	codex := filepath.Join(root, "codex-profile")
	t.Setenv("CLAUDE_CONFIG_DIR", claude)
	t.Setenv("CODEX_HOME", codex)
	for host, checkout := range map[string]string{
		"claude": filepath.Join(claude, "plugins", "marketplaces", "spacedock"),
		"codex":  filepath.Join(codex, ".tmp", "marketplaces", "spacedock"),
	} {
		brewFixtureGit(t, root, "clone", "-q", marketRemote, checkout)
		mustWrite(t, filepath.Join(root, host+"-registered"), checkout)
		mustWrite(t, filepath.Join(root, host+"-subspace"), "1.2.0")
	}

	t.Setenv("PI_CODING_AGENT_DIR", root)
	const original = `{"packages":["git:github.com/spacedock-dev/spacedock@stable","git:github.com/example-fixture/subspace@v1.2.0"]}`
	settings := filepath.Join(root, "settings.json")
	mustWrite(t, settings, original)
	pi := filepath.Join(bin, "pi")
	mustWrite(t, pi, `#!/bin/sh
set -eu
cd "$FIXTURE"
case "$*" in
'remove git:github.com/spacedock-dev/spacedock') ;;
'install git:github.com/spacedock-dev/spacedock@stable') echo 'pi install spacedock' >> changes ;;
'remove git:github.com/example-fixture/subspace') echo 'pi remove subspace' >> changes ;;
'install git:github.com/example-fixture/subspace@v1.1.0')
	sed 's/subspace@v1.2.0/subspace@v1.1.0/' settings.json > settings.new
	mv settings.new settings.json
	echo 'pi install subspace' >> changes ;;
*) printf 'unexpected Pi command: %s\n' "$*" >&2; exit 1 ;;
esac
`)
	if err := os.Chmod(pi, 0755); err != nil {
		t.Fatal(err)
	}

	out := runBrewRepairFixture(t, root, 1)
	if !strings.Contains(out, "the installed plugin is at 1.2.0. A repair to 1.1.0 would require a downgrade") {
		t.Fatalf("missing Subspace repair refusal:\n%s", out)
	}
	if got, err := os.ReadFile(settings); err != nil || string(got) != original {
		t.Errorf("Pi settings = %q, %v, want unchanged %q", got, err, original)
	}
	assertBrewRepairWrites(t, root, "pi install spacedock")
}

// With no Claude Code or Codex on PATH no host refresh runs, so nothing refuses a
// repair. The Pi package itself must not move back to an older listing release, and
// must still move forward to a newer one.
func TestBrewUpdateMovesPiSubspaceOnlyForwardWithoutHostRefresh(t *testing.T) {
	for _, tc := range []struct {
		name, pinned, program, writes, message string
	}{
		{"downgrade", "v1.2.0", "1.2.0", "pi install spacedock",
			"spacedock update: the subspace Pi package is at 1.2.0. A repair to 1.1.0 would require a downgrade, so it was left unchanged"},
		{"advance", "v1.0.0", "1.1.0", "pi install spacedock\npi remove subspace\npi install subspace", ""},
	} {
		t.Run(tc.name, func(t *testing.T) {
			root := stageBrewRepair(t, "spacedock", "", "", "")
			bin := filepath.Join(root, "bin")
			for _, name := range []string{"spacedock-compass", "claude", "codex"} {
				if err := os.Remove(filepath.Join(bin, name)); err != nil {
					t.Fatal(err)
				}
			}
			writeProgram(t, filepath.Join(bin, "spacedock-review"), tc.program)
			market := filepath.Join(root, "extension-market")
			writeFileWithDirs(t, filepath.Join(market, ".claude-plugin", "marketplace.json"),
				`{"name":"spacedock","plugins":[{"name":"subspace","version":"1.1.0","source":{"source":"url","url":"https://github.com/example-fixture/subspace.git","ref":"v1.1.0"}}]}`)
			t.Setenv("SPACEDOCK_EXTENSION_MARKETPLACE_SOURCE", market)

			t.Setenv("PI_CODING_AGENT_DIR", root)
			original := `{"packages":["git:github.com/spacedock-dev/spacedock@stable","git:github.com/example-fixture/subspace@` + tc.pinned + `"]}`
			settings := filepath.Join(root, "settings.json")
			mustWrite(t, settings, original)
			pi := filepath.Join(bin, "pi")
			mustWrite(t, pi, `#!/bin/sh
set -eu
cd "$FIXTURE"
case "$*" in
'remove git:github.com/spacedock-dev/spacedock') ;;
'install git:github.com/spacedock-dev/spacedock@stable') echo 'pi install spacedock' >> changes ;;
'remove git:github.com/example-fixture/subspace') echo 'pi remove subspace' >> changes ;;
'install git:github.com/example-fixture/subspace@v1.1.0')
	sed 's/subspace@v[0-9.]*/subspace@v1.1.0/' settings.json > settings.new
	mv settings.new settings.json
	echo 'pi install subspace' >> changes ;;
*) printf 'unexpected Pi command: %s\n' "$*" >&2; exit 1 ;;
esac
`)
			if err := os.Chmod(pi, 0755); err != nil {
				t.Fatal(err)
			}

			out := runBrewRepairFixture(t, root, 0)
			if tc.message != "" && !strings.Contains(out, tc.message) {
				t.Fatalf("missing Pi Subspace downgrade refusal:\n%s", out)
			}
			assertBrewRepairWrites(t, root, tc.writes)
			want := original
			if tc.message == "" {
				want = strings.Replace(original, "subspace@"+tc.pinned, "subspace@v1.1.0", 1)
			}
			if got, err := os.ReadFile(settings); err != nil || string(got) != want {
				t.Errorf("Pi settings = %q, %v, want %q", got, err, want)
			}
		})
	}
}
