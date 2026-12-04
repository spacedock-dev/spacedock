// ABOUTME: Test-only yaml.v3 helpers that read GitHub workflow files and pull out
// ABOUTME: every `uses:` ref and `node-version` value from the parsed node tree.
package release

import (
	"os"
	"path/filepath"
	"reflect"
	"sort"
	"strings"
	"testing"

	"gopkg.in/yaml.v3"
)

// usesRef is one `uses:` value found in a workflow: the ref text, its line, and
// the comment that trails it (e.g. "# v5.1.0" on a SHA pin).
type usesRef struct {
	line    int
	ref     string
	comment string
}

// nodeVersionRef is one `node-version` or `node-version-file` value. value is
// empty when the YAML value is not a scalar the guard can read.
type nodeVersionRef struct {
	line  int
	key   string
	value string
}

// readWorkflowFiles returns the name and text of every workflow file in the
// repository's .github/workflows directory.
func readWorkflowFiles(t *testing.T) map[string]string {
	t.Helper()
	dir := filepath.Join("..", "..", ".github", "workflows")
	files := readWorkflowDir(t, dir)
	if len(files) == 0 {
		t.Fatalf("no workflow files found under %s", dir)
	}
	return files
}

// readWorkflowDir returns the name and text of every `.yml` and `.yaml` file in
// dir, the two extensions GitHub runs as workflows.
func readWorkflowDir(t *testing.T, dir string) map[string]string {
	t.Helper()
	entries, err := os.ReadDir(dir)
	if err != nil {
		t.Fatal(err)
	}
	files := map[string]string{}
	for _, e := range entries {
		ext := filepath.Ext(e.Name())
		if e.IsDir() || (ext != ".yml" && ext != ".yaml") {
			continue
		}
		data, err := os.ReadFile(filepath.Join(dir, e.Name()))
		if err != nil {
			t.Fatal(err)
		}
		files[e.Name()] = string(data)
	}
	return files
}

// walkMappingPairs calls fn for every key/value pair of every mapping in the
// tree rooted at n, in document order. Alias values are resolved to their
// anchor so `uses: *ref` is seen as the anchored scalar.
func walkMappingPairs(n *yaml.Node, fn func(key, value *yaml.Node)) {
	if n == nil {
		return
	}
	if n.Kind == yaml.MappingNode {
		for i := 0; i+1 < len(n.Content); i += 2 {
			value := n.Content[i+1]
			if value.Kind == yaml.AliasNode && value.Alias != nil {
				value = value.Alias
			}
			fn(n.Content[i], value)
		}
	}
	for _, c := range n.Content {
		walkMappingPairs(c, fn)
	}
}

func parseWorkflowYAML(content string) (*yaml.Node, error) {
	var doc yaml.Node
	if err := yaml.Unmarshal([]byte(content), &doc); err != nil {
		return nil, err
	}
	return &doc, nil
}

// workflowUses returns every `uses` value in the workflow: step actions and
// job-level reusable workflows, in any YAML spelling (block, flow, quoted key,
// value on the next line). Text inside `run:` scripts is a scalar, so a
// `uses:` written there is never collected. A non-scalar `uses` value is
// returned with an empty ref so the caller fails it.
func workflowUses(content string) ([]usesRef, error) {
	doc, err := parseWorkflowYAML(content)
	if err != nil {
		return nil, err
	}
	var refs []usesRef
	walkMappingPairs(doc, func(key, value *yaml.Node) {
		if key.Kind != yaml.ScalarNode || key.Value != "uses" {
			return
		}
		r := usesRef{line: value.Line, comment: value.LineComment}
		if value.Kind == yaml.ScalarNode {
			r.ref = value.Value
		}
		if r.comment == "" {
			r.comment = key.LineComment
		}
		refs = append(refs, r)
	})
	return refs, nil
}

// workflowNodeVersions returns every `node-version` and `node-version-file`
// value in the workflow. A sequence value (a matrix list) yields one entry per
// element.
func workflowNodeVersions(content string) ([]nodeVersionRef, error) {
	doc, err := parseWorkflowYAML(content)
	if err != nil {
		return nil, err
	}
	var refs []nodeVersionRef
	walkMappingPairs(doc, func(key, value *yaml.Node) {
		if key.Kind != yaml.ScalarNode || (key.Value != "node-version" && key.Value != "node-version-file") {
			return
		}
		items := []*yaml.Node{value}
		if value.Kind == yaml.SequenceNode {
			items = value.Content
		}
		for _, item := range items {
			r := nodeVersionRef{line: item.Line, key: key.Value}
			if item.Kind == yaml.ScalarNode {
				r.value = item.Value
			}
			refs = append(refs, r)
		}
	})
	return refs, nil
}

