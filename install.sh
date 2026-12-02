#!/bin/sh
# ABOUTME: Universal curl|sh installer — fetch the checksum-verified spacedock
# ABOUTME: release tarball for this host's OS/arch and install the bare binary.
#
# Usage (Linux or macOS):
#   curl -fsSL https://raw.githubusercontent.com/spacedock-dev/spacedock/main/install.sh | sh
#
# SPACEDOCK_CHANNEL selects the release channel: `stable` (default) resolves the
#   latest stable release and the unsuffixed asset; `edge` resolves the highest-version
#   release INCLUDING prereleases and the `_edge` asset. Any other value aborts —
#   a typo must not silently install the other channel. The resolved tag is
#   printed to stderr before any download.
#
# Behavior:
#   * Detects OS (darwin|linux) and arch (amd64|arm64) from uname.
#   * Resolves the asset to fetch from one of two sources, same extract/verify/
#     install path for both:
#       - SPACEDOCK_INSTALL_FROM unset (production): the newest GitHub Release on
#         the selected channel.
#       - SPACEDOCK_INSTALL_FROM=<dir|url-base> (tests / pinned mirror): a local
#         goreleaser `dist/` directory or a URL prefix holding the same
#         `spacedock_<ver>_<os>_<arch>[_edge].tar.gz` + `checksums.txt` layout.
#   * Verifies the tarball sha256 against the matching `checksums.txt` line and
#     ABORTS (installs nothing) on any mismatch — the gate is fail-closed.
#   * Extracts the bare `spacedock` binary and installs it to SPACEDOCK_INSTALL_DIR
#     (default ~/.local/bin).
#
# SPACEDOCK_PLUGINS=none skips the plugin step; `spacedock update` sets it and
# refreshes the plugins itself, only on the hosts that already have Spacedock's.
#
# SPACEDOCK_PRINT_TARGET=1 runs the detection + URL-construction path and prints
# the resolved os/arch/asset/tarball/checksums, then exits before any download —
# the inspection seam the AC-3 live-URL test asserts against.
#
# The macOS Homebrew cask remains the preferred mac path; this script is the
# universal fallback and the only Linux install path.
set -eu

REPO="spacedock-dev/spacedock"
INSTALL_DIR="${SPACEDOCK_INSTALL_DIR:-$HOME/.local/bin}"
CHANNEL="${SPACEDOCK_CHANNEL:-stable}"
LISTING_REPO="https://github.com/spacedock-dev/marketplace.git"
LISTING_URL="https://raw.githubusercontent.com/spacedock-dev/marketplace/main/.claude-plugin/marketplace.json"
LOOKUP_FAILED=""

err() { printf 'install.sh: %s\n' "$*" >&2; }
die() { err "$*"; exit 1; }

need() { command -v "$1" >/dev/null 2>&1 || die "required command not found: $1"; }

# validate_channel rejects any channel value other than the two accepted ones.
# Falling through to stable would silently install the OTHER channel on a typo
# (`SPACEDOCK_CHANNEL=egde`) — the silent skew this script exists to close.
validate_channel() {
	case "$CHANNEL" in
		stable | edge) ;;
		*) die "unknown SPACEDOCK_CHANNEL '$CHANNEL'; accepted values: stable, edge" ;;
	esac
}

# detect_os maps `uname -s` to the goreleaser goos token. Only darwin and linux
# ship release tarballs; anything else is unsupported here (use Homebrew on mac,
# or build from source).
detect_os() {
	case "$(uname -s | tr '[:upper:]' '[:lower:]')" in
		darwin) echo darwin ;;
		linux) echo linux ;;
		*) die "unsupported OS $(uname -s); see docs/site/get-started/install.md for source build" ;;
	esac
}

# detect_arch maps `uname -m` to the goreleaser goarch token. The release builds
# amd64 + arm64; uname reports several spellings for each.
detect_arch() {
	case "$(uname -m | tr '[:upper:]' '[:lower:]')" in
		x86_64 | x64 | amd64) echo amd64 ;;
		arm64 | aarch64) echo arm64 ;;
		*) die "unsupported arch $(uname -m); release ships amd64 + arm64 only" ;;
	esac
}

