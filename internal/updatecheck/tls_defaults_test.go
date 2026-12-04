//go:build go1.26

// The constraint above keeps `go vet` clean if go.mod's go directive is reverted
// below 1.26 (stdversion flags the ML-KEM APIs otherwise). It also drops this
// file on a pre-1.26 toolchain, where TestShippedBinaryKeepsPostQuantumKeyExchange
// is the guard that still fails.

package updatecheck

import (
	"crypto/tls"
	"net/http"
	"net/http/httptest"
	"testing"
)

// TestDefaultTransportOffersPostQuantumKeyExchange guards the go directive in
// go.mod: Go derives GODEBUG defaults from it, and an old directive turns off
// the hybrid X25519MLKEM768 key exchange for every outbound TLS client. See
// TestShippedBinaryKeepsPostQuantumKeyExchange for the main package's GODEBUG
// defaults, which this test binary does not see.
func TestDefaultTransportOffersPostQuantumKeyExchange(t *testing.T) {
	srv := httptest.NewUnstartedServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusNoContent)
	}))
	srv.TLS = &tls.Config{
		MinVersion:       tls.VersionTLS13,
		CurvePreferences: []tls.CurveID{tls.X25519MLKEM768},
	}
	srv.StartTLS()
	defer srv.Close()

	// Mirror production clients: a clone of the default transport, with no
	// CurvePreferences of its own, trusting only the test server certificate.
	tr := http.DefaultTransport.(*http.Transport).Clone()
	tr.TLSClientConfig = &tls.Config{RootCAs: srv.Client().Transport.(*http.Transport).TLSClientConfig.RootCAs}
	client := &http.Client{Transport: tr}
	defer tr.CloseIdleConnections()

	res, err := client.Get(srv.URL)
	if err != nil {
		t.Fatalf("handshake with an ML-KEM-only server failed: %v", err)
	}
	defer res.Body.Close()
	if res.TLS == nil || res.TLS.CurveID != tls.X25519MLKEM768 {
		t.Fatalf("negotiated curve = %v, want X25519MLKEM768", res.TLS)
	}
}
