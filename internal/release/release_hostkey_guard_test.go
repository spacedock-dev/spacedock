// ABOUTME: Guards the edge tag push's SSH trust: no workflow runs ssh-keyscan,
// ABOUTME: and the push trusts only GitHub's pinned ed25519 host key.
package release

import (
	"crypto/sha256"
	"encoding/base64"
	"fmt"
	"regexp"
	"strconv"
	"strings"
	"testing"

	"gopkg.in/yaml.v3"
)

// githubSSHHostKeyFingerprints is the independent oracle for the pinned host
// key: the SHA256 fingerprint GitHub publishes in its meta API
// (`gh api meta --jq .ssh_key_fingerprints.SHA256_ED25519`) and on the docs page
// "GitHub's SSH key fingerprints". Only ed25519 is pinned: the push sets
// HostKeyAlgorithms=ssh-ed25519, so it can use no other key. Refresh this, the
// blob below and the workflow line in the same commit if GitHub rotates it.
var githubSSHHostKeyFingerprints = map[string]string{
	"ssh-ed25519": "SHA256:+DiY3wvvV6TuJJhbpZisF/zLDA0zPMSvHdkr4UvCOqU",
}

// pinnedEd25519Blob is GitHub's ed25519 host key, from
// `gh api meta --jq '.ssh_keys[]'`.
const pinnedEd25519Blob = "AAAAC3NzaC1lZDI1NTE5AAAAIOMqqnkVzrm0SdG6UOoqKLsabgH5C9okWi0dh2l9GKJl"

// pinnedKnownHostsWrite is the one command that may write known_hosts: it
// overwrites the file with the single pinned line.
const pinnedKnownHostsWrite = `printf '%s\n' 'github.com ssh-ed25519 ` + pinnedEd25519Blob + `' > ~/.ssh/known_hosts`

// pinnedPushCommand is the one ssh-using command the edge job may run. -F
// /dev/null ignores every ssh_config; GlobalKnownHostsFile=/dev/null ignores
// the runner image's keyscanned /etc/ssh/ssh_known_hosts; HostKeyAlgorithms
// limits the handshake to the pinned key. ssh takes the first value it sees for
// an option, so the whole command is compared, never single options.
const pinnedPushCommand = `GIT_SSH_COMMAND="ssh -F /dev/null -i ~/.ssh/id_ed25519 -o IdentitiesOnly=yes -o StrictHostKeyChecking=yes -o HostKeyAlgorithms=ssh-ed25519 -o UserKnownHostsFile=~/.ssh/known_hosts -o GlobalKnownHostsFile=/dev/null" git push "git@github.com:${GITHUB_REPOSITORY}.git" "$PRE0_TAG"`

// edgeSSHAllowed is every ssh-related command the edge-advance job may run, as
// executableShellCommands normalizes it. All of them belong to the pre0 step.
var edgeSSHAllowed = []string{
	"mkdir -p ~/.ssh",
	`printf '%s\n' "$EDGE_RELEASE_DEPLOY_KEY" > ~/.ssh/id_ed25519`,
	"chmod 600 ~/.ssh/id_ed25519",
	pinnedKnownHostsWrite,
	pinnedPushCommand,
}

// sshRelated marks a command that touches ssh, known_hosts, an ssh remote, or
// git's ssh command setting, so it must be on edgeSSHAllowed.
var sshRelated = regexp.MustCompile(`(?i)ssh|known_hosts|git@|core\.sshcommand`)

// sshKeyFingerprint returns the OpenSSH-style SHA256 fingerprint of a base64
// public-key blob, the same value `ssh-keygen -lf` prints.
func sshKeyFingerprint(blob string) (string, error) {
	raw, err := base64.StdEncoding.DecodeString(blob)
	if err != nil {
		return "", err
	}
	sum := sha256.Sum256(raw)
	return "SHA256:" + base64.RawStdEncoding.EncodeToString(sum[:]), nil
}

