// ABOUTME: Guards build provenance: a separate attest job, the only holder of
// ABOUTME: id-token, signs every release archive and checksums.txt goreleaser built.
package release

import (
	"fmt"
	"os"
	"path"
	"path/filepath"
	"sort"
	"strings"
	"testing"

	"gopkg.in/yaml.v3"
)

// attestJobName is the job that signs provenance. It alone may hold id-token.
const attestJobName = "attest"

// distArtifactName is the run artifact that carries goreleaser's output from
// the goreleaser job to the attest job.
const distArtifactName = "release-dist"

type provenanceStep struct {
	Name            string            `yaml:"name"`
	ID              string            `yaml:"id"`
	Uses            string            `yaml:"uses"`
	Run             string            `yaml:"run"`
	If              yaml.Node         `yaml:"if"`
	ContinueOnError yaml.Node         `yaml:"continue-on-error"`
	With            map[string]string `yaml:"with"`
}

type provenanceJob struct {
	Needs           needsList         `yaml:"needs"`
	If              yaml.Node         `yaml:"if"`
	ContinueOnError yaml.Node         `yaml:"continue-on-error"`
	Permissions     yaml.Node         `yaml:"permissions"`
	Outputs         map[string]string `yaml:"outputs"`
	Steps           []provenanceStep  `yaml:"steps"`
}

// provenanceWorkflow is the slice of a workflow the provenance guard reads.
type provenanceWorkflow struct {
	Permissions yaml.Node                `yaml:"permissions"`
	Jobs        map[string]provenanceJob `yaml:"jobs"`
}

func present(n yaml.Node) bool { return n.Kind != 0 }

// grantedPermission reports the access a `permissions:` node grants for scope:
// "" when the node is absent or does not name it, the scalar for the
// `write-all` / `read-all` shorthands, else the mapped value.
func grantedPermission(node yaml.Node, scope string) string {
	switch node.Kind {
	case yaml.ScalarNode:
		switch node.Value {
		case "write-all":
			return "write"
		case "read-all":
			return "read"
		}
	case yaml.MappingNode:
		for i := 0; i+1 < len(node.Content); i += 2 {
			if node.Content[i].Value == scope {
				return node.Content[i+1].Value
			}
		}
	}
	return ""
}

// permissionMap returns a mapping `permissions:` node as a map, or nil for any
// other shape.
func permissionMap(node yaml.Node) map[string]string {
	if node.Kind != yaml.MappingNode {
		return nil
	}
	m := map[string]string{}
	for i := 0; i+1 < len(node.Content); i += 2 {
		m[node.Content[i].Value] = node.Content[i+1].Value
	}
	return m
}

// subjectPatterns splits a multi-line and/or comma-separated path input into
// cleaned glob patterns.
func subjectPatterns(input string) []string {
	var patterns []string
	for _, line := range strings.Split(input, "\n") {
		for _, p := range strings.Split(line, ",") {
			if p = strings.TrimSpace(p); p != "" {
				patterns = append(patterns, path.Clean(p))
			}
		}
	}
	return patterns
}

// uncoveredFiles returns each of archives plus checksums.txt, under distDir,
// that no pattern in input matches.
func uncoveredFiles(input string, archives []string, distDir string) []string {
	patterns := subjectPatterns(input)
	var missing []string
	for _, name := range append(append([]string{}, archives...), "checksums.txt") {
		file := path.Clean(distDir + "/" + name)
		matched := false
		for _, p := range patterns {
			if ok, _ := path.Match(p, file); ok {
				matched = true
				break
			}
		}
		if !matched {
			missing = append(missing, file)
		}
	}
	return missing
}

func isAttestAction(uses string) bool {
	return strings.HasPrefix(uses, "actions/attest@") || strings.HasPrefix(uses, "actions/attest-build-provenance@")
}