# sha256_of prints the lowercase hex sha256 of a file, using whichever tool the
# host carries: sha256sum (Linux), or `shasum -a 256` (macOS).
sha256_of() {
	if command -v sha256sum >/dev/null 2>&1; then
		sha256sum "$1" | awk '{print $1}'
	elif command -v shasum >/dev/null 2>&1; then
		shasum -a 256 "$1" | awk '{print $1}'
	else
		die "no sha256 tool found (need sha256sum or shasum)"
	fi
}

# fetch copies a source ref (local file path or http(s) URL) to a destination
# file. A missing local file or a non-2xx HTTP status is a hard failure so the
# caller never proceeds on a partial download.
fetch() {
	src="$1"
	dst="$2"
	case "$src" in
		http://* | https://*)
			curl -fsSL -o "$dst" "$src" || die "download failed: $src"
			;;
		*)
			[ -f "$src" ] || die "file not found: $src"
			cp "$src" "$dst"
			;;
	esac
}

# lookup_user_agent describes the installed client before any binary replacement.
lookup_user_agent() {
	ua_version=""
	ua_binary="$INSTALL_DIR/spacedock"
	if [ ! -x "$ua_binary" ]; then
		ua_binary="$(command -v spacedock 2>/dev/null)" || ua_binary=""
	fi
	if [ -n "$ua_binary" ] && [ -f "$ua_binary" ] && [ -x "$ua_binary" ]; then
		ua_file="$(mktemp)" || ua_file=""
		if [ -n "$ua_file" ]; then
			# Limit probe output and time without a platform-specific timeout tool.
			(ulimit -f 64; exec "$ua_binary" --version) </dev/null >"$ua_file" 2>/dev/null &
			ua_pid=$!
			(sleep 2; kill -s KILL "$ua_pid" 2>/dev/null) </dev/null >/dev/null 2>&1 &
			ua_timer=$!
			if wait "$ua_pid" 2>/dev/null; then
				ua_version="$(sed -nE '1s/^spacedock v?([0-9]+\.[0-9]+\.[0-9]+(-[0-9A-Za-z.-]+)?(\+[0-9A-Za-z.-]+)?)$/\1/p' "$ua_file")"
			fi
			kill "$ua_timer" 2>/dev/null || :
			wait "$ua_timer" 2>/dev/null || :
			rm -f "$ua_file"
		fi
	fi
	[ "${#ua_version}" -le 32 ] || ua_version=""
	ua="spacedock-install/${ua_version:-unknown} (${os:-unknown}; ${arch:-unknown}"
	ua_ci="${CI:-}"
	ua_ci="${ua_ci#"${ua_ci%%[![:space:]]*}"}"
	ua_ci="${ua_ci%"${ua_ci##*[![:space:]]}"}"
	case "$(printf '%s' "$ua_ci" | tr '[:upper:]' '[:lower:]')" in
		1 | true | yes | on) ua="$ua; ci" ;;
	esac
	[ "${SPACEDOCK_INTERNAL:-}" != 1 ] || ua="$ua; internal"
	printf '%s)\n' "$ua"
}

# is_release_tag accepts the same release-tag format as highest_release_tag.
is_release_tag() {
	printf '%s\n' "$1" | awk 'END { exit !(NR == 1 && $0 ~ /^v[0-9]+\.[0-9]+\.[0-9]+(-[0-9A-Za-z.-]+)?$/) }' || return 1
	[ "$CHANNEL" != stable ] || case "$1" in *-*) return 1 ;; esac
}

