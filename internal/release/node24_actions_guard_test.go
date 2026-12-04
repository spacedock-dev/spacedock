// ABOUTME: Guards that every GitHub Actions `uses:` pin sits at or above the
// ABOUTME: node24 major GitHub forces from 2026-06-16, so no workflow regresses.
package release

import (
	"regexp"
	"strconv"
	"strings"
	"testing"
)

// node24MinMajor is the independent oracle: the lowest major release of each
// action that runs on node24. Sourced from GitHub's runner-deprecation changelog
// (revised deadline 2026-06-16) and each action's release notes, NOT from the
// workflow files this test checks — so a pin that drops below its minimum reds.
var node24MinMajor = map[string]int{
	"actions/attest":               3,
	"actions/download-artifact":    7,
	"actions/checkout":             5,
	"actions/setup-go":             6,
	"actions/setup-node":           6,
	"actions/setup-python":         6,
	"actions/upload-artifact":      6,
	"goreleaser/goreleaser-action": 7,
}

// pinnedActionSHAs is the second oracle: every commit SHA a workflow may pin,
// with the release tag it was verified against. The node24 guard takes an
// action's major from this table (or from a `@vN` tag ref), never from the
// free-text `# vX.Y.Z` comment, so a node20 SHA labelled as a node24 release
// cannot pass. A SHA missing here fails the guard: when Dependabot or a person
// moves a pin, verify the tag and add the SHA. Verify an entry with
// `gh api repos/<slug>/git/ref/tags/<version>` (dereference an annotated tag
// with `gh api repos/<slug>/git/tags/<sha>`).
var pinnedActionSHAs = map[string]map[string]string{
	// Both lightweight tags: `gh api repos/actions/attest/git/ref/tags/v4.2.2`
	// and `gh api repos/actions/download-artifact/git/ref/tags/v8.0.2` return
	// object type commit with these SHAs.
	"actions/attest":               {"1e69f48acb82d1966a394da916b4c1698aa569d6": "v4.2.2"},
	"actions/download-artifact":    {"9000827ccba6bdab643e8b6fd33ac0654aef8333": "v8.0.2"},
	"actions/checkout":             {"fbc6f3992d24b796d5a048ff273f7fcc4a7b6c09": "v5.1.0"},
	"actions/setup-go":             {"924ae3a1cded613372ab5595356fb5720e22ba16": "v6.5.0"},
	"actions/setup-node":           {"249970729cb0ef3589644e2896645e5dc5ba9c38": "v6.5.0"},
	"actions/setup-python":         {"ece7cb06caefa5fff74198d8649806c4678c61a1": "v6.3.0"},
	"actions/upload-artifact":      {"b7c566a772e6b6bfb58ed0dc250532a479d7789f": "v6.0.0"},
	"goreleaser/goreleaser-action": {"a4f02ab5355a589de60d917a659ce617ed19b3de": "v7.3.0"},
}

// actionRef splits a `uses:` ref into the `owner/repo` slug and the part
// after `@`. A sub-path action (`owner/repo/path@ref`) keys on owner/repo.
var actionRef = regexp.MustCompile(`^([\w.-]+/[\w.-]+)(?:/[^@]*)?@(.+)$`)

var (
	tagMajor = regexp.MustCompile(`^v(\d+)(?:\.\d+){0,2}$`)
	fullSHA  = regexp.MustCompile(`^[0-9a-f]{40}$`)
)

// actionPin is one parsed `uses:` occurrence with its source location, so a
// failure names the exact workflow file and line that regressed.
type actionPin struct {
	file  string
	line  int
	slug  string
	major int
}

// parseWorkflowActionPins parses every action pin in a workflow against
// pinnedActionSHAs. See parseActionPins.
func parseWorkflowActionPins(file, content string) ([]actionPin, []string) {
	return parseActionPins(file, content, pinnedActionSHAs)
}