// sshKeyscanCalls returns every shell command in a workflow `run:` script that
// runs `ssh-keyscan`, which trusts whichever host answers first. It walks the
// parsed YAML (the same walker as workflowUses), so YAML comments, step names
// and shell comment lines never count, and a workflow that does not parse fails.
func sshKeyscanCalls(file, content string) []string {
	doc, err := parseWorkflowYAML(content)
	if err != nil {
		return []string{file + ": cannot parse workflow YAML: " + err.Error()}
	}
	var bad []string
	walkMappingPairs(doc, func(key, value *yaml.Node) {
		if key.Kind != yaml.ScalarNode || key.Value != "run" || value.Kind != yaml.ScalarNode {
			return
		}
		for _, command := range executableShellCommands(value.Value) {
			if strings.Contains(command, "ssh-keyscan") {
				bad = append(bad, file+":"+strconv.Itoa(value.Line)+": runs ssh-keyscan (trust on first use); pin the host keys instead: "+command)
			}
		}
	})
	return bad
}

// assertEdgePushPinsGitHubHostKeys checks the edge-advance job structurally:
// every ssh-related command in any of its steps is on edgeSSHAllowed and sits
// in the pre0 step; the known_hosts write and the push each appear exactly once,
// the push immediately after the write; and the pinned key hashes to GitHub's
// published fingerprint.
func assertEdgePushPinsGitHubHostKeys(workflow string) error {
	got, err := sshKeyFingerprint(pinnedEd25519Blob)
	if err != nil {
		return fmt.Errorf("pinned ed25519 host key is not valid base64: %v", err)
	}
	if want := githubSSHHostKeyFingerprints["ssh-ed25519"]; got != want {
		return fmt.Errorf("pinned ed25519 host key fingerprint %s does not match GitHub's published %s", got, want)
	}
	job := edgeAdvanceJob(workflow)
	if job == nil {
		return fmt.Errorf("release.yml has no edge-advance job")
	}
	pre0 := edgeAdvanceAutoPre0Step(*job)
	if pre0 == nil {
		return fmt.Errorf("edge-advance has no auto-cut pre0 step")
	}
	allowed := map[string]bool{}
	for _, c := range edgeSSHAllowed {
		allowed[c] = true
	}
	for i := range job.steps {
		step := &job.steps[i]
		for _, command := range executableShellCommands(step.run) {
			if !sshRelated.MatchString(command) {
				continue
			}
			if !allowed[command] {
				return fmt.Errorf("edge-advance step %q runs an ssh-related command that is not on the allow-list: %q", step.name, command)
			}
			if step != pre0 {
				return fmt.Errorf("edge-advance step %q runs %q outside the pre0 step", step.name, command)
			}
		}
	}
	commands := executableShellCommands(pre0.run)
	writeAt, pushAt, writes, pushes := -1, -1, 0, 0
	for i, command := range commands {
		switch command {
		case pinnedKnownHostsWrite:
			writeAt, writes = i, writes+1
		case pinnedPushCommand:
			pushAt, pushes = i, pushes+1
		}
	}
	if writes != 1 {
		return fmt.Errorf("pre0 step writes the pinned known_hosts %d times, want exactly once: %q", writes, pinnedKnownHostsWrite)
	}
	if pushes != 1 {
		return fmt.Errorf("pre0 step runs the pinned push %d times, want exactly once: %q", pushes, pinnedPushCommand)
	}
	if pushAt != writeAt+1 {
		return fmt.Errorf("pre0 step runs %d command(s) between the known_hosts write and the push; the push must follow the write directly", pushAt-writeAt-1)
	}
	return nil
}

