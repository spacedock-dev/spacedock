// ABOUTME: The Spacedock release lookup behind the front door's daily update hint:
// ABOUTME: the installer-matched User-Agent, allowed redirects and answer parsing.
package updatecheck

import (
	"compress/gzip"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"regexp"
	"strings"

	"github.com/spacedock-dev/spacedock/internal/release"
)

const (
	maxAnswer      = 64 * 1024
	maxReleasePage = 8 * 1024 * 1024 // GitHub lists include release notes and assets for every entry.
	releaseAPIPath = "/repos/spacedock-dev/spacedock/releases"
	edgePageSize   = 100
)

// Match install.sh lookup_user_agent's accepted version and marker vocabulary.
var versionPattern = regexp.MustCompile(`^[0-9]+\.[0-9]+\.[0-9]+(-[0-9A-Za-z.-]+)?(\+[0-9A-Za-z.-]+)?$`)

// UserAgent builds `spacedock/<version> (<os>; <arch>[; ci][; internal])` with
// install.sh's version check, CI truthiness and internal marker.
func UserAgent(version, goos, goarch string, getenv func(string) string) string {
	version = strings.TrimPrefix(version, "v")
	if len(version) > 32 || !versionPattern.MatchString(version) {
		version = "unknown"
	}
	ua := fmt.Sprintf("spacedock/%s (%s; %s", version, goos, goarch)
	switch strings.ToLower(strings.Trim(getenv("CI"), " \t\n\r\v\f")) {
	case "1", "true", "yes", "on":
		ua += "; ci"
	}
	if getenv("SPACEDOCK_INTERNAL") == "1" {
		ua += "; internal"
	}
	return ua + ")"
}

// Latest returns the latest stable or highest published edge version, or "" on
// failure. It accepts only the route's Spacedock GitHub API redirect.
func Latest(ctx context.Context, client *http.Client, channel, ua string) string {
	c := *client
	c.CheckRedirect = func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }
	target := "https://spacedock.md/latest-release/spacedock"
	if channel == "edge" {
		target += "?prerelease=1"
	}
	for redirects := 0; redirects < 5; redirects++ {
		req, err := http.NewRequestWithContext(ctx, http.MethodGet, target, nil)
		if err != nil {
			return ""
		}
		req.Header.Set("User-Agent", ua)
		res, err := c.Do(req)
		if err != nil {
			return ""
		}
		if res.StatusCode >= 300 && res.StatusCode < 400 {
			location, err := url.Parse(res.Header.Get("Location"))
			res.Body.Close()
			if err != nil || !allowedRedirect(location, channel) {
				return ""
			}
			if channel == "edge" {
				return latestEdge(ctx, &c, ua)
			}
			target = location.String()
			continue
		}
		return newestRelease(readAnswer(res, maxAnswer), channel)
	}
	return ""
}

func latestEdge(ctx context.Context, client *http.Client, ua string) string {
	latest := ""
	for page := 1; ; page++ {
		target := fmt.Sprintf("https://api.github.com%s?per_page=%d&page=%d", releaseAPIPath, edgePageSize, page)
		req, err := http.NewRequestWithContext(ctx, http.MethodGet, target, nil)
		if err != nil {
			return ""
		}
		req.Header.Set("User-Agent", ua)
		// A page lists notes and assets for every release: about 1 MB plain
		// against about 90 KB gzipped, inside the hint's 2 s deadline.
		req.Header.Set("Accept-Encoding", "gzip")
		res, err := client.Do(req)
		if err != nil {
			return ""
		}
		var answers []releaseAnswer
		if err := json.Unmarshal(readReleasePage(res), &answers); err != nil || answers == nil {
			return ""
		}
		latest = bestRelease(answers, "edge", latest)
		if len(answers) < edgePageSize {
			return latest
		}
	}
}

func readAnswer(res *http.Response, limit int64) []byte {
	defer res.Body.Close()
	if res.StatusCode != http.StatusOK {
		return nil
	}
	return readLimited(res.Body, limit)
}

// readReleasePage reads a page requested with Accept-Encoding: gzip. Setting
// that header by hand turns off the transport's own decompression, so a gzip
// body is decoded here, and the size cap applies to the decoded JSON.
func readReleasePage(res *http.Response) []byte {
	defer res.Body.Close()
	if res.StatusCode != http.StatusOK {
		return nil
	}
	switch strings.ToLower(strings.TrimSpace(res.Header.Get("Content-Encoding"))) {
	case "", "identity":
		return readLimited(res.Body, maxReleasePage)
	case "gzip":
		zr, err := gzip.NewReader(res.Body)
		if err != nil {
			return nil
		}
		defer zr.Close()
		return readLimited(zr, maxReleasePage)
	default:
		return nil
	}
}

func readLimited(r io.Reader, limit int64) []byte {
	data, err := io.ReadAll(io.LimitReader(r, limit+1))
	if err != nil || int64(len(data)) > limit {
		return nil
	}
	return data
}

type releaseAnswer struct {
	Tag        string `json:"tag_name"`
	Draft      bool   `json:"draft"`
	Prerelease bool   `json:"prerelease"`
}

func newestRelease(data []byte, channel string) string {
	var answers []releaseAnswer
	if json.Unmarshal(data, &answers) != nil {
		var answer releaseAnswer
		if json.Unmarshal(data, &answer) != nil {
			return ""
		}
		answers = []releaseAnswer{answer}
	}
	return bestRelease(answers, channel, "")
}

func bestRelease(answers []releaseAnswer, channel, latest string) string {
	for _, answer := range answers {
		if answer.Draft || (channel == "stable" && answer.Prerelease) {
			continue
		}
		version := releaseVersion(answer.Tag, channel)
		if version == "" {
			continue
		}
		if channel != "edge" {
			return version
		}
		cmp, err := release.ComparePreVersion(version, latest)
		if latest == "" || (err == nil && cmp > 0) {
			latest = version
		}
	}
	return latest
}

// The route sends `spacedock/` clients only to Spacedock's GitHub API releases.
// The path is compared as sent: RawPath is set for non-canonical escaping.
func allowedRedirect(u *url.URL, channel string) bool {
	if u.Scheme != "https" || u.User != nil || u.Fragment != "" || u.RawPath != "" || u.ForceQuery {
		return false
	}
	if u.Host != "api.github.com" {
		return false
	}
	if channel == "edge" {
		return u.Path == releaseAPIPath && u.RawQuery == "per_page=1"
	}
	return u.Path == releaseAPIPath+"/latest" && u.RawQuery == ""
}

func releaseVersion(tag, channel string) string {
	if !strings.HasPrefix(tag, "v") {
		return ""
	}
	v := strings.TrimPrefix(tag, "v")
	if !versionPattern.MatchString(v) || strings.Contains(v, "+") || (channel == "stable" && strings.Contains(v, "-")) {
		return ""
	}
	return v
}
