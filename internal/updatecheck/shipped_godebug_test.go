package updatecheck

import (
	"os/exec"
	"strings"
	"testing"
)

// TestShippedBinaryKeepsPostQuantumKeyExchange guards the GODEBUG defaults baked
// into the spacedock binary itself. TestDefaultTransportOffersPostQuantumKeyExchange
// runs inside this package's test binary, whose defaults come from go.mod alone;
// a "//go:debug tlsmlkem=0" line in cmd/spacedock would switch the hybrid key
// exchange off in the shipped binary without failing that test. `go list`
// reports the defaults the main package actually gets.
func TestShippedBinaryKeepsPostQuantumKeyExchange(t *testing.T) {
	// `go test` puts GOROOT/bin on PATH; only a precompiled test binary run by
	// hand can lack the go tool.
	goBin, err := exec.LookPath("go")
	if err != nil {
		t.Skipf("go tool not on PATH: %v", err)
	}
	out, err := exec.Command(goBin, "list", "-f", "{{.DefaultGODEBUG}}", "github.com/spacedock-dev/spacedock/cmd/spacedock").CombinedOutput()
	if err != nil {
		t.Fatalf("go list DefaultGODEBUG: %v\n%s", err, out)
	}
	for _, setting := range strings.Split(strings.TrimSpace(string(out)), ",") {
		switch setting {
		case "tlsmlkem=0", "tlssecpmlkem=0":
			t.Errorf("cmd/spacedock default GODEBUG contains %q, which disables the post-quantum key exchange (full defaults: %s)", setting, strings.TrimSpace(string(out)))
		}
	}
}