// parseActionPins returns every `uses: owner/action@ref` pin whose major is
// known, with its file and line, plus a problem for each SHA pin that the
// table does not list or whose comment names a different release. A `@vN`
// tag ref takes its major from the tag; a SHA ref takes it from shas. Local
// actions, branch refs and docker refs carry no major and are skipped here
// (the commit-SHA pin guard rejects the last two).
func parseActionPins(file, content string, shas map[string]map[string]string) ([]actionPin, []string) {
	refs, err := workflowUses(content)
	if err != nil {
		return nil, []string{file + ": cannot parse workflow YAML: " + err.Error()}
	}
	var pins []actionPin
	var problems []string
	for _, r := range refs {
		m := actionRef.FindStringSubmatch(r.ref)
		if m == nil {
			continue
		}
		slug, at := m[1], m[2]
		where := file + ":" + strconv.Itoa(r.line) + ": "
		version := ""
		switch {
		case tagMajor.MatchString(at):
			version = at
		case fullSHA.MatchString(at):
			known, ok := shas[slug][at]
			if !ok {
				problems = append(problems, where+slug+"@"+at+" is not a known commit for "+slug+
					"; add it to pinnedActionSHAs after verifying the tag (gh api repos/"+slug+"/git/ref/tags/<version>)")
				continue
			}
			version = known
			if comment := strings.TrimSpace(strings.TrimPrefix(r.comment, "#")); comment != "" && comment != known {
				problems = append(problems, where+slug+"@"+at+" is labelled "+comment+" but pinnedActionSHAs records it as "+known)
			}
		default:
			continue
		}
		major, _ := strconv.Atoi(tagMajor.FindStringSubmatch(version)[1])
		pins = append(pins, actionPin{file: file, line: r.line, slug: slug, major: major})
	}
	return pins, problems
}

// belowNode24Minimum returns the pins in the given set that are pinned below
// their recorded node24-minimum major. Pins for actions absent from the oracle
// map are ignored.
func belowNode24Minimum(pins []actionPin) []actionPin {
	var below []actionPin
	for _, p := range pins {
		min, tracked := node24MinMajor[p.slug]
		if tracked && p.major < min {
			below = append(below, p)
		}
	}
	return below
}

// TestNode24ActionsPinnedAtMinimum locks AC-5: every workflow's `uses:` pin for
// a node24-tracked action sits at or above the major GitHub forces to node24 on
// 2026-06-16. A re-pin below the minimum (e.g. checkout back to @v4) reds here.
func TestNode24ActionsPinnedAtMinimum(t *testing.T) {
	var all []actionPin
	for name, content := range readWorkflowFiles(t) {
		pins, problems := parseWorkflowActionPins(name, content)
		all = append(all, pins...)
		for _, p := range problems {
			t.Error(p)
		}
	}

	// Every tracked action must actually appear somewhere, so the guard fails if
	// a workflow stops using an action the oracle still expects to find pinned.
	seen := map[string]bool{}
	for _, p := range all {
		seen[p.slug] = true
	}
	for slug := range node24MinMajor {
		if !seen[slug] {
			t.Errorf("no `uses: %s@...` pin with a known major found in any workflow; the node24 guard is not covering it", slug)
		}
	}

	for _, p := range belowNode24Minimum(all) {
		t.Errorf("%s:%d pins %s@v%d, below the node24 minimum @v%d (node-20 forced off 2026-06-16)",
			p.file, p.line, p.slug, p.major, node24MinMajor[p.slug])
	}
}

// checkoutV422 is actions/checkout v4.2.2, a node20 release below the node24
// minimum. Verify with `gh api repos/actions/checkout/git/ref/tags/v4.2.2`.
const checkoutV422 = "11bd71901bbe5b1630ceea73d27597364c9af683"

// withKnownOldCheckout returns pinnedActionSHAs plus the v4.2.2 checkout SHA,
// so a test can show the minimum-major check firing on a SHA pin the table
// knows about.
func withKnownOldCheckout() map[string]map[string]string {
	shas := map[string]map[string]string{}
	for slug, bySHA := range pinnedActionSHAs {
		shas[slug] = map[string]string{}
		for sha, ver := range bySHA {
			shas[slug][sha] = ver
		}
	}
	if shas["actions/checkout"] == nil {
		shas["actions/checkout"] = map[string]string{}
	}
	shas["actions/checkout"][checkoutV422] = "v4.2.2"
	return shas
}

func stepFixture(uses string) string {
	return "on: push\njobs:\n  a:\n    runs-on: ubuntu-latest\n    steps:\n      - uses: " + uses + "\n"
}