// TestWorkflowsDoNotRunSSHKeyscan fails if any workflow fetches SSH host keys at
// run time instead of pinning them.
func TestWorkflowsDoNotRunSSHKeyscan(t *testing.T) {
	files := readWorkflowFiles(t)
	for _, name := range sortedWorkflowNames(files) {
		for _, msg := range sshKeyscanCalls(name, files[name]) {
			t.Error(msg)
		}
	}
	wrap := func(step string) string {
		return "on: push\njobs:\n  a:\n    steps:\n" + step
	}
	flagged := map[string]string{
		"block run":       "      - run: |\n          mkdir -p ~/.ssh\n          ssh-keyscan github.com >> ~/.ssh/known_hosts\n",
		"one-line run":    "      - run: ssh-keyscan -t ed25519 github.com >> ~/.ssh/known_hosts\n",
		"continued line":  "      - run: |\n          true && \\\n            ssh-keyscan github.com > ~/.ssh/known_hosts\n",
		"flow-style step": "      - {run: ssh-keyscan github.com}\n",
		"unparseable":     "      - run: [unclosed\n",
	}
	for name, step := range flagged {
		if got := sshKeyscanCalls("fixture.yml", wrap(step)); len(got) == 0 {
			t.Errorf("%s: guard did not flag the ssh-keyscan call", name)
		}
	}
	allowed := map[string]string{
		"shell comment": "      - run: |\n          # pinned instead of ssh-keyscan\n          true\n",
		"yaml comment":  "      # pinned instead of ssh-keyscan\n      - run: true\n",
		"step name":     "      - name: No ssh-keyscan here\n        run: true\n",
	}
	for name, step := range allowed {
		if got := sshKeyscanCalls("fixture.yml", wrap(step)); len(got) != 0 {
			t.Errorf("%s: guard flagged a non-call: %v", name, got)
		}
	}
}

// TestEdgePushPinsGitHubHostKeys locks the pinned known_hosts and the exact
// push command on the real release.yml.
func TestEdgePushPinsGitHubHostKeys(t *testing.T) {
	if err := assertEdgePushPinsGitHubHostKeys(readReleaseWorkflow(t)); err != nil {
		t.Fatalf("real release.yml: %v", err)
	}
}

// edgePushFixture is a minimal edge-advance job built from the same constants
// the guard checks, so it cannot drift from what the guard accepts.
var edgePushFixture = `jobs:
  edge-advance:
    runs-on: ubuntu-latest
    steps:
      - name: Decide
        id: decision
        run: |
          echo "advance=true" >> "$GITHUB_OUTPUT"
      - name: Auto-cut
        run: |
          PRE0_VERSION="$(go run ./cmd/spacedock-release edge-pre0-version "$RELEASE_VERSION")"
          ` + strings.Join(edgeSSHAllowed, "\n          ") + `
          echo "pushed $PRE0_TAG"
`

// attackerEd25519Blob is a well-formed ed25519 key blob no one holds.
const attackerEd25519Blob = "AAAAC3NzaC1lZDI1NTE5AAAAIAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAA"