json_release_tags() {
	awk '
		/^[[:space:]]*$/ { next }
		!started {
			if (!sub(/^[[:space:]]*\[/, "")) exit 1
			started = 1
			empty = 1
		}
		{
			if ($0 !~ /^[[:space:]]*\]?[[:space:]]*$/) empty = 0
			closed = ($0 ~ /\][[:space:]]*$/)
			line = $0
			while (match(line, /(^|[,{])[[:space:]]*"tag_name"[[:space:]]*:[[:space:]]*"[^"]*"/)) {
				tag = substr(line, RSTART, RLENGTH)
				line = substr(line, RSTART + RLENGTH)
				sub(/^[^"]*"tag_name"[[:space:]]*:[[:space:]]*"/, "", tag)
				sub(/"$/, "", tag)
				print tag
				found = 1
			}
		}
		END { if (!closed || (!empty && !found)) exit 1 }
	'
}

edge_release_tags() {
	ert_page=1
	while :; do
		ert_json="$(curl -fs --compressed --connect-timeout 2 --max-time 5 \
			"https://api.github.com/repos/$1/releases?per_page=100&page=$ert_page" 2>/dev/null)" || return 1
		ert_tags="$(printf '%s\n' "$ert_json" | json_release_tags)" || return 1
		printf '%s\n' "$ert_tags"
		[ "$(printf '%s\n' "$ert_tags" | wc -l)" -ge 100 ] || return 0
		ert_page=$((ert_page + 1))
	done
}

# Stable follows web redirects to avoid GitHub's API limit.
# The edge route counts the lookup, but redirects to a date-ordered list of one release.
release_tag() {
	rt_repo="$1"
	rt_url="https://spacedock.md/latest-release/${rt_repo##*/}"
	rt_tag=""
	if [ "$CHANNEL" = edge ]; then
		curl -fs --connect-timeout 2 --max-time 5 -A "$LOOKUP_USER_AGENT" \
			"$rt_url?prerelease=1" >/dev/null 2>&1 || :
		if rt_tags="$(edge_release_tags "$rt_repo")"; then
			rt_tag="$(printf '%s\n' "$rt_tags" | highest_release_tag)"
		fi
	else
		# Keep GET for route counting. Read headers without the release page body.
		rt_to="$(curl -fsSL -I -X GET --connect-timeout 2 --max-time 5 --max-redirs 5 \
			-A "$LOOKUP_USER_AGENT" -o /dev/null -w '%{url_effective}' "$rt_url" 2>/dev/null)" || rt_to=""
		case "$rt_to" in
			"https://github.com/$rt_repo/releases/tag/"*) rt_tag="${rt_to#"https://github.com/$rt_repo/releases/tag/"}" ;;
		esac
		is_release_tag "$rt_tag" || rt_tag=""
		if [ -z "$rt_tag" ]; then
			rt_to="$(curl -fs --connect-timeout 2 --max-time 5 -o /dev/null -w '%{redirect_url}' "https://github.com/$rt_repo/releases/latest" 2>/dev/null)" || rt_to=""
			case "$rt_to" in
				"https://github.com/$rt_repo/releases/tag/"*) rt_tag="${rt_to#"https://github.com/$rt_repo/releases/tag/"}" ;;
			esac
		fi
	fi
	is_release_tag "$rt_tag" || rt_tag=""
	if [ -z "$rt_tag" ]; then
		err "GitHub did not answer the latest-release lookup for $rt_repo; reading the tags with git ls-remote"
		rt_tag="$(newest_tag "$rt_repo")"
	fi
	[ -n "$rt_tag" ] || {
		err "could not resolve the latest release tag for $rt_repo ($CHANNEL channel): GitHub's rate limit (60 API requests an hour per address) may have been reached and git ls-remote found no release tag; wait up to an hour and run again, or use another network"
		return 1
	}
	printf '%s\n' "$rt_tag"
}

listing_version() {
	printf '%s\n' "$2" | tr '\n' ' ' | awk -v plugin="$1" '
		function field(s, key,   v) {
			if (!match(s, "\"" key "\"[ \t]*:[ \t]*\"[^\"]*\"")) return ""
			v = substr(s, RSTART, RLENGTH); sub("^\"" key "\"[ \t]*:[ \t]*\"", "", v); sub("\"$", "", v)
			return v
		}
		{
			s = $0
			while (match(s, /"name"[ \t]*:/)) {
				s = substr(s, RSTART)
				rest = substr(s, 2)
				end = match(rest, /"name"[ \t]*:/) ? RSTART : length(rest) + 1
				entry = substr(s, 1, end)
				s = substr(rest, end)
				version = field(entry, "version")
				if (field(entry, "name") == plugin && version != "") { print version; exit }
			}
		}'
}

