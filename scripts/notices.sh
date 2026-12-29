#!/bin/sh
# Write THIRD_PARTY_NOTICES.md from the modules the release binaries link and
# the npm packages the embedded frontend bundle pulls in, as listed by its Vite
# build in frontend/bundled-packages.txt: each one's licence text and any
# NOTICE file beside it. With --check, compare instead and fail if the
# committed file is stale. Both fail first on a module or package whose licence
# is not in the allowed list below, or that has none. Each section file is
# added after them as it is. Run after make frontend.
#
# -C lists another module of this repository, such as a desktop app's, and
# writes the file in its directory. --pkgs names the packages built into the
# binaries (./cmd/... by default). --cgo lists them with CGO on, for this
# machine's OS only, as a cgo build doesn't cross-compile. --allow adds
# licences to the allowed list for this run only.
#
# Usage: scripts/notices.sh [--check] [-C dir] [--pkgs pattern] [--cgo]
#        [--allow licence,...] [section.md ...]
set -eu

go_licenses=github.com/google/go-licenses/v2@v2.0.1
allowed=MIT,MIT-0,BSD-2-Clause,BSD-3-Clause,Apache-2.0,ISC,Unlicense
# Modules with no licence file that may be linked anyway, as module=licence,
# comma-separated; a comment above says why each one is fine.
unlicensed=
# Modules whose licence go-licenses misreads, as module=licence=file, the file
# relative to the module; a comment above says why each one is right. Where
# go-licenses reports no path at all, the file is taken from the module root.
# github.com/ncruces/go-sqlite3-wasm/v6 and its fts5 package carry an MIT-0
# LICENSE at the module root, which go-licenses does not recognise.
overrides=github.com/ncruces/go-sqlite3-wasm/v6=MIT-0=LICENSE,github.com/ncruces/go-sqlite3-wasm/v6/fts5=MIT-0=LICENSE
# npm packages with no licence file, as package=licence, comma-separated.
# @wailsio/runtime ships none; it comes from the same repository as
# github.com/wailsapp/wails/v3, whose MIT licence is in the notices.
npm_unlicensed=@wailsio/runtime=MIT

usage() {
	echo "usage: $0 [--check] [-C dir] [--pkgs pattern] [--cgo] [--allow licence,...] [section.md ...]" >&2
	exit 2
}
check=0 dir=. pkgs=./cmd/... cgo=0
while [ $# -gt 0 ]; do
	case $1 in
	--check) check=1 ;;
	-C | --pkgs | --allow)
		[ $# -gt 1 ] || usage
		case $1 in
		-C) dir=${2%/} ;;
		--pkgs) pkgs=$2 ;;
		--allow) allowed=$allowed,$2 ;;
		esac
		shift
		;;
	--cgo) cgo=1 ;;
	-*) usage ;;
	*) break ;;
	esac
	shift
done
[ -d "$dir" ] || usage
for section; do
	[ -f "$section" ] || usage
done
# The file sits in the module's directory and links LICENSE at the root.
out=THIRD_PARTY_NOTICES.md license=LICENSE
[ "$dir" = . ] || {
	out=$dir/$out
	license=$(printf '%s\n' "$dir" | sed 's#[^/][^/]*#..#g')/LICENSE
}

if [ "$cgo" -eq 1 ]; then
	goos=$(go env GOOS)
else
	# Build constraints can link other modules on another OS, so list them
	# for every OS GoReleaser builds for, with CGO off as in the release
	# builds.
	goos=$(sed -n '/^    goos:/,/^    [a-z]/s/^      - //p' .goreleaser.yaml)
	[ -n "$goos" ] || {
		echo "$0: no goos list in .goreleaser.yaml" >&2
		exit 1
	}
fi

tmp=$(mktemp -d "${TMPDIR:-/tmp}/notices.XXXXXX")
trap 'rm -rf "$tmp"' EXIT
# For this machine, whatever GOOS the caller set.
GOBIN=$tmp GOOS='' GOARCH='' go install "$go_licenses"
# This repository's own modules are under its LICENSE, not third-party code.
root_module=$(go list -m)
module=$(cd "$dir" && go list -m)
printf '%s\n' '{{range .}}{{.LicensePath}}	{{.LicenseName}}	{{.Name}}' '{{end}}' >"$tmp/report.tmpl"
for os in $goos; do
	(
		cd "$dir"
		[ "$cgo" -eq 1 ] || export CGO_ENABLED=0
		GOOS=$os "$tmp/go-licenses" report --template "$tmp/report.tmpl" \
			--ignore "$root_module" --ignore "$module" "$pkgs"
	) >>"$tmp/libs" 2>"$tmp/log" || {
		cat "$tmp/log" >&2
		exit 1
	}