// TestEdgePushHostKeyGuardRejectsWeakenedPin proves the host-key guard is
// load-bearing: each mutation of the accepted fixture must red.
func TestEdgePushHostKeyGuardRejectsWeakenedPin(t *testing.T) {
	if err := assertEdgePushPinsGitHubHostKeys(edgePushFixture); err != nil {
		t.Fatalf("guard rejected the good fixture: %v", err)
	}
	const writeEnd = "' > ~/.ssh/known_hosts"
	const strict = "-o IdentitiesOnly=yes -o StrictHostKeyChecking=yes"
	const pre0Line = "          " + pinnedKnownHostsWrite + "\n"
	const mkdirLine = "          mkdir -p ~/.ssh\n"
	cases := map[string][2]string{
		"substituted ed25519 key":                      {"OoqKLsabgH5C9okWi0dh2l9GKJl'", "OoqKLsabgH5C9okWi0dh2l9GKJm'"},
		"wildcard host line":                           {writeEnd, "' '* ssh-ed25519 " + attackerEd25519Blob + writeEnd},
		"unlisted key type":                            {writeEnd, "' 'github.com ecdsa-sha2-nistp384 AAAAE2VjZHNhLXNoYTItbmlzdHAzODQAAAAIbmlzdHAzODQ=" + writeEnd},
		"cert-authority line":                          {writeEnd, "' '@cert-authority * ssh-ed25519 " + attackerEd25519Blob + writeEnd},
		"hashed host line":                             {writeEnd, "' '|1|abc=|def= ssh-ed25519 " + attackerEd25519Blob + writeEnd},
		"rsa line re-added":                            {writeEnd, "' 'github.com ssh-rsa AAAAB3NzaC1yc2EAAAADAQABAAABgQCj7ndNxQowgcQnjshcLrqP" + writeEnd},
		"append not overwrite":                         {writeEnd, "' >> ~/.ssh/known_hosts"},
		"keys written elsewhere":                       {writeEnd, "' > /tmp/hosts"},
		"pins only in comments":                        {pre0Line, "          # " + pinnedKnownHostsWrite + "\n          curl -fsSL https://api.github.com/meta | jq -r '.ssh_keys[] | \"github.com \" + .' > ~/.ssh/known_hosts\n"},
		"second known_hosts write":                     {pre0Line, pre0Line + pre0Line},
		"command between write and push":               {pre0Line, pre0Line + "          bash .github/scripts/prepare.sh\n"},
		"global known_hosts kept":                      {" -o GlobalKnownHostsFile=/dev/null", ""},
		"user known_hosts dropped":                     {" -o UserKnownHostsFile=~/.ssh/known_hosts", ""},
		"HostKeyAlgorithms dropped":                    {" -o HostKeyAlgorithms=ssh-ed25519", ""},
		"ssh config not ignored":                       {" -F /dev/null", ""},
		"first-wins space-form no":                     {strict, "-o IdentitiesOnly=yes -o 'StrictHostKeyChecking no' -o StrictHostKeyChecking=yes"},
		"lowercase stricthostkeychecking=no":           {strict, "-o IdentitiesOnly=yes -o stricthostkeychecking=no -o StrictHostKeyChecking=yes"},
		"earlier accept-new ls-remote":                 {pre0Line, "          GIT_SSH_COMMAND=\"ssh -o StrictHostKeyChecking=accept-new\" git ls-remote \"git@github.com:${GITHUB_REPOSITORY}.git\"\n" + pre0Line},
		"weak GIT_SSH_COMMAND exported":                {mkdirLine, mkdirLine + "          export GIT_SSH_COMMAND=\"ssh -o StrictHostKeyChecking=no\"\n"},
		"core.sshCommand set":                          {mkdirLine, mkdirLine + "          git config core.sshCommand \"ssh -o StrictHostKeyChecking=no\"\n"},
		"ssh client config written":                    {mkdirLine, mkdirLine + "          printf 'Host github.com\\n  StrictHostKeyChecking no\\n' > ~/.ssh/config\n"},
		"ssh client config written in an earlier step": {"          echo \"advance=true\" >> \"$GITHUB_OUTPUT\"\n", "          echo \"advance=true\" >> \"$GITHUB_OUTPUT\"\n          mkdir -p ~/.ssh && printf 'Host *\\n  StrictHostKeyChecking no\\n' > ~/.ssh/config\n"},
		"no pre0 step to guard":                        {"edge-pre0-version", "edge-version"},
		"no push in the pre0 step":                     {"git push", "git fetch"},
	}
	for name, swap := range cases {
		if n := strings.Count(edgePushFixture, swap[0]); n != 1 {
			t.Fatalf("%s: fixture has %d copies of %q, want 1", name, n, swap[0])
		}
		mutated := strings.Replace(edgePushFixture, swap[0], swap[1], 1)
		if err := assertEdgePushPinsGitHubHostKeys(mutated); err == nil {
			t.Errorf("%s: guard accepted the mutated fixture", name)
		}
	}
}