// assertReleaseAttestsProvenance checks the release workflow's provenance
// shape: the goreleaser job uploads exactly what it built as a run artifact
// right after goreleaser and holds no OIDC or attestation grant; a separate
// attest job, the only id-token holder, downloads that artifact, checks it,
// and attests every archive and checksums.txt; nothing waits on attest.
func assertReleaseAttestsProvenance(workflow string, archives []string, distDir string) error {
	distDir = path.Clean(distDir)
	var doc provenanceWorkflow
	if err := yaml.Unmarshal([]byte(workflow), &doc); err != nil {
		return fmt.Errorf("parse workflow: %v", err)
	}
	if doc.Permissions.Kind != yaml.MappingNode {
		return fmt.Errorf("workflow-level permissions must be an explicit mapping, not %q", doc.Permissions.Value)
	}
	if grantedPermission(doc.Permissions, "id-token") == "write" {
		return fmt.Errorf("workflow-level permissions grant id-token: write to every job")
	}

	var names []string
	for name := range doc.Jobs {
		names = append(names, name)
	}
	sort.Strings(names)

	carrier := ""
	for _, name := range names {
		for _, step := range doc.Jobs[name].Steps {
			if strings.HasPrefix(step.Uses, "goreleaser/goreleaser-action@") {
				if carrier != "" && carrier != name {
					return fmt.Errorf("jobs %q and %q both run goreleaser", carrier, name)
				}
				carrier = name
			}
		}
	}
	if carrier == "" {
		return fmt.Errorf("no job runs the goreleaser action")
	}

	for _, name := range names {
		job := doc.Jobs[name]
		if name != attestJobName && grantedPermission(job.Permissions, "id-token") == "write" {
			return fmt.Errorf("job %q grants id-token: write; only the %q job may", name, attestJobName)
		}
		for _, need := range job.Needs {
			if need == attestJobName {
				return fmt.Errorf("job %q needs %q; nothing may wait on attestation", name, attestJobName)
			}
		}
		if name != attestJobName {
			for _, step := range job.Steps {
				if isAttestAction(step.Uses) {
					return fmt.Errorf("job %q runs an attest action; attestation belongs to the %q job", name, attestJobName)
				}
			}
		}
	}

	// The goreleaser job: no OIDC or attestation grant, no workdir, and the
	// upload of what it built as the step right after goreleaser.
	gr := doc.Jobs[carrier]
	if present(gr.Permissions) && gr.Permissions.Kind != yaml.MappingNode {
		return fmt.Errorf("job %q permissions must be absent or a mapping, not %q", carrier, gr.Permissions.Value)
	}
	if pm := permissionMap(gr.Permissions); pm != nil {
		for _, scope := range []string{"id-token", "attestations"} {
			if _, ok := pm[scope]; ok {
				return fmt.Errorf("job %q grants %s; only the %q job may", carrier, scope, attestJobName)
			}
		}
	}
	grAt := -1
	for i, step := range gr.Steps {
		if strings.HasPrefix(step.Uses, "goreleaser/goreleaser-action@") {
			grAt = i
			if _, ok := step.With["workdir"]; ok {
				return fmt.Errorf("goreleaser-action sets workdir, which moves dist away from %q", distDir)
			}
		}
	}
	if grAt+1 >= len(gr.Steps) {
		return fmt.Errorf("job %q has no step after goreleaser to upload the archives", carrier)
	}
	upload := gr.Steps[grAt+1]
	switch {
	case !strings.HasPrefix(upload.Uses, "actions/upload-artifact@"):
		return fmt.Errorf("the step right after goreleaser must upload the archives with actions/upload-artifact, got %q", upload.Uses)
	case upload.ID != "upload-dist":
		return fmt.Errorf("the upload step id is %q, want upload-dist", upload.ID)
	case upload.With["name"] != distArtifactName:
		return fmt.Errorf("the upload step artifact name is %q, want %q", upload.With["name"], distArtifactName)
	case present(upload.If) || present(upload.ContinueOnError):
		return fmt.Errorf("the upload step must not carry if: or continue-on-error")
	}
	if missing := uncoveredFiles(upload.With["path"], archives, distDir); len(missing) > 0 {
		return fmt.Errorf("the upload step path %q does not cover %v", upload.With["path"], missing)
	}
	if got, want := gr.Outputs["dist-artifact-id"], "${{ steps.upload-dist.outputs.artifact-id }}"; got != want {
		return fmt.Errorf("job %q output dist-artifact-id = %q, want %q", carrier, got, want)
	}

	// The attest job: exact permissions, gate, and three-step shape.
	at, ok := doc.Jobs[attestJobName]
	if !ok {
		return fmt.Errorf("no %q job", attestJobName)
	}
	needsCarrier := false
	for _, need := range at.Needs {
		needsCarrier = needsCarrier || need == carrier
	}
	if !needsCarrier {
		return fmt.Errorf("the %q job does not need %q", attestJobName, carrier)
	}
	wantIf := "${{ !cancelled() && needs." + carrier + ".outputs.dist-artifact-id != '' }}"
	if at.If.Kind != yaml.ScalarNode || at.If.Value != wantIf {
		return fmt.Errorf("the %q job if: is %q, want exactly %q", attestJobName, at.If.Value, wantIf)
	}
	if present(at.ContinueOnError) {
		return fmt.Errorf("the %q job must not set continue-on-error", attestJobName)
	}
	wantPerms := map[string]string{"contents": "read", "id-token": "write", "attestations": "write"}
	gotPerms := permissionMap(at.Permissions)
	if len(gotPerms) != len(wantPerms) {
		return fmt.Errorf("the %q job permissions are %v, want exactly %v", attestJobName, gotPerms, wantPerms)
	}
	for scope, want := range wantPerms {
		if gotPerms[scope] != want {
			return fmt.Errorf("the %q job permissions are %v, want exactly %v", attestJobName, gotPerms, wantPerms)
		}
	}
	if len(at.Steps) != 3 {
		return fmt.Errorf("the %q job has %d steps, want exactly 3: download, check, attest", attestJobName, len(at.Steps))
	}
	for _, step := range at.Steps {
		if present(step.If) || present(step.ContinueOnError) {
			return fmt.Errorf("the %q job step %q must not carry if: or continue-on-error", attestJobName, step.Name)
		}
	}
	download, check, attest := at.Steps[0], at.Steps[1], at.Steps[2]
	switch {
	case !strings.HasPrefix(download.Uses, "actions/download-artifact@"):
		return fmt.Errorf("the %q job's first step must be actions/download-artifact, got %q", attestJobName, download.Uses)
	case download.With["name"] != distArtifactName:
		return fmt.Errorf("the download step artifact name is %q, want %q", download.With["name"], distArtifactName)
	case path.Clean(download.With["path"]) != distDir:
		return fmt.Errorf("the download step path is %q, want %q", download.With["path"], distDir)
	case check.Uses != "" || strings.TrimSpace(check.Run) == "":
		return fmt.Errorf("the %q job's second step must be the run step that checks the release asset digests", attestJobName)
	case !strings.HasPrefix(attest.Uses, "actions/attest@"):
		return fmt.Errorf("the %q job's last step must be actions/attest, got %q", attestJobName, attest.Uses)
	}
	if missing := uncoveredFiles(attest.With["subject-path"], archives, distDir); len(missing) > 0 {
		return fmt.Errorf("attestation subject-path %q does not cover %v", attest.With["subject-path"], missing)
	}
	return nil
}

