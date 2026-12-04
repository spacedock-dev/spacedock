package updatecheck

import (
	"bytes"
	"compress/gzip"
	"context"
	"io"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

type roundTrip func(*http.Request) (*http.Response, error)

func (f roundTrip) RoundTrip(r *http.Request) (*http.Response, error) { return f(r) }

// lookup answers the first request with a 302 to location (when set) and every
// other request with status and body (404 unless it went to location), and
// returns Latest's answer and the number of requests made.
func lookup(channel, location string, status int, body string) (string, int) {
	calls := 0
	client := &http.Client{Transport: roundTrip(func(r *http.Request) (*http.Response, error) {
		calls++
		res := &http.Response{StatusCode: status, Header: make(http.Header), Body: io.NopCloser(strings.NewReader(body))}
		if location != "" && (calls == 1 || location == loop) {
			res.StatusCode = http.StatusFound
			res.Header.Set("Location", strings.TrimPrefix(location, "loop:"))
		} else if location != "" && r.URL.String() != location {
			res.StatusCode = http.StatusNotFound
		}
		return res, nil
	})}
	return Latest(context.Background(), client, channel, "test"), calls
}

const (
	stableAPI = "https://api.github.com/repos/spacedock-dev/spacedock/releases/latest"
	edgeAPI   = "https://api.github.com/repos/spacedock-dev/spacedock/releases?per_page=1"
	loop      = "loop:" + stableAPI
)

func TestUserAgentInstallerParity(t *testing.T) {
	data, err := os.ReadFile("../../install.sh")
	if err != nil {
		t.Fatal(err)
	}
	source := string(data)
	function := func(name string) string {
		start := strings.Index(source, name+"() {")
		end := strings.Index(source[max(start, 0):], "\n}\n")
		if start < 0 || end < 0 {
			t.Fatalf("missing installer function %s", name)
		}
		return source[start : start+end+3]
	}
	for _, tc := range []struct{ os, arch, ci, internal string }{
		{"Darwin", "aarch64", " \tTrUe\n", "1"}, {"Linux", "x86_64", "yes", "true"},
		{"Linux", "x64", " ON ", "0"}, {"Linux", "amd64", "false", ""},
		{"Darwin", "arm64", "enabled; evil", "1 "}, {"Linux", "arm64", " true ", ""},
	} {
		t.Run(tc.os+tc.arch+tc.ci, func(t *testing.T) {
			bin := t.TempDir()
			tr, err := exec.LookPath("tr")
			if err != nil {
				t.Fatal(err)
			}
			if err := os.Symlink(tr, filepath.Join(bin, "tr")); err != nil {
				t.Fatal(err)
			}
			uname := "#!/bin/sh\ncase $1 in -s) printf '%s' '" + tc.os + "';; -m) printf '%s' '" + tc.arch + "';; esac\n"
			if err := os.WriteFile(filepath.Join(bin, "uname"), []byte(uname), 0o700); err != nil {
				t.Fatal(err)
			}
			// Only these three extracted functions run: no installer, curl or network.
			script := function("detect_os") + function("detect_arch") + function("lookup_user_agent") + "\nos=$(detect_os)\narch=$(detect_arch)\nlookup_user_agent\n"
			cmd := exec.Command("/bin/sh", "-c", script)
			cmd.Env = []string{"PATH=" + bin, "INSTALL_DIR=" + bin, "CI=" + tc.ci, "SPACEDOCK_INTERNAL=" + tc.internal, "LC_ALL=C"}
			out, err := cmd.CombinedOutput()
			if err != nil {
				t.Fatalf("installer functions: %v %s", err, out)
			}
			goos, goarch := strings.ToLower(tc.os), "amd64"
			if tc.arch == "aarch64" || tc.arch == "arm64" {
				goarch = "arm64"
			}
			env := map[string]string{"CI": tc.ci, "SPACEDOCK_INTERNAL": tc.internal}
			want := strings.Replace(strings.TrimSpace(string(out)), "spacedock-install/", "spacedock/", 1)
			if got := UserAgent("dev", goos, goarch, func(k string) string { return env[k] }); got != want {
				t.Fatalf("Go UA=%q shell UA=%q", got, want)
			}
		})
	}
	for version, want := range map[string]string{
		"v1.2.3": "1.2.3", "1.2.3-pre10+build": "1.2.3-pre10+build", "1.2.3\nInjected: value": "unknown",
		"1.2.3-" + strings.Repeat("a", 26): "1.2.3-" + strings.Repeat("a", 26), "1.2.3-" + strings.Repeat("a", 27): "unknown",
	} {
		if got := UserAgent(version, "linux", "arm64", func(string) string { return "" }); got != "spacedock/"+want+" (linux; arm64)" {
			t.Errorf("version=%q UA=%q", version, got)
		}
	}
}

func TestLatestAnswers(t *testing.T) {
	for _, tc := range []struct {
		name, channel string
		status        int
		body, want    string
	}{
		{"stable object", "stable", 200, `{"tag_name":"v1.5.0","prerelease":false}`, "1.5.0"},
		{"edge array", "edge", 200, `[{"tag_name":"v2.0.0-pre10","prerelease":true}]`, "2.0.0-pre10"},
		{"503 with a valid body", "stable", 503, `{"tag_name":"v9.0.0"}`, ""},
		{"junk", "stable", 200, `<html>v99.0.0</html>`, ""},
		{"junk tag", "edge", 200, `{"tag_name":"v2.0.0\nrun evil"}`, ""},
		{"valid JSON over the size cap", "stable", 200, `{"tag_name":"v9.0.0"}` + strings.Repeat(" ", maxAnswer), ""},
		{"draft", "edge", 200, `{"tag_name":"v2.0.0","draft":true}`, ""},
		{"prerelease flag on stable", "stable", 200, `{"tag_name":"v9.0.0","prerelease":true}`, ""},
		{"prerelease tag on stable", "stable", 200, `{"tag_name":"v9.0.0-pre1"}`, ""},
		{"build tag", "stable", 200, `{"tag_name":"v9.0.0+build"}`, ""},
	} {
		t.Run(tc.name, func(t *testing.T) {
			if got, calls := lookup(tc.channel, "", tc.status, tc.body); got != tc.want || calls != 1 {
				t.Fatalf("version=%q calls=%d, want %q", got, calls, tc.want)
			}
		})
	}
}

func TestLatestEdgeSelectsHighestPublishedVersion(t *testing.T) {
	const firstPage = "https://api.github.com/repos/spacedock-dev/spacedock/releases?per_page=100&page=1"
	const secondPage = "https://api.github.com/repos/spacedock-dev/spacedock/releases?per_page=100&page=2"
	dateOrdered := `[{"tag_name":"v0.28.1","body":"` + strings.Repeat("x", maxAnswer) + `"},{"tag_name":"v0.29.0-pre0","prerelease":true}]`
	fullPage := `[{"tag_name":"v0.29.0-pre0","prerelease":true}` + strings.Repeat(`,{"tag_name":"v0.28.1"}`, 99) + `]`
	for _, tc := range []struct {
		name, first, second, want string
	}{
		{"higher version published earlier", dateOrdered, "", "0.29.0-pre0"},
		{"numeric prerelease and draft filtering", `[{"tag_name":"v0.29.0-pre2"},{"tag_name":"v1.0.0","draft":true},{"tag_name":"v0.29.0-pre10"},{"tag_name":"nightly"}]`, "", "0.29.0-pre10"},
		{"stable wins on a later page", fullPage, `[{"tag_name":"v0.29.0"}]`, "0.29.0"},
		{"empty last page", fullPage, `[]`, "0.29.0-pre0"},
		{"failed later page suppresses the hint", fullPage, `unavailable`, ""},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var secondPageRequested bool
			client := &http.Client{Transport: roundTrip(func(r *http.Request) (*http.Response, error) {
				res := &http.Response{StatusCode: http.StatusOK, Header: make(http.Header), Body: http.NoBody}
				var body string
				switch r.URL.String() {
				case "https://spacedock.md/latest-release/spacedock?prerelease=1":
					if len(r.Header) != 1 || r.Header.Get("User-Agent") != "test" {
						t.Fatalf("route request headers=%v, want only the User-Agent", r.Header)
					}
					res.StatusCode = http.StatusFound
					res.Header.Set("Location", edgeAPI)
				case firstPage:
					requirePageHeaders(t, r)
					body = tc.first
				case secondPage:
					requirePageHeaders(t, r)
					secondPageRequested = true
					body = tc.second
					if body == "unavailable" {
						res.StatusCode = http.StatusServiceUnavailable
					}
				default:
					t.Fatalf("unexpected request to %s", r.URL)
				}
				res.Body = io.NopCloser(strings.NewReader(body))
				return res, nil
			})}
			if got := Latest(context.Background(), client, "edge", "test"); got != tc.want {
				t.Fatalf("version=%q, want %q", got, tc.want)
			}
			if secondPageRequested != (tc.second != "") {
				t.Fatalf("second page requested=%t, want %t", secondPageRequested, tc.second != "")
			}
		})
	}
}