done
# Module directories, for overrides= entries that have no path to rewrite.
(cd "$dir" && go list -m -f '{{.Path}}	{{.Dir}}' all) >"$tmp/mods"
# Apply overrides=, and give each unlicensed= module its licence and a path
# of its own, so that two of them don't share a section.
sort -u "$tmp/libs" | grep . | awk -F '\t' -v OFS='\t' -v overrides="$overrides" -v unlicensed="$unlicensed" -v mods="$tmp/mods" '
	BEGIN {
		while ((getline line < mods) > 0) { split(line, f, "\t"); dir[f[1]] = f[2] }
		n = split(overrides, list, ",")
		for (i = 1; i <= n; i++)
			if (split(list[i], f, "=") == 3) { lic[f[1]] = f[2]; file[f[1]] = f[3] }
		n = split(unlicensed, list, ",")
		for (i = 1; i <= n; i++)
			if (split(list[i], f, "=") == 2) none[f[1]] = f[2]
	}
	$3 in lic {
		if ($1 ~ /\//) sub(/\/[^\/]*$/, "/" file[$3], $1)
		else {
			m = $3
			while (m != "" && !(m in dir)) sub(/\/?[^\/]*$/, "", m)
			$1 = dir[m] "/" file[$3]
		}
		$2 = lic[$3]
	}
	$2 == "Unknown" && $3 in none { $1 = "unlicensed:" $3; $2 = none[$3] }
	{ print }' >"$tmp/sorted" || true

# The same columns for the npm packages: licence file, licence, package.
node -e '
const fs = require("fs"), path = require("path");
const [dir, unlicensed] = process.argv.slice(1);
const none = Object.fromEntries(unlicensed.split(",").filter(Boolean).map((e) => {
	const i = e.lastIndexOf("=");
	return [e.slice(0, i), e.slice(i + 1)];
}));
const list = fs.readFileSync(path.resolve(dir, "bundled-packages.txt"), "utf8");
for (const rel of list.split("\n").filter(Boolean)) {
	const pkgDir = path.resolve(dir, rel);
	const { name, license: lic } = require(path.join(pkgDir, "package.json"));
	const file = fs.readdirSync(pkgDir).find((f) => /^licen[cs]e(\.|$)/i.test(f));
	if (file) console.log([path.join(pkgDir, file), typeof lic === "string" ? lic : "Unknown", name].join("\t"));
	else if (name in none) console.log(["unlicensed:" + name, none[name], name].join("\t"));
	else console.log(["", "no licence file", name].join("\t"));
}' frontend "$npm_unlicensed" >"$tmp/npm"

bad=$(awk -F '\t' -v allowed=",$allowed," '
	index(allowed, "," $2 ",") == 0 { print "  " $3 ": " $2; next }
	$1 ~ /^unlicensed:/ || $1 in seen { next }
	{ seen[$1] = 1 }
	(getline line < $1) <= 0 { print "  " $3 ": no file at " $1 }
	{ close($1) }' "$tmp/sorted" "$tmp/npm")
[ -z "$bad" ] || {
	printf '%s\n' "$0: licences not allowed or not found (see allowed=, unlicensed=, overrides= and npm_unlicensed= in this script):" "$bad" >&2
	exit 1
}

{
	printf '# Third-party notices\n\n'
	# Wrapped at 80 columns as Prettier would, since the link's length varies.
	# shellcheck disable=SC2016 # the backticks are Markdown
	printf '%s ' "This code is MIT-licensed (see [LICENSE]($license)). Release binaries" \
		'include the third-party code below, whose licences require these notices to' \
		'travel with the binaries. `scripts/notices.sh` writes this file; do not edit' \
		'it by hand.' | awk '{
			line = $1
			for (i = 2; i <= NF; i++)
				if (length(line) + 1 + length($i) <= 80) line = line " " $i
				else { print line; line = $i }
			print line
		}'
	cat <<'EOF'

## Go standard library (BSD-3-Clause)

The Go runtime and standard library, from https://go.dev/LICENSE:

```text
Copyright 2009 The Go Authors.

Redistribution and use in source and binary forms, with or without
modification, are permitted provided that the following conditions are
met:

   * Redistributions of source code must retain the above copyright
notice, this list of conditions and the following disclaimer.
   * Redistributions in binary form must reproduce the above
copyright notice, this list of conditions and the following disclaimer
in the documentation and/or other materials provided with the
distribution.
   * Neither the name of Google LLC nor the names of its
contributors may be used to endorse or promote products derived from
this software without specific prior written permission.

THIS SOFTWARE IS PROVIDED BY THE COPYRIGHT HOLDERS AND CONTRIBUTORS
"AS IS" AND ANY EXPRESS OR IMPLIED WARRANTIES, INCLUDING, BUT NOT
LIMITED TO, THE IMPLIED WARRANTIES OF MERCHANTABILITY AND FITNESS FOR
A PARTICULAR PURPOSE ARE DISCLAIMED. IN NO EVENT SHALL THE COPYRIGHT
OWNER OR CONTRIBUTORS BE LIABLE FOR ANY DIRECT, INDIRECT, INCIDENTAL,
SPECIAL, EXEMPLARY, OR CONSEQUENTIAL DAMAGES (INCLUDING, BUT NOT
LIMITED TO, PROCUREMENT OF SUBSTITUTE GOODS OR SERVICES; LOSS OF USE,
DATA, OR PROFITS; OR BUSINESS INTERRUPTION) HOWEVER CAUSED AND ON ANY
THEORY OF LIABILITY, WHETHER IN CONTRACT, STRICT LIABILITY, OR TORT
(INCLUDING NEGLIGENCE OR OTHERWISE) ARISING IN ANY WAY OUT OF THE USE
OF THIS SOFTWARE, EVEN IF ADVISED OF THE POSSIBILITY OF SUCH DAMAGE.
```
EOF
	# One section per licence file, Go modules first. A module in the cache is
	# named by its directory there, without the @version and with the cache's
	# !x escapes for capitals undone, so a dependency bump alone changes nothing.
	{ awk -F '\t' -v cache="$(go env GOMODCACHE)/" '
		!($1 in names) { order[++n] = $1; names[$1] = $2; pkg[$1] = $3; next }
		index(", " names[$1] ", ", ", " $2 ", ") == 0 { names[$1] = names[$1] ", " $2 }
		END {
			for (i = 1; i <= n; i++) {
				path = order[i]
				name = pkg[path]
				if (index(path, cache) == 1) {
					name = substr(path, length(cache) + 1)
					sub(/\/[^\/]*$/, "", name)
					sub(/@[^\/]*/, "", name)
					while (match(name, /![a-z]/))
						name = substr(name, 1, RSTART - 1) toupper(substr(name, RSTART + 1, 1)) substr(name, RSTART + 2)
				}
				print name "\t" path "\t" names[path] "\tgo"
			}
		}' "$tmp/sorted" | LC_ALL=C sort
		awk -F '\t' '{ print $3 "\t" $1 "\t" $2 "\tnpm" }' "$tmp/npm" | LC_ALL=C sort
	} | awk -F '\t' '
		# Print a file in a code block: CRs and blank edge lines dropped, the
		# fence longer than any run of backticks inside.
		function block(file,    line, k, lines, first, last, run, fence) {
			k = 0
			while ((getline line < file) > 0) {
				sub(/\r$/, "", line)
				lines[++k] = line
				while (match(line, /`+/)) {
					if (RLENGTH > run) run = RLENGTH
					line = substr(line, RSTART + RLENGTH)
				}
			}
			close(file)
			for (first = 1; first <= k && lines[first] ~ /^[ \t]*$/; first++);
			for (last = k; last >= first && lines[last] ~ /^[ \t]*$/; last--);
			fence = "```"
			while (length(fence) <= run) fence = fence "`"
			print fence "text"
			for (; first <= last; first++) print lines[first]
			print fence
		}
		{
			printf "\n## `%s` (%s)\n\n", $1, $3
			if ((getline line < $2) <= 0) {
				if ($4 == "npm") print "The package has no licence file; its package.json names this licence."
				else print "The module has no licence file; the headers of its files name this licence."
				next
			}
			close($2)
			if ($4 == "npm") printf "From <https://www.npmjs.com/package/%s>:\n\n", $1
			else printf "From <https://pkg.go.dev/%s>:\n\n", $1
			block($2)
			dir = $2
			sub(/\/[^\/]*$/, "", dir)
			split("NOTICE NOTICE.txt NOTICE.md", notices, " ")
			for (i = 1; i <= 3; i++)
				if (dir "/" notices[i] != $2 && (getline line < (dir "/" notices[i])) > 0) {
					close(dir "/" notices[i])
					printf "\nIts %s file:\n\n", notices[i]
					block(dir "/" notices[i])
				}
		}'
	for section; do
		printf '\n'
		cat "$section"
	done
} >"$tmp/notices.md"

if [ "$check" -eq 1 ]; then
	diff -u "$out" "$tmp/notices.md" >&2 || {
		echo "$0: $out is stale: run make notices" >&2
		exit 1
	}
else
	cp "$tmp/notices.md" "$out"
fi