// archiveSuffixes maps each goreleaser archive id to the name suffixes its
// template can produce: the stable archive is unsuffixed on a final tag and
// `_stable` on a prerelease; the edge archive always ends `_edge`.
var archiveSuffixes = map[string][]string{
	"spacedock-stable": {"", "_stable"},
	"spacedock-edge":   {"_edge"},
}

// archiveExtensions are the goreleaser archive formats whose file names are
// `<name>.<format>`.
var archiveExtensions = map[string]bool{"tar.gz": true, "tgz": true, "tar.xz": true, "txz": true, "tar.zst": true, "tar": true, "zip": true, "gz": true}

// goreleaserArchiveNames derives every archive file name a release can upload,
// and the dist directory, from a .goreleaser.yaml. goos and goarch are the
// fixed darwin/linux × arm64/amd64 matrix the header guard ties to the builds.
// An unknown archive id, the legacy singular `format:` key, or an unknown
// format fails closed.
func goreleaserArchiveNames(cfg []byte) ([]string, string, error) {
	type override struct {
		Goos    string    `yaml:"goos"`
		Format  yaml.Node `yaml:"format"`
		Formats []string  `yaml:"formats"`
	}
	var c struct {
		Dist     string `yaml:"dist"`
		Archives []struct {
			ID              string     `yaml:"id"`
			Format          yaml.Node  `yaml:"format"`
			Formats         []string   `yaml:"formats"`
			FormatOverrides []override `yaml:"format_overrides"`
		} `yaml:"archives"`
	}
	if err := yaml.Unmarshal(cfg, &c); err != nil {
		return nil, "", fmt.Errorf("parse .goreleaser.yaml: %v", err)
	}
	dist := "dist"
	if c.Dist != "" {
		dist = path.Clean(c.Dist)
	}
	if len(c.Archives) == 0 {
		return nil, "", fmt.Errorf(".goreleaser.yaml declares no archives")
	}
	checkFormats := func(id string, formats []string) error {
		if len(formats) == 0 {
			return fmt.Errorf("archive %q declares no formats", id)
		}
		for _, f := range formats {
			if !archiveExtensions[f] {
				return fmt.Errorf("archive %q has format %q the guard cannot name", id, f)
			}
		}
		return nil
	}
	var names []string
	for _, a := range c.Archives {
		suffixes, ok := archiveSuffixes[a.ID]
		if !ok {
			return nil, "", fmt.Errorf("unknown archive id %q; add its name suffixes to archiveSuffixes", a.ID)
		}
		if present(a.Format) {
			return nil, "", fmt.Errorf("archive %q uses the legacy singular format: key", a.ID)
		}
		if err := checkFormats(a.ID, a.Formats); err != nil {
			return nil, "", err
		}
		byGoos := map[string][]string{}
		for _, o := range a.FormatOverrides {
			if present(o.Format) {
				return nil, "", fmt.Errorf("archive %q format_overrides uses the legacy singular format: key", a.ID)
			}
			if err := checkFormats(a.ID, o.Formats); err != nil {
				return nil, "", err
			}
			byGoos[o.Goos] = o.Formats
		}
		for _, goos := range []string{"darwin", "linux"} {
			formats := a.Formats
			if f, ok := byGoos[goos]; ok {
				formats = f
			}
			for _, goarch := range []string{"arm64", "amd64"} {
				for _, suffix := range suffixes {
					for _, f := range formats {
						names = append(names, "spacedock_0.0.0_"+goos+"_"+goarch+suffix+"."+f)
					}
				}
			}
		}
	}
	return names, dist, nil
}

