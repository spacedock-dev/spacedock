// ABOUTME: Guards workflow supply-chain hygiene: every non-local action pinned to
// ABOUTME: a commit SHA, no Node below 22, and a read-only docs build workflow.
package release

import (
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"testing"

	"gopkg.in/yaml.v3"
)

// shaPinnedRef is an action reference pinned to a full 40-hex commit SHA.
var shaPinnedRef = regexp.MustCompile(`^[\w.-]+/[\w.-]+(?:/[\w./-]+)?@[0-9a-f]{40}$`)

// versionComment is the trailing human-readable tag on a SHA-pinned line, as
// yaml.v3 reports it (LineComment keeps the leading `#`).
var versionComment = regexp.MustCompile(`^#\s*v\d+(?:\.\d+){0,2}\s*$`)

// unpinnedUses returns a description of every `uses:` line in content that is
// not a local `./` action and is not pinned to a commit SHA with a trailing
// `# vX.Y.Z` comment.
func unpinnedUses(file, content string) []string {
	refs, err := workflowUses(content)
	if err != nil {
		return []string{file + ": cannot parse workflow YAML: " + err.Error()}
	}
	var bad []string
	for _, r := range refs {
		where := file + ":" + strconv.Itoa(r.line) + ": "
		switch {
		case strings.HasPrefix(r.ref, "./"):
		case !shaPinnedRef.MatchString(r.ref):
			bad = append(bad, where+strconv.Quote(r.ref)+" is not pinned to a 40-hex commit SHA")
		case !versionComment.MatchString(r.comment):
			bad = append(bad, where+r.ref+" lacks a trailing `# vX.Y.Z` version comment")
		}
	}
	return bad
}

// plainNodeVersion is the only node-version shape the guard can evaluate: an
// exact major, major.minor or major.minor.patch, optionally with a leading v.
var plainNodeVersion = regexp.MustCompile(`^v?(\d+)(?:\.\d+){0,2}$`)

// minNodeMajor is the oldest Node major a workflow may set up. Node 20 is
// end-of-life and its bundled OpenSSL 3.0 cannot negotiate post-quantum key
// exchange.
const minNodeMajor = 22

// oldNodeVersions returns every node-version value below minNodeMajor. It
// fails closed: aliases (`lts/*`), ranges, expressions, non-scalar values and
// `node-version-file` are flagged too, because the guard cannot tell which
// Node they resolve to.
func oldNodeVersions(file, content string) []string {
	refs, err := workflowNodeVersions(content)
	if err != nil {
		return []string{file + ": cannot parse workflow YAML: " + err.Error()}
	}
	var bad []string
	for _, r := range refs {
		where := file + ":" + strconv.Itoa(r.line) + ": "
		if r.key == "node-version-file" {
			bad = append(bad, where+"node-version-file cannot be checked; set node-version to a major at or above "+strconv.Itoa(minNodeMajor))
			continue
		}
		m := plainNodeVersion.FindStringSubmatch(r.value)
		if m == nil {
			bad = append(bad, where+"node-version "+strconv.Quote(r.value)+" is not a plain version the guard can check; use a major at or above "+strconv.Itoa(minNodeMajor))
			continue
		}
		if major, _ := strconv.Atoi(m[1]); major < minNodeMajor {
			bad = append(bad, where+"node-version "+r.value+" is below "+strconv.Itoa(minNodeMajor))
		}
	}
	return bad
}

func sortedWorkflowNames(files map[string]string) []string {
	names := make([]string, 0, len(files))
	for name := range files {
		names = append(names, name)
	}
	sort.Strings(names)
	return names
}

// TestWorkflowActionsPinnedToCommitSHA fails if any workflow references a
// third-party or GitHub action by a mutable tag or branch instead of a commit.
func TestWorkflowActionsPinnedToCommitSHA(t *testing.T) {
	files := readWorkflowFiles(t)
	for _, name := range sortedWorkflowNames(files) {
		for _, msg := range unpinnedUses(name, files[name]) {
			t.Error(msg)
		}
	}
}

