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

// usesLine matches any workflow `uses:` step key (list item or mapping key) and
// captures the raw reference and whatever follows it on the line.
var usesLine = regexp.MustCompile(`^\s*(?:-\s+)?uses:\s*(\S+)(.*)$`)

// shaPinnedRef is an action reference pinned to a full 40-hex commit SHA.
var shaPinnedRef = regexp.MustCompile(`^[\w.-]+/[\w.-]+(?:/[\w./-]+)?@[0-9a-f]{40}$`)

// versionComment is the trailing human-readable tag on a SHA-pinned line.
var versionComment = regexp.MustCompile(`^\s+#\s*v\d+(?:\.\d+){0,2}\s*$`)

// unpinnedUses returns a description of every `uses:` line in content that is
// not a local `./` action and is not pinned to a commit SHA with a trailing
// `# vX.Y.Z` comment.
func unpinnedUses(file, content string) []string {
	var bad []string
	for i, line := range strings.Split(content, "\n") {
		m := usesLine.FindStringSubmatch(line)
		if m == nil {
			continue
		}
		ref, rest := m[1], m[2]
		if strings.HasPrefix(ref, "./") {
			continue
		}
		switch {
		case !shaPinnedRef.MatchString(ref):
			bad = append(bad, file+":"+strconv.Itoa(i+1)+": "+ref+" is not pinned to a 40-hex commit SHA")
		case !versionComment.MatchString(rest):
			bad = append(bad, file+":"+strconv.Itoa(i+1)+": "+ref+" lacks a trailing `# vX.Y.Z` version comment")
		}
	}
	return bad
}

// nodeVersionLine captures the value of a `node-version:` input.
var nodeVersionLine = regexp.MustCompile(`^\s*node-version:\s*["']?([^"'\s#]+)`)

// minNodeMajor is the oldest Node major a workflow may set up. Node 20 is
// end-of-life and its bundled OpenSSL 3.0 cannot negotiate post-quantum key
// exchange.
const minNodeMajor = 22

// oldNodeVersions returns every `node-version:` line whose leading major is
// below minNodeMajor. Non-numeric values (`lts/*`, expressions) are skipped.
func oldNodeVersions(file, content string) []string {
	var bad []string
	for i, line := range strings.Split(content, "\n") {
		m := nodeVersionLine.FindStringSubmatch(line)
		if m == nil {
			continue
		}
		majorText := strings.SplitN(strings.TrimPrefix(m[1], "v"), ".", 2)[0]
		major, err := strconv.Atoi(majorText)
		if err != nil {
			continue
		}
		if major < minNodeMajor {
			bad = append(bad, file+":"+strconv.Itoa(i+1)+": node-version "+m[1]+" is below "+strconv.Itoa(minNodeMajor))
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
	cases := map[string]bool{
		"      - uses: actions/checkout@v5":                                                     false,
		"        uses: actions/checkout@main":                                                   false,
		"      - uses: actions/checkout@fbc6f3992d24b796d5a048ff273f7fcc4a7b6c09":               false,
		"      - uses: actions/checkout@fbc6f3992d24b796d5a048ff273f7fcc4a7b6c09 # v5.1.0":      true,
		"        uses: github/codeql-action/init@fbc6f3992d24b796d5a048ff273f7fcc4a7b6c09 # v3": true,
		"      - uses: ./.github/actions/local":                                                 true,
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
	if got := oldNodeVersions("fixture.yml", `          node-version: "20"`); len(got) != 1 {
		t.Errorf("guard did not flag node-version 20: %v", got)
	}
	if got := oldNodeVersions("fixture.yml", `          node-version: "24"`); len(got) != 0 {
		t.Errorf("guard flagged node-version 24: %v", got)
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