# Read over git, as Claude Code and Codex do: raw.githubusercontent.com serves a
# listing up to five minutes after a release stamps it, which would pair the program
# with the previous release.
listing_body() {
	lb_cache="$tmp/extension-listing"
	if [ ! -f "$lb_cache" ]; then
		lb_body=""
		if command -v git >/dev/null 2>&1 && lb_dir="$(mktemp -d)"; then
			GIT_TERMINAL_PROMPT=0 git -c http.lowSpeedLimit=1 -c http.lowSpeedTime=5 clone -q --depth 1 --branch main "$LISTING_REPO" "$lb_dir" >/dev/null 2>&1 \
				&& lb_body="$(cat "$lb_dir/.claude-plugin/marketplace.json" 2>/dev/null)" || lb_body=""
			rm -rf "$lb_dir"
		fi
		[ -n "$lb_body" ] || lb_body="$(curl -fsSL --connect-timeout 2 --max-time 5 "$LISTING_URL" 2>/dev/null)" || lb_body=""
		printf '%s' "$lb_body" > "$lb_cache" || return 1
	fi
	[ -s "$lb_cache" ] || return 1
	cat "$lb_cache"
}

# listed_tag: an extension's plugins and Pi package install from the listing, so its
# program does too, whatever GitHub lists as the newest release.
listed_tag() {
	lt_body="$(listing_body)" || { err "could not read the spacedock marketplace listing for $1; check access to $LISTING_REPO and $LISTING_URL"; return 1; }
	lt_version="$(listing_version "$1" "$lt_body")"
	is_release_tag "v$lt_version" && { printf 'v%s\n' "$lt_version"; return 0; }
	case "$CHANNEL:$lt_version" in
		stable:*-*) err "refused $1 $lt_version: the spacedock marketplace listing names a prerelease, and the stable channel never installs one (read $LISTING_REPO)" ;;
		*) err "the spacedock marketplace listing names no release of $1 (read $LISTING_REPO)" ;;
	esac
	return 1
}

# highest_release_tag prints the highest vMAJOR.MINOR.PATCH[-PRERELEASE] tag,
# skipping prereleases on stable. It ranks with a zero-padded key and a C-locale
# sort because `sort -V` on macOS puts a release before its own prereleases.
highest_release_tag() {
	awk -v stable="$([ "$CHANNEL" = stable ] && echo 1 || echo 0)" '
		function pad(s) { while (length(s) < 9) s = "0" s; return s }
		function padruns(s,   out) {
			out = ""
			while (match(s, /[0-9]+/)) {
				out = out substr(s, 1, RSTART - 1) pad(substr(s, RSTART, RLENGTH))
				s = substr(s, RSTART + RLENGTH)
			}
			return out s
		}
		{
			name = $0
			if (name !~ /^v[0-9]+\.[0-9]+\.[0-9]+(-[0-9A-Za-z.-]+)?$/) next
			v = substr(name, 2)
			pre = ""
			d = index(v, "-")
			if (d) { pre = substr(v, d + 1); v = substr(v, 1, d - 1) }
			if (pre != "" && stable == 1) next
			split(v, n, ".")
			print pad(n[1]) pad(n[2]) pad(n[3]) (pre == "" ? "1" : "0" padruns(pre)) " " name
		}' \
		| LC_ALL=C sort | tail -n 1 | cut -d' ' -f2
}

newest_tag() {
	GIT_TERMINAL_PROMPT=0 git ls-remote --tags --refs "https://github.com/$1.git" 2>/dev/null \
		| awk '{ sub(/^refs\/tags\//, "", $2); print $2 }' \
		| highest_release_tag
}

# asset_name builds the goreleaser archive name for a version/os/arch on the
# selected channel. The version carries no leading `v` (goreleaser stamps the
# bare semver into the `{{ .Version }}` template); the tag does, so callers strip
# it. Every release publishes a PAIR of per-arch archives: the edge-stamped one
# always carries `_edge`, and on a prerelease the stable one carries `_stable`
# (.goreleaser.yaml), so the unsuffixed name exists only on stable tags — the
# only tags the stable channel ever resolves.
asset_name() {
	if [ "$CHANNEL" = edge ]; then
		printf 'spacedock_%s_%s_%s_edge.tar.gz' "$1" "$2" "$3"
	else
		printf 'spacedock_%s_%s_%s.tar.gz' "$1" "$2" "$3"
	fi
}

EXTRAS='subspace|spacedock-dev/subspace|subspace|subspace-tui subspace-relay-client|subspace-tui:spacedock-review|bin
compass|spacedock-dev/compass|compass|compass/compass|compass:spacedock-compass|tree'

