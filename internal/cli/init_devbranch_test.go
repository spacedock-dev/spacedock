// ABOUTME: AC-3a — `spacedock install --host claude` drives the install seam with the
// ABOUTME: binary's devBranch, which selects the marketplace channel entry to install.
package cli

import (
	"bytes"
	"context"
	"testing"
)

// TestInitTargetsNextWhenDevBranchPinned locks AC-3a: with devBranch pinned to
// `next` (the released edge binary's default, until `next` is the default
// branch), `spacedock install --host claude` drives the install seam with
// devBranch=next, so the issued sequence installs the `spacedock-edge` channel
// entry. The package var is saved/restored so the assertion does not leak into
// sibling tests.
func TestInitTargetsNextWhenDevBranchPinned(t *testing.T) {
	saved := devBranch
	devBranch = "next"
	defer func() { devBranch = saved }()

	fake := &fakeHost{manifest: compatibleManifest(t)}
	var stdout, stderr bytes.Buffer

	code := runInit(context.Background(), []string{"--host", "claude"}, fake, &stdout, &stderr)
	if code != 0 {
		t.Fatalf("exit = %d, want 0 (stderr=%q)", code, stderr.String())
	}
	// Install records {host, source, devBranch}; devBranch selects the channel entry.
	if len(fake.installCmds) < 3 {
		t.Fatalf("install seam recorded %v, want {host, source, devBranch}", fake.installCmds)
	}
	if got := fake.installCmds[2]; got != "next" {
		t.Fatalf("install devBranch = %q, want next (edge binary installs the edge channel)", got)
	}
}
