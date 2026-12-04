// ABOUTME: Guards workflow supply-chain hygiene: every non-local action pinned to
// ABOUTME: a commit SHA, no Node below 22, and a read-only docs build workflow.
package release

import (
	"strings"
	"testing"
)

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