// TestWorkflowPinGuardRejectsTagRef proves the pin check is load-bearing.
func TestWorkflowPinGuardRejectsTagRef(t *testing.T) {
	const sha = "fbc6f3992d24b796d5a048ff273f7fcc4a7b6c09"
	cases := map[string]bool{
		"      - uses: actions/checkout@v5":                                                false,
		"        uses: actions/checkout@main":                                              false,
		"      - uses: actions/checkout@" + sha:                                            false,
		"      - uses: actions/checkout@" + sha + " # v5.1.0":                              true,
		"        uses: github/codeql-action/init@" + sha + " # v3":                         true,
		"      - uses: ./.github/actions/local":                                            true,
		"      - uses: actions/checkout@fbc6f39 # v5.1.0":                                  false,
		"      - uses: actions/checkout@" + strings.ToUpper(sha) + " # v5.1.0":             false,
		"      - uses: actions/checkout@zbc6f3992d24b796d5a048ff273f7fcc4a7b6c09 # v5.1.0": false,
		"      - uses: docker://alpine:3.20":                                               false,
		"      - uses: \"actions/checkout@v5\"":                                            false,
		"      - uses: \"actions/checkout@" + sha + "\" # v5.1.0":                          true,
		"      - uses: actions/checkout@" + sha + " # pinned":                              false,
	}
	for line, wantOK := range cases {
		gotOK := len(unpinnedUses("fixture.yml", line)) == 0
		if gotOK != wantOK {
			t.Errorf("%q: pinned=%v, want %v", line, gotOK, wantOK)
		}
	}
}

// TestWorkflowsSetUpCurrentNode fails if any workflow sets up an end-of-life
// Node major.
func TestWorkflowsSetUpCurrentNode(t *testing.T) {
	files := readWorkflowFiles(t)
	for _, name := range sortedWorkflowNames(files) {
		for _, msg := range oldNodeVersions(name, files[name]) {
			t.Error(msg)
		}
	}
}

// docsDeployActions are the action names that publish a Pages site.
var docsDeployActions = []string{"deploy-pages", "upload-pages-artifact", "actions-gh-pages"}

// docsWorkflowViolations returns every way the docs workflow could publish or
// write: a top-level or job permission other than read/none (or read-all), a
// job that inherits the repository default token because neither it nor the
// workflow sets permissions, a `run:` that deploys with gh-deploy or pushes to
// gh-pages, or a Pages deploy action. It also requires a `mkdocs build
// --strict` step. The workflow is parsed, so spacing and flow style do not
// hide a grant.
func docsWorkflowViolations(content string) []string {
	var wf map[string]any
	if err := yaml.Unmarshal([]byte(content), &wf); err != nil {
		return []string{"cannot parse docs workflow YAML: " + err.Error()}
	}
	var bad []string
	topPerms, hasTop := wf["permissions"]
	if hasTop {
		bad = append(bad, permissionViolations("top-level", topPerms)...)
	}
	jobs, _ := wf["jobs"].(map[string]any)
	if len(jobs) == 0 {
		return append(bad, "docs workflow has no jobs")
	}
	checkUses := func(where string, v any) {
		uses, _ := v.(string)
		for _, action := range docsDeployActions {
			if strings.Contains(uses, action) {
				bad = append(bad, where+" uses "+uses+"; the published site is built by the landing repository")
			}
		}
	}
	strict := false
	for _, name := range sortedKeys(jobs) {
		where := "job " + name
		job, ok := jobs[name].(map[string]any)
		if !ok {
			bad = append(bad, where+" is not a mapping")
			continue
		}
		if perms, ok := job["permissions"]; ok {
			bad = append(bad, permissionViolations(where, perms)...)
		} else if !hasTop {
			bad = append(bad, where+" sets no permissions and the workflow sets none, so it gets the repository default token")
		}
		checkUses(where, job["uses"])
		steps, _ := job["steps"].([]any)
		for i, raw := range steps {
			step, _ := raw.(map[string]any)
			stepWhere := where + " step " + strconv.Itoa(i+1)
			checkUses(stepWhere, step["uses"])
			run, _ := step["run"].(string)
			if strings.Contains(run, "gh-deploy") || strings.Contains(run, "gh-pages") {
				bad = append(bad, stepWhere+" runs a gh-pages deploy: "+strconv.Quote(strings.TrimSpace(run)))
			}
			if strings.Contains(run, "mkdocs build") && strings.Contains(run, "--strict") {
				strict = true
			}
		}
	}
	if !strict {
		bad = append(bad, "docs workflow no longer runs `mkdocs build --strict`")
	}
	return bad
}