func readGoreleaserYAML(t *testing.T) []byte {
	t.Helper()
	data, err := os.ReadFile(filepath.Join("..", "..", ".goreleaser.yaml"))
	if err != nil {
		t.Fatal(err)
	}
	return data
}

// TestReleaseAttestsBuildProvenance locks the provenance shape on the real
// release.yml, against archive names derived from the real .goreleaser.yaml.
func TestReleaseAttestsBuildProvenance(t *testing.T) {
	names, dist, err := goreleaserArchiveNames(readGoreleaserYAML(t))
	if err != nil {
		t.Fatal(err)
	}
	if err := assertReleaseAttestsProvenance(readReleaseWorkflow(t), names, dist); err != nil {
		t.Fatalf("real release.yml: %v", err)
	}
}

// provenanceFixture is a minimal release workflow the provenance guard accepts.
const provenanceFixture = `permissions:
  contents: write

jobs:
  goreleaser:
    needs: e2e-gate
    runs-on: macos-latest
    outputs:
      dist-artifact-id: ${{ steps.upload-dist.outputs.artifact-id }}
    steps:
      - name: Run goreleaser
        uses: goreleaser/goreleaser-action@a4f02ab5355a589de60d917a659ce617ed19b3de # v7.3.0
        with:
          version: "~> v2"
      - name: Upload the release archives for attestation
        id: upload-dist
        uses: actions/upload-artifact@b7c566a772e6b6bfb58ed0dc250532a479d7789f # v6.0.0
        with:
          name: release-dist
          path: |
            dist/*.tar.gz
            dist/checksums.txt
          if-no-files-found: error
      - name: Stamp plugin manifests to the release version
        run: echo stamp

  attest:
    needs: goreleaser
    if: ${{ !cancelled() && needs.goreleaser.outputs.dist-artifact-id != '' }}
    runs-on: ubuntu-latest
    permissions:
      contents: read
      id-token: write
      attestations: write
    steps:
      - name: Download the archives goreleaser built
        uses: actions/download-artifact@9000827ccba6bdab643e8b6fd33ac0654aef8333 # v8.0.2
        with:
          name: release-dist
          path: dist
      - name: Check the archives match the published release assets
        run: echo check
      - name: Attest build provenance for the release archives
        uses: actions/attest@1e69f48acb82d1966a394da916b4c1698aa569d6 # v4.2.2
        with:
          subject-path: |
            dist/*.tar.gz
            dist/checksums.txt

  edge-advance:
    needs: goreleaser
    runs-on: ubuntu-latest
    steps:
      - name: Checkout
        uses: actions/checkout@fbc6f3992d24b796d5a048ff273f7fcc4a7b6c09 # v5.1.0
`