tree_version() {
	tlink="$INSTALL_DIR/$(basename "$1")"
	[ -e "$tlink" ] || return 0
	ttarget="$(readlink "$tlink" 2>/dev/null)" || return 0
	troot="${XDG_DATA_HOME:-$HOME/.local/share}/$2/"
	case "$ttarget" in
		"$troot"*) trest="${ttarget#"$troot"}"; printf '%s\n' "${trest%%/*}" ;;
	esac
}

installed_version() {
	iver=""
	for iprog in $2; do
		if [ "$3" = tree ]; then
			v="$(tree_version "$iprog" "$1")"
		else
			[ -x "$INSTALL_DIR/$iprog" ] || return 0
			v="$("$INSTALL_DIR/$iprog" --version 2>/dev/null | head -n 1)"
		fi
		[ -n "$v" ] && { [ -z "$iver" ] || [ "$iver" = "$v" ]; } || return 0
		iver="$v"
	done
	for l in $4; do
		[ -e "$INSTALL_DIR/${l#*:}" ] || return 0
	done
	printf '%s\n' "$iver"
}

install_extra() {
	name="$1" repo="$2" prefix="$3" programs="$4" links="$5" kind="$6" os="$7" arch="$8"
	dir="$(mktemp -d)"
	local_from="${SPACEDOCK_EXTRAS_FROM:-}"
	asset=""
	if [ -n "$local_from" ]; then
		asset="$(cd "$local_from" 2>/dev/null && ls ${prefix}_*_${os}_${arch}.tar.gz 2>/dev/null | head -n 1)" || asset=""
	fi
	if [ -n "$asset" ]; then
		ver="${asset#${prefix}_}"; ver="${ver%_${os}_${arch}.tar.gz}"; tag="v$ver (from $local_from)"
		[ "$(installed_version "$name" "$programs" "$kind" "$links")" = "$ver" ] && { err "$name $ver unchanged"; rm -rf "$dir"; return 0; }
		cp "$local_from/$asset" "$dir/$asset" && cp "$local_from/checksums.txt" "$dir/checksums.txt" || return 1
	else
		# This request counts the install; its answer does not select the release.
		count_url="https://spacedock.md/latest-release/${repo##*/}"
		[ "$CHANNEL" != edge ] || count_url="$count_url?prerelease=1"
		curl -fsSL --connect-timeout 2 --max-time 5 --max-redirs 5 -A "$LOOKUP_USER_AGENT" \
			-o /dev/null "$count_url" >/dev/null 2>&1 || :
		tag="$(listed_tag "$name")" || { LOOKUP_FAILED=1; return 1; }
		ver="${tag#v}"
		[ "$(installed_version "$name" "$programs" "$kind" "$links")" = "$ver" ] && { err "$name $ver unchanged"; rm -rf "$dir"; return 0; }
		asset="${prefix}_${ver}_${os}_${arch}.tar.gz"
		base="https://github.com/$repo/releases/download/$tag"
		curl -fsSL -o "$dir/$asset" "$base/$asset" && curl -fsSL -o "$dir/checksums.txt" "$base/checksums.txt" \
			|| { err "$name: download failed — skipped"; return 1; }
	fi
	want_sum="$(awk -v f="$asset" '$2 == f {print $1}' "$dir/checksums.txt" | head -n 1)"
	[ -n "$want_sum" ] && [ "$want_sum" = "$(sha256_of "$dir/$asset")" ] \
		|| { err "$name: checksum mismatch for $asset — skipped"; return 1; }
	if [ "$kind" = tree ]; then
		prev="$(tree_version "${programs%% *}" "$name")"
		root="${XDG_DATA_HOME:-$HOME/.local/share}/$name"
		dest="$root/$ver"
		rm -rf "$dest" && mkdir -p "$dest" && tar -xzf "$dir/$asset" -C "$dest" || return 1
		for p in $programs; do
			[ -f "$dest/$p" ] && ln -sf "$dest/$p" "$INSTALL_DIR/$(basename "$p")"
		done
		for old in "$root"/*; do
			[ -n "$prev" ] && [ -d "$old" ] && [ "$(basename "$old")" != "$ver" ] && [ "$(basename "$old")" != "$prev" ] && rm -rf "$old"
		done
	else
		tar -xzf "$dir/$asset" -C "$dir" || return 1
		for p in $programs; do
			[ -f "$dir/$p" ] || continue
			install -m 0755 "$dir/$p" "$INSTALL_DIR/$p" 2>/dev/null \
				|| { cp "$dir/$p" "$INSTALL_DIR/$p" && chmod 0755 "$INSTALL_DIR/$p"; } || return 1
		done
	fi
	for l in $links; do
		[ -f "$INSTALL_DIR/${l%%:*}" ] && ln -sf "${l%%:*}" "$INSTALL_DIR/${l#*:}"
	done
	rm -rf "$dir"
	err "installed $name $tag"
}

# install_plugins uses the spacedock this script just installed, not an older copy
# that comes first on PATH. Its closing doctor looks up the extension programs on
# PATH, so the install directory goes first there.
install_plugins() {
	[ "${SPACEDOCK_PLUGINS:-}" = none ] && return 0
	if command -v claude >/dev/null 2>&1; then
		err "adding the Claude Code plugins (spacedock install --host claude)"
		PATH="$INSTALL_DIR:$PATH" "$INSTALL_DIR/spacedock" install --host claude \
			|| err "the plugin install failed; run: spacedock install --host claude"
	else
		err "claude is not on PATH; run \`spacedock install --host claude\` after you install Claude Code"
	fi
}

# SPACEDOCK_INSTALL_FROM runs skip the extensions unless SPACEDOCK_EXTRAS asks, so
# tests and CI stay offline.
install_extras() {
	want="${SPACEDOCK_EXTRAS:-}"
	[ "$want" = none ] && return 0
	[ -n "${SPACEDOCK_INSTALL_FROM:-}" ] && [ -z "$want" ] && return 0
	while IFS='|' read -r name repo prefix programs links kind; do
		[ -n "$name" ] || continue
		install_extra "$name" "$repo" "$prefix" "$programs" "$links" "${kind:-bin}" "$1" "$2" \
			|| err "$name failed to install; spacedock works without it"
	done <<TABLE
$EXTRAS
TABLE
	install_plugins
	[ -z "$LOOKUP_FAILED" ]
}

main() {
	validate_channel
	need uname
	need curl
	need tar
	need mktemp

	os="$(detect_os)"
	arch="$(detect_arch)"
	if [ -z "${SPACEDOCK_INSTALL_FROM:-}" ] || {
		[ -z "${SPACEDOCK_PRINT_TARGET:-}" ] && [ -n "${SPACEDOCK_EXTRAS:-}" ] && [ "$SPACEDOCK_EXTRAS" != none ]
	}; then
		LOOKUP_USER_AGENT="$(lookup_user_agent)"
	fi

	# Resolve the asset name + the source refs (tarball + checksums) for either
	# source. The SAME verify/extract/install path runs below for both.
	if [ -n "${SPACEDOCK_INSTALL_FROM:-}" ]; then
		from="${SPACEDOCK_INSTALL_FROM%/}"
		# A local dist directory embeds the snapshot version in the filename, not
		# known a priori, so glob for the os/arch tarball. A URL base must carry a
		# resolvable version, so SPACEDOCK_INSTALL_VERSION pins it.
		case "$from" in
			http://* | https://*)
				ver="${SPACEDOCK_INSTALL_VERSION:?SPACEDOCK_INSTALL_VERSION required when SPACEDOCK_INSTALL_FROM is a URL}"
				asset="$(asset_name "$ver" "$os" "$arch")"
				tarball_src="$from/$asset"
				checksums_src="$from/checksums.txt"
				;;
			*)
				[ -d "$from" ] || die "SPACEDOCK_INSTALL_FROM is not a directory or URL: $from"
				# A goreleaser dist holds BOTH channels' archives, so the glob
				# carries the channel too. The two are disjoint: the unsuffixed
				# pattern cannot match a name ending `_edge.tar.gz`.
				if [ "$CHANNEL" = edge ]; then
					glob="spacedock_*_${os}_${arch}_edge.tar.gz"
				else
					glob="spacedock_*_${os}_${arch}.tar.gz"
				fi
				asset="$(cd "$from" && ls $glob 2>/dev/null | head -n 1)"
				[ -n "$asset" ] || die "no $glob in $from"
				tarball_src="$from/$asset"
				checksums_src="$from/checksums.txt"
				;;
		esac
	else
		tag="$(release_tag "$REPO")" || exit 1
		# Say which version this run resolved, before anything is downloaded, so a
		# channel skew is visible at install time instead of surfacing later as a
		# first-officer boot abort. stderr and `=`-free, so the print-target
		# stdout below stays machine-parseable.
		err "resolved $CHANNEL channel to $tag"
		ver="${tag#v}"
		asset="$(asset_name "$ver" "$os" "$arch")"
		base="https://github.com/$REPO/releases/download/$tag"
		tarball_src="$base/$asset"
		checksums_src="$base/checksums.txt"
	fi

	# Inspection mode: print the resolved target and stop before any download or
	# install. This runs the EXACT production detection + URL-construction path
	# above (no divergent branch) so a test can assert the asset name + URL the
	# real installer would fetch against the live release.
	if [ -n "${SPACEDOCK_PRINT_TARGET:-}" ]; then
		printf 'os=%s\narch=%s\nasset=%s\ntarball=%s\nchecksums=%s\n' \
			"$os" "$arch" "$asset" "$tarball_src" "$checksums_src"
		return 0
	fi

	tmp="$(mktemp -d)"
	trap 'rm -rf "$tmp"' EXIT

	fetch "$tarball_src" "$tmp/$asset"
	fetch "$checksums_src" "$tmp/checksums.txt"

	# Checksum gate (fail-closed). Pull THIS asset's expected hash from
	# checksums.txt by exact filename, compute the downloaded tarball's hash, and
	# abort installing anything on any mismatch or a missing checksum line.
	expected="$(awk -v f="$asset" '$2 == f {print $1}' "$tmp/checksums.txt" | head -n 1)"
	[ -n "$expected" ] || die "no checksum line for $asset in checksums.txt — refusing to install"
	actual="$(sha256_of "$tmp/$asset")"
	if [ "$expected" != "$actual" ]; then
		die "checksum mismatch for $asset (expected $expected, got $actual) — refusing to install"
	fi

	# Extract the bare `spacedock` binary (archive root, no wrapping dir) and
	# install it. Only after the checksum passes do we touch the install dir.
	tar -xzf "$tmp/$asset" -C "$tmp" spacedock || die "tarball did not contain a spacedock binary"
	mkdir -p "$INSTALL_DIR"
	install -m 0755 "$tmp/spacedock" "$INSTALL_DIR/spacedock" 2>/dev/null \
		|| { cp "$tmp/spacedock" "$INSTALL_DIR/spacedock" && chmod 0755 "$INSTALL_DIR/spacedock"; }

	printf 'install.sh: installed spacedock %s to %s/spacedock\n' "$asset" "$INSTALL_DIR" >&2
	case ":$PATH:" in
		*":$INSTALL_DIR:"*) ;;
		*) err "note: $INSTALL_DIR is not on PATH; add it to run 'spacedock' directly" ;;
	esac

	first="$(command -v spacedock 2>/dev/null)" || first=""
	if [ -n "$first" ] && ! [ "$first" -ef "$INSTALL_DIR/spacedock" ]; then
		err "warning: $first ($("$first" --version 2>/dev/null | head -n 1)) comes first on PATH and will run instead"
	fi

	# The script on main can precede a stable release of the combined installer.
	# Preserve the binary-only install for stable launchers before 0.28.0.
	# Read the resolved asset so local dist directories obey the same boundary.
	if [ "$CHANNEL" = stable ]; then
		launcher_version="${asset#spacedock_}"
		launcher_version="${launcher_version%_${os}_${arch}.tar.gz}"
		launcher_major="${launcher_version%%.*}"
		launcher_minor="${launcher_version#*.}"
		launcher_minor="${launcher_minor%%.*}"
		if [ "$launcher_major" -eq 0 ] && [ "$launcher_minor" -lt 28 ]; then
			err "stable $launcher_version installs only the spacedock binary; extensions and plugins require stable 0.28.0 or later"
			return 0
		fi
	fi

	install_extras "$os" "$arch"
}

main "$@"