// permissionViolations accepts `read-all`, an empty map, or a map whose every
// value is read or none. Anything else, including `write-all` and an empty
// `permissions:` value, is a violation.
func permissionViolations(where string, v any) []string {
	switch p := v.(type) {
	case string:
		if p == "read-all" {
			return nil
		}
		return []string{where + " permissions are " + strconv.Quote(p) + ", not read-only"}
	case map[string]any:
		var bad []string
		for _, scope := range sortedKeys(p) {
			if level, _ := p[scope].(string); level != "read" && level != "none" {
				bad = append(bad, where+" grants "+scope+": "+fmt.Sprint(p[scope]))
			}
		}
		return bad
	default:
		return []string{where + " permissions value " + fmt.Sprint(v) + " is not read-only"}
	}
}

func sortedKeys(m map[string]any) []string {
	keys := make([]string, 0, len(m))
	for k := range m {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	return keys
}

// TestDocsWorkflowIsReadOnly fails if the docs build check could write to the
// repository or publish a site: the published site is built by the landing
// repository.
func TestDocsWorkflowIsReadOnly(t *testing.T) {
	content, ok := readWorkflowFiles(t)["docs.yml"]
	if !ok {
		t.Fatal("docs.yml not found")
	}
	for _, msg := range docsWorkflowViolations(content) {
		t.Error("docs.yml: " + msg)
	}
}

// docsFixture is a minimal read-only docs build workflow; the rejection table
// mutates it one property at a time.
const docsFixture = `name: docs
on:
  pull_request:
jobs:
  build:
    runs-on: ubuntu-latest
    permissions:
      contents: read
    steps:
      - uses: actions/checkout@fbc6f3992d24b796d5a048ff273f7fcc4a7b6c09 # v5.1.0
      - run: pip install -r docs/requirements.txt
      - run: mkdocs build --strict
`

func docsMutation(t *testing.T, old, new string) string {
	t.Helper()
	if !strings.Contains(docsFixture, old) {
		t.Fatalf("docsFixture has no %q", old)
	}
	return strings.Replace(docsFixture, old, new, 1)
}

// TestDocsReadOnlyGuardRejects proves docsWorkflowViolations reads the parsed
// workflow: every write grant, deploy step and deploy action is caught however
// it is spelled, and the strict build must stay.
func TestDocsReadOnlyGuardRejects(t *testing.T) {
	const extraJob = "\n  publish:\n    runs-on: ubuntu-latest\n"
	rejected := map[string]string{
		"top-level write-all":       docsMutation(t, "jobs:\n", "permissions: write-all\njobs:\n"),
		"top-level contents write":  docsMutation(t, "jobs:\n", "permissions:\n  contents: write\njobs:\n"),
		"job write-all":             docsMutation(t, "    permissions:\n      contents: read\n", "    permissions: write-all\n"),
		"job pages write":           docsMutation(t, "      contents: read\n", "      contents: read\n      pages: write\n"),
		"job id-token write":        docsMutation(t, "      contents: read\n", "      contents: read\n      id-token: write\n"),
		"contents write, 2 spaces":  docsMutation(t, "      contents: read\n", "      contents:  write\n"),
		"flow-style contents write": docsMutation(t, "    permissions:\n      contents: read\n", "    permissions: {contents: write}\n"),
		"extra job with write":      docsFixture + extraJob[1:] + "    permissions:\n      contents: write\n    steps:\n      - run: echo hi\n",
		"extra job, default token":  docsFixture + extraJob[1:] + "    steps:\n      - run: echo hi\n",
		"mkdocs gh-deploy step":     docsMutation(t, "      - run: mkdocs build --strict\n", "      - run: mkdocs build --strict\n      - run: mkdocs gh-deploy --force\n"),
		"git push to gh-pages":      docsMutation(t, "      - run: mkdocs build --strict\n", "      - run: mkdocs build --strict\n      - run: |\n          git push origin HEAD:gh-pages\n"),
		"deploy-pages action":       docsMutation(t, "      - run: mkdocs build --strict\n", "      - run: mkdocs build --strict\n      - uses: actions/deploy-pages@v4\n"),
		"upload-pages-artifact":     docsMutation(t, "      - run: mkdocs build --strict\n", "      - run: mkdocs build --strict\n      - uses: actions/upload-pages-artifact@v3\n"),
		"actions-gh-pages":          docsMutation(t, "      - run: mkdocs build --strict\n", "      - run: mkdocs build --strict\n      - uses: peaceiris/actions-gh-pages@v4\n"),
		"strict build removed":      docsMutation(t, "mkdocs build --strict", "mkdocs build"),
		"unparsable":                docsFixture + "  bad: [\n",
	}
	for name, content := range rejected {
		if got := docsWorkflowViolations(content); len(got) == 0 {
			t.Errorf("%s: not flagged", name)
		}
	}
	allowed := map[string]string{
		"fixture":                docsFixture,
		"contents none":          docsMutation(t, "contents: read", "contents: none"),
		"empty job permissions":  docsMutation(t, "    permissions:\n      contents: read\n", "    permissions: {}\n"),
		"top-level read-all":     docsMutation(t, "jobs:\n", "permissions: read-all\njobs:\n"),
		"top-level read, no job": strings.Replace(docsMutation(t, "jobs:\n", "permissions:\n  contents: read\njobs:\n"), "    permissions:\n      contents: read\n", "", 1),
	}
	for name, content := range allowed {
		if got := docsWorkflowViolations(content); len(got) != 0 {
			t.Errorf("%s: flagged: %v", name, got)
		}
	}
}

// TestDependabotUpdatesGitHubActions: the SHA pins only stay current if
// Dependabot proposes the bumps, so its github-actions entry must not vanish.
func TestDependabotUpdatesGitHubActions(t *testing.T) {
	data, err := os.ReadFile(filepath.Join("..", "..", ".github", "dependabot.yml"))
	if err != nil {
		t.Fatalf("read .github/dependabot.yml: %v", err)
	}
	var cfg struct {
		Version int `yaml:"version"`
		Updates []struct {
			Ecosystem string `yaml:"package-ecosystem"`
			Directory string `yaml:"directory"`
			Schedule  struct {
				Interval string `yaml:"interval"`
			} `yaml:"schedule"`
			Groups map[string]any `yaml:"groups"`
		} `yaml:"updates"`
	}
	if err := yaml.Unmarshal(data, &cfg); err != nil {
		t.Fatalf("parse .github/dependabot.yml: %v", err)
	}
	if cfg.Version != 2 {
		t.Errorf("dependabot.yml version = %d, want 2", cfg.Version)
	}
	found := false
	for _, u := range cfg.Updates {
		if u.Ecosystem != "github-actions" {
			continue
		}
		found = true
		if u.Directory != "/" {
			t.Errorf("github-actions directory = %q, want \"/\"", u.Directory)
		}
		if u.Schedule.Interval == "" {
			t.Error("github-actions entry has no schedule interval")
		}
		if len(u.Groups) == 0 {
			t.Error("github-actions entry has no group, so each action bump opens its own PR")
		}
	}
	if !found {
		t.Error("dependabot.yml has no github-actions update entry")
	}
}