// mutateFixture applies each (old, new) edit to base, failing the test unless
// old occurs exactly once at the time it is applied.
func mutateFixture(t *testing.T, name, base string, edits [][2]string) string {
	t.Helper()
	for _, e := range edits {
		if n := strings.Count(base, e[0]); n != 1 {
			t.Fatalf("%s: fixture has %d copies of %q, want 1", name, n, e[0])
		}
		base = strings.Replace(base, e[0], e[1], 1)
	}
	return base
}

// TestProvenanceGuardRejectsMutations proves the provenance guard is
// load-bearing: each mutation of the accepted fixture must red, and each
// legitimate variant must stay green.
func TestProvenanceGuardRejectsMutations(t *testing.T) {
	names, dist, err := goreleaserArchiveNames(readGoreleaserYAML(t))
	if err != nil {
		t.Fatal(err)
	}
	if err := assertReleaseAttestsProvenance(provenanceFixture, names, dist); err != nil {
		t.Fatalf("guard rejected the good fixture: %v", err)
	}
	const (
		attestStep = "      - name: Attest build provenance for the release archives\n        uses: actions/attest@1e69f48acb82d1966a394da916b4c1698aa569d6 # v4.2.2\n        with:\n          subject-path: |\n            dist/*.tar.gz\n            dist/checksums.txt\n"
		attestHdr  = "      - name: Attest build provenance for the release archives\n"
		subjects   = "          subject-path: |\n            dist/*.tar.gz\n            dist/checksums.txt\n"
		uploadPath = "          path: |\n            dist/*.tar.gz\n            dist/checksums.txt\n"
		grOutputs  = "    outputs:\n      dist-artifact-id"
		attestIf   = "    if: ${{ !cancelled() && needs.goreleaser.outputs.dist-artifact-id != '' }}\n"
		attestPerm = "    permissions:\n      contents: read\n      id-token: write\n      attestations: write\n"
		stampStep  = "      - name: Stamp plugin manifests to the release version\n"
		edgeNeeds  = "  edge-advance:\n    needs: goreleaser\n"
		wfPerms    = "permissions:\n  contents: write\n\njobs:"
		checkStep  = "      - name: Check the archives match the published release assets\n"
	)
	rejected := map[string][][2]string{
		"attest step back in goreleaser job":      {{attestStep, ""}, {stampStep, attestStep + stampStep}},
		"attest job missing needs":                {{"  attest:\n    needs: goreleaser\n", "  attest:\n"}},
		"goreleaser job grants id-token":          {{grOutputs, "    permissions:\n      contents: write\n      id-token: write\n" + grOutputs}},
		"goreleaser job grants attestations":      {{grOutputs, "    permissions:\n      contents: write\n      attestations: write\n" + grOutputs}},
		"write-all on goreleaser job":             {{grOutputs, "    permissions: write-all\n" + grOutputs}},
		"write-all on attest job":                 {{attestPerm, "    permissions: write-all\n"}},
		"attest job contents write":               {{"      contents: read\n", "      contents: write\n"}},
		"attest job if removed":                   {{attestIf, ""}},
		"attest job if always()":                  {{attestIf, "    if: ${{ always() }}\n"}},
		"attest job continue-on-error":            {{attestIf, attestIf + "    continue-on-error: true\n"}},
		"attest step if false":                    {{attestHdr, attestHdr + "        if: false\n"}},
		"attest step continue-on-error":           {{attestHdr, attestHdr + "        continue-on-error: true\n"}},
		"upload not immediately after goreleaser": {{"      - name: Upload the release archives for attestation\n", "      - name: Something else\n        run: echo hi\n      - name: Upload the release archives for attestation\n"}},
		"upload step continue-on-error":           {{"        id: upload-dist\n", "        id: upload-dist\n        continue-on-error: true\n"}},
		"upload path misses checksums":            {{uploadPath, "          path: |\n            dist/*.tar.gz\n"}},
		"carrier output not wired to upload":      {{"steps.upload-dist.outputs.artifact-id", "steps.upload-dist.outputs.artifact-url"}},
		"download name mismatch":                  {{"          name: release-dist\n          path: dist\n", "          name: dist\n          path: dist\n"}},
		"extra step in attest job":                {{attestHdr, "      - name: Extra\n        run: echo extra\n" + attestHdr}},
		"attest-build-provenance wrapper":         {{"actions/attest@1e69f48acb82d1966a394da916b4c1698aa569d6", "actions/attest-build-provenance@4d101475d8b20a2381f78447822ac1eab6504dd8"}},
		"job needs attest":                        {{edgeNeeds, "  edge-advance:\n    needs: [goreleaser, attest]\n"}},
		"id-token on another job":                 {{edgeNeeds, edgeNeeds + "    permissions:\n      id-token: write\n"}},
		"id-token workflow-wide":                  {{wfPerms, "permissions:\n  contents: write\n  id-token: write\n\njobs:"}},
		"write-all workflow-wide":                 {{wfPerms, "permissions: write-all\n\njobs:"}},
		"checksums not attested":                  {{subjects, "          subject-path: |\n            dist/*.tar.gz\n"}},
		"archives not attested":                   {{subjects, "          subject-path: |\n            dist/checksums.txt\n"}},
		"wrong dist dir":                          {{subjects, "          subject-path: |\n            build/*.tar.gz\n            build/checksums.txt\n"}},
		"goreleaser workdir set":                  {{"          version: \"~> v2\"\n", "          version: \"~> v2\"\n          workdir: sub\n"}},
		"check step replaced by an action":        {{checkStep + "        run: echo check\n", checkStep + "        uses: actions/checkout@fbc6f3992d24b796d5a048ff273f7fcc4a7b6c09 # v5.1.0\n"}},
		"subject-checksums instead of path":       {{subjects, "          subject-checksums: dist/checksums.txt\n"}},
	}
	for name, edits := range rejected {
		if err := assertReleaseAttestsProvenance(mutateFixture(t, name, provenanceFixture, edits), names, dist); err == nil {
			t.Errorf("%s: guard accepted the mutated fixture", name)
		}
	}
	accepted := map[string][][2]string{
		"dist dot-slash": {
			{subjects, "          subject-path: |\n            ./dist/*.tar.gz\n            ./dist/checksums.txt\n"},
			{"          name: release-dist\n          path: dist\n", "          name: release-dist\n          path: ./dist\n"},
		},
		"subject-path dist/*":          {{subjects, "          subject-path: dist/*\n"}},
		"show-summary false":           {{subjects, subjects + "          show-summary: false\n"}},
		"comma-separated subject-path": {{subjects, "          subject-path: 'dist/*.tar.gz, dist/checksums.txt'\n"}},
	}
	for name, edits := range accepted {
		if err := assertReleaseAttestsProvenance(mutateFixture(t, name, provenanceFixture, edits), names, dist); err != nil {
			t.Errorf("%s: guard rejected a legitimate variant: %v", name, err)
		}
	}
}