// TestReadWorkflowDirIncludesYAML: GitHub runs both `.yml` and `.yaml` files
// under .github/workflows, so the guards must read both.
func TestReadWorkflowDirIncludesYAML(t *testing.T) {
	dir := t.TempDir()
	for name, body := range map[string]string{"a.yml": "on: push\n", "b.yaml": "on: push\n", "c.txt": "x\n"} {
		if err := os.WriteFile(filepath.Join(dir, name), []byte(body), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	files := readWorkflowDir(t, dir)
	var names []string
	for name := range files {
		names = append(names, name)
	}
	sort.Strings(names)
	if want := []string{"a.yml", "b.yaml"}; !reflect.DeepEqual(names, want) {
		t.Errorf("readWorkflowDir = %v, want %v", names, want)
	}
}

// TestWorkflowUsesSeesAllShapes: every YAML spelling of a `uses:` key is
// collected, and `uses:` text inside a `run:` script is not.
func TestWorkflowUsesSeesAllShapes(t *testing.T) {
	const content = `on: push
jobs:
  a:
    steps:
      - {uses: a/b@v4}
      - "uses": a/c@main
      - uses:
          a/e@v2
      - run: |
          echo "uses: a/d@v1"
          uses: a/g@v1
      - uses: a/f@fbc6f3992d24b796d5a048ff273f7fcc4a7b6c09 # v1.2.3
  reuse:
    uses: org/repo/.github/workflows/x.yml@v1
`
	refs, err := workflowUses(content)
	if err != nil {
		t.Fatal(err)
	}
	var got []string
	for _, r := range refs {
		got = append(got, r.ref)
		if strings.Contains(r.ref, "a/d@") || strings.Contains(r.ref, "a/g@") {
			t.Errorf("collected %q from a run: script", r.ref)
		}
	}
	want := []string{"a/b@v4", "a/c@main", "a/e@v2", "a/f@fbc6f3992d24b796d5a048ff273f7fcc4a7b6c09", "org/repo/.github/workflows/x.yml@v1"}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("workflowUses refs = %v, want %v", got, want)
	}
	if refs[3].comment != "# v1.2.3" {
		t.Errorf("comment on SHA pin = %q, want %q", refs[3].comment, "# v1.2.3")
	}
}

// TestNodeVersionGuardFailsClosed: any node-version that is not a plain
// version at or above minNodeMajor is flagged, including values the guard
// cannot evaluate (aliases, ranges, expressions, version files).
func TestNodeVersionGuardFailsClosed(t *testing.T) {
	wrap := func(with string) string {
		return "on: push\njobs:\n  a:\n    steps:\n      - uses: actions/setup-node@x\n        with:\n" + with
	}
	flagged := map[string]string{
		"lts/*":             "          node-version: lts/*\n",
		"lts/iron":          "          node-version: lts/iron\n",
		">=18":              "          node-version: \">=18\"\n",
		"^20":               "          node-version: ^20\n",
		"20":                "          node-version: \"20\"\n",
		"18.x":              "          node-version: 18.x\n",
		"next-line 18":      "          node-version:\n            18\n",
		"matrix expression": "          node-version: ${{ matrix.node }}\n",
		"node-version-file": "          node-version-file: .nvmrc\n",
		"sequence with 18":  "          node-version: [18, 24]\n",
	}
	for name, with := range flagged {
		if got := oldNodeVersions("fixture.yml", wrap(with)); len(got) == 0 {
			t.Errorf("%s: not flagged", name)
		}
	}
	allowed := map[string]string{
		"24":     "          node-version: \"24\"\n",
		"22":     "          node-version: 22\n",
		"24.1.0": "          node-version: 24.1.0\n",
	}
	for name, with := range allowed {
		if got := oldNodeVersions("fixture.yml", wrap(with)); len(got) != 0 {
			t.Errorf("%s: flagged: %v", name, got)
		}
	}
}