// The page requests ask for gzip; the route request keeps sending only the User-Agent.
func requirePageHeaders(t *testing.T, r *http.Request) {
	t.Helper()
	if len(r.Header) != 2 || r.Header.Get("User-Agent") != "test" || r.Header.Get("Accept-Encoding") != "gzip" {
		t.Fatalf("page request headers=%v, want the User-Agent and Accept-Encoding: gzip", r.Header)
	}
}

func gzipped(t *testing.T, body string) string {
	t.Helper()
	var buf bytes.Buffer
	zw := gzip.NewWriter(&buf)
	if _, err := zw.Write([]byte(body)); err != nil {
		t.Fatal(err)
	}
	if err := zw.Close(); err != nil {
		t.Fatal(err)
	}
	return buf.String()
}

// Setting Accept-Encoding by hand turns off the transport's decompression, so
// the edge lookup decodes gzip pages itself and caps the decoded size.
func TestLatestEdgeDecodesGzipPages(t *testing.T) {
	const firstPage = "https://api.github.com/repos/spacedock-dev/spacedock/releases?per_page=100&page=1"
	const secondPage = "https://api.github.com/repos/spacedock-dev/spacedock/releases?per_page=100&page=2"
	fullPage := `[{"tag_name":"v0.29.0-pre0","prerelease":true}` + strings.Repeat(`,{"tag_name":"v0.28.1"}`, 99) + `]`
	valid := gzipped(t, `[{"tag_name":"v0.28.1"},{"tag_name":"v0.29.0-pre1","prerelease":true}]`)
	type page struct{ encoding, body string }
	for _, tc := range []struct {
		name          string
		first, second page
		want          string
	}{
		{"gzip page", page{"gzip", valid}, page{}, "0.29.0-pre1"},
		{"gzip encoding names are case-insensitive", page{" GZIP ", valid}, page{}, "0.29.0-pre1"},
		{"gzip and identity pages mix", page{"gzip", gzipped(t, fullPage)}, page{"", `[{"tag_name":"v0.29.0"}]`}, "0.29.0"},
		{"identity encoding", page{"identity", fullPage}, page{"gzip", gzipped(t, `[]`)}, "0.29.0-pre0"},
		{"corrupt gzip", page{"gzip", "not gzip data"}, page{}, ""},
		{"truncated gzip", page{"gzip", valid[:len(valid)-6]}, page{}, ""},
		{"corrupt gzip on a later page", page{"gzip", gzipped(t, fullPage)}, page{"gzip", valid[:10]}, ""},
		{"decoded page over the cap", page{"gzip", gzipped(t, `[{"tag_name":"v0.29.0","body":"`+strings.Repeat("x", maxReleasePage)+`"}]`)}, page{}, ""},
		{"unrequested encoding", page{"br", valid}, page{}, ""},
	} {
		t.Run(tc.name, func(t *testing.T) {
			client := &http.Client{Transport: roundTrip(func(r *http.Request) (*http.Response, error) {
				res := &http.Response{StatusCode: http.StatusOK, Header: make(http.Header)}
				var p page
				switch r.URL.String() {
				case "https://spacedock.md/latest-release/spacedock?prerelease=1":
					res.StatusCode = http.StatusFound
					res.Header.Set("Location", edgeAPI)
				case firstPage:
					requirePageHeaders(t, r)
					p = tc.first
				case secondPage:
					requirePageHeaders(t, r)
					if tc.second == (page{}) {
						t.Fatalf("unexpected request to %s", r.URL)
					}
					p = tc.second
				default:
					t.Fatalf("unexpected request to %s", r.URL)
				}
				if p.encoding != "" {
					res.Header.Set("Content-Encoding", p.encoding)
				}
				res.Body = io.NopCloser(strings.NewReader(p.body))
				return res, nil
			})}
			if got := Latest(context.Background(), client, "edge", "test"); got != tc.want {
				t.Fatalf("version=%q, want %q", got, tc.want)
			}
		})
	}
}