// TestReleaseArchiveNamesFollowGoreleaserConfig proves the archive names come
// from .goreleaser.yaml: a format change there turns the guard red until the
// workflow covers it, and shapes the parser cannot name fail closed.
func TestReleaseArchiveNamesFollowGoreleaserConfig(t *testing.T) {
	real := string(readGoreleaserYAML(t))
	names, dist, err := goreleaserArchiveNames([]byte(real))
	if err != nil {
		t.Fatalf("real .goreleaser.yaml: %v", err)
	}
	if dist != "dist" {
		t.Errorf("dist = %q, want dist", dist)
	}
	counts := map[string]int{}
	for _, n := range names {
		if !strings.HasSuffix(n, ".tar.gz") {
			t.Errorf("unexpected archive name %q", n)
		}
		switch {
		case strings.HasSuffix(n, "_stable.tar.gz"):
			counts["_stable"]++
		case strings.HasSuffix(n, "_edge.tar.gz"):
			counts["_edge"]++
		default:
			counts["plain"]++
		}
	}
	if want := map[string]int{"plain": 4, "_stable": 4, "_edge": 4}; fmt.Sprint(counts) != fmt.Sprint(want) {
		t.Errorf("archive name counts = %v, want %v", counts, want)
	}
	if err := assertReleaseAttestsProvenance(provenanceFixture, names, dist); err != nil {
		t.Errorf("fixture rejected for the real config: %v", err)
	}

	const stableFormats = "    formats:\n      - tar.gz\n    # On a"
	const edgeFormats = "    formats:\n      - tar.gz\n    name_template: \"{{ .ProjectName }}_{{ .Version }}_{{ .Os }}_{{ .Arch }}_edge\""
	redden := map[string][2]string{
		"zip added to stable": {stableFormats, "    formats:\n      - tar.gz\n      - zip\n    # On a"},
		"edge tar.xz":         {edgeFormats, strings.Replace(edgeFormats, "tar.gz", "tar.xz", 1)},
		"darwin zip override": {stableFormats, "    format_overrides:\n      - goos: darwin\n        formats:\n          - zip\n" + stableFormats},
	}
	for name, swap := range redden {
		cfg := mutateFixture(t, name, real, [][2]string{swap})
		got, gotDist, err := goreleaserArchiveNames([]byte(cfg))
		if err != nil {
			t.Errorf("%s: %v", name, err)
			continue
		}
		if name == "zip added to stable" && !containsText(got, "spacedock_0.0.0_linux_amd64.zip") {
			t.Errorf("%s: names %v lack spacedock_0.0.0_linux_amd64.zip", name, got)
		}
		if err := assertReleaseAttestsProvenance(provenanceFixture, got, gotDist); err == nil {
			t.Errorf("%s: a fixture covering only dist/*.tar.gz was accepted", name)
		}
	}

	fail := map[string][2]string{
		"unknown archive id": {"  - id: spacedock-edge\n    ids:", "  - id: spacedock-other\n    ids:"},
		"legacy format key":  {edgeFormats, strings.Replace(edgeFormats, "    formats:\n      - tar.gz\n", "    format: tar.gz\n", 1)},
	}
	for name, swap := range fail {
		if _, _, err := goreleaserArchiveNames([]byte(mutateFixture(t, name, real, [][2]string{swap}))); err == nil {
			t.Errorf("%s: parser did not fail closed", name)
		}
	}

	// Replace any top-level dist: line, so a config that already sets one
	// does not end up with a duplicate key.
	var kept []string
	for _, line := range strings.Split(real, "\n") {
		if !strings.HasPrefix(line, "dist:") {
			kept = append(kept, line)
		}
	}
	dotSlash := mutateFixture(t, "dist dot-slash", strings.Join(kept, "\n"), [][2]string{{"project_name: spacedock\n", "project_name: spacedock\ndist: ./dist\n"}})
	if _, d, err := goreleaserArchiveNames([]byte(dotSlash)); err != nil || d != "dist" {
		t.Errorf("dist: ./dist parsed as %q, %v; want dist", d, err)
	}
}
