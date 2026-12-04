// ABOUTME: Guards workflow supply-chain hygiene: every non-local action pinned to
// ABOUTME: a commit SHA, no Node below 22, and a read-only docs build workflow.
package release

import (
	"regexp"
	"sort"
	"strconv"
	"strings"
	"testing"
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

// TestDocsWorkflowIsReadOnly fails if the docs build check regains write access
// or a publish step: the published site is built by the landing repository.
func TestDocsWorkflowIsReadOnly(t *testing.T) {
	content, ok := readWorkflowFiles(t)["docs.yml"]
	if !ok {
		t.Fatal("docs.yml not found")
	}
	if strings.Contains(content, "contents: write") {
		t.Error("docs.yml grants `contents: write`; the strict build check needs `contents: read` only")
	}
	if !strings.Contains(content, "contents: read") {
		t.Error("docs.yml does not declare `contents: read`")
	}
	for _, needle := range []string{"actions-gh-pages", "publish_branch", "gh-pages"} {
		if strings.Contains(content, needle) {
			t.Errorf("docs.yml still references %q; GitHub Pages is not served for this repository", needle)
		}
	}
	if !strings.Contains(content, "mkdocs build --strict") {
		t.Error("docs.yml no longer runs `mkdocs build --strict`")
	}
}