func TestLatestRedirects(t *testing.T) {
	for _, tc := range []struct {
		channel, location, want string
		calls                   int
	}{
		{"stable", stableAPI, "9.0.0", 2},
		{"stable", edgeAPI, "", 1},
		{"edge", stableAPI, "", 1},
		{"stable", loop, "", 5},
		{"stable", "https://github.com/spacedock-dev/spacedock/releases/tag/v9.0.0", "", 1},
		{"stable", "https://evil.example/repos/spacedock-dev/spacedock/releases/latest", "", 1},
		{"stable", "https://api.github.com.evil.example/repos/spacedock-dev/spacedock/releases/latest", "", 1},
		{"stable", "https://api.github.com:443/repos/spacedock-dev/spacedock/releases/latest", "", 1},
		{"stable", "http://api.github.com/repos/spacedock-dev/spacedock/releases/latest", "", 1},
		{"stable", "https://user@api.github.com/repos/spacedock-dev/spacedock/releases/latest", "", 1},
		{"stable", stableAPI + "#fragment", "", 1},
		{"stable", stableAPI + "?count=1", "", 1},
		{"stable", stableAPI + "?", "", 1},
		{"stable", "https://api.github.com/repos/spacedock-dev/compass/releases/latest", "", 1},
		{"edge", edgeAPI + "&count=1", "", 1},
		{"edge", "https://api.github.com/repos/spacedock-dev/spacedock/releases?per_page=2", "", 1},
		{"edge", "https://api.github.com/repos/spacedock-dev/spacedock/releases?per_page=%31", "", 1},
		{"stable", "https://api.github.com/repos/spacedock-dev/compass/../spacedock/releases/latest", "", 1},
		{"stable", "https://api.github.com/repos/spacedock-dev/%73pacedock/releases/latest", "", 1},
		{"stable", "https://api.github.com/repos/spacedock-dev/spacedock/releases%2flatest", "", 1},
	} {
		t.Run(tc.channel+" "+tc.location, func(t *testing.T) {
			if got, calls := lookup(tc.channel, tc.location, 200, `{"tag_name":"v9.0.0"}`); got != tc.want || calls != tc.calls {
				t.Fatalf("version=%q calls=%d, want %q after %d", got, calls, tc.want, tc.calls)
			}
		})
	}
}