func flagsCheckoutBelowMinimum(pins []actionPin) bool {
	for _, p := range belowNode24Minimum(pins) {
		if p.slug == "actions/checkout" && p.major == 4 {
			return true
		}
	}
	return false
}

// TestNode24GuardRejectsRevertedPin proves the guard is load-bearing on both
// pin shapes. Reverting the real release.yml checkout to `@v4` must trip the
// minimum-major check. Reverting it to the v4.2.2 commit SHA must fail as an
// unknown SHA, and, once that SHA is in the table, trip the minimum-major
// check too. The major always comes from the tag or the table, never from the
// line's comment.
func TestNode24GuardRejectsRevertedPin(t *testing.T) {
	const file = "release.yml"
	content := readWorkflowFiles(t)[file]
	checkoutPin := regexp.MustCompile(`actions/checkout@\S+(?: #[^\n]*)?`)
	if !checkoutPin.MatchString(content) {
		t.Fatalf("fixture %s has no `uses: actions/checkout@...` line to revert", file)
	}
	revert := func(to string) string {
		loc := checkoutPin.FindStringIndex(content)
		return content[:loc[0]] + to + content[loc[1]:]
	}

	pins, _ := parseWorkflowActionPins(file, revert("actions/checkout@v4"))
	if !flagsCheckoutBelowMinimum(pins) {
		t.Error("reverting checkout to @v4 did not trip belowNode24Minimum")
	}

	shaReverted := revert("actions/checkout@" + checkoutV422 + " # v4.2.2")
	if _, problems := parseWorkflowActionPins(file, shaReverted); !containsText(problems, "pinnedActionSHAs") {
		t.Errorf("v4.2.2 SHA pin was not reported as unknown; problems: %v", problems)
	}
	pins, _ = parseActionPins(file, shaReverted, withKnownOldCheckout())
	if !flagsCheckoutBelowMinimum(pins) {
		t.Error("v4.2.2 SHA pin known to the table did not trip belowNode24Minimum")
	}
}

// TestNode24GuardRejectsMislabelledSHA: a node20 SHA with a node24 version in
// its comment must not pass. The comment is not trusted for the major.
func TestNode24GuardRejectsMislabelledSHA(t *testing.T) {
	content := stepFixture("actions/checkout@" + checkoutV422 + " # v5.1.0")

	pins, problems := parseWorkflowActionPins("fixture.yml", content)
	if !containsText(problems, "add it to pinnedActionSHAs after verifying the tag") {
		t.Errorf("unknown SHA not reported with the review instruction; problems: %v", problems)
	}
	for _, p := range pins {
		if p.slug == "actions/checkout" && p.major >= 5 {
			t.Errorf("mislabelled SHA read as checkout v%d", p.major)
		}
	}

	pins, problems = parseActionPins("fixture.yml", content, withKnownOldCheckout())
	if !containsText(problems, "v4.2.2") {
		t.Errorf("comment v5.1.0 on the v4.2.2 SHA not reported; problems: %v", problems)
	}
	if !flagsCheckoutBelowMinimum(pins) {
		t.Error("mislabelled v4.2.2 SHA did not trip belowNode24Minimum")
	}
}

// TestPinCommentMatchesOracle: a known SHA whose comment names a different
// release fails, and the matching comment passes with the table's major.
func TestPinCommentMatchesOracle(t *testing.T) {
	const checkoutV510 = "fbc6f3992d24b796d5a048ff273f7fcc4a7b6c09"

	_, problems := parseWorkflowActionPins("fixture.yml", stepFixture("actions/checkout@"+checkoutV510+" # v6.0.0"))
	if !containsText(problems, "v5.1.0") {
		t.Errorf("comment v6.0.0 on the v5.1.0 SHA not reported; problems: %v", problems)
	}

	pins, problems := parseWorkflowActionPins("fixture.yml", stepFixture("actions/checkout@"+checkoutV510+" # v5.1.0"))
	if len(problems) != 0 {
		t.Errorf("matching comment reported: %v", problems)
	}
	if len(pins) != 1 || pins[0].major != 5 {
		t.Errorf("pins = %+v, want one checkout pin at major 5", pins)
	}
}

func containsText(lines []string, needle string) bool {
	for _, l := range lines {
		if strings.Contains(l, needle) {
			return true
		}
	}
	return false
}
