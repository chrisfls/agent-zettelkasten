#!/usr/bin/env bash
# Publishes the zettel skills to the Amp User Skills repository and the Amp
# plugin to the Amp User Plugins repository, at the CLI's version. It changes
# only the paths it owns and never force-pushes.
#
# AMP_USER_SKILLS_URL and AMP_USER_PLUGINS_URL replace the Amp-hosted
# repositories, for tests against local repositories.
set -euo pipefail

root=$(cd "$(dirname "$0")/.." && pwd)
version=$(sed -n 's/^const version = "\(.*\)"$/\1/p' "$root/cmd/zettel/main.go")
[ -n "$version" ] || { echo "publish-amp: no version in cmd/zettel/main.go" >&2; exit 1; }
work=$(mktemp -d)
trap 'rm -rf "$work"' EXIT

# publish <amp-kind> <url-override> <dest>=<source>...
publish() {
	local kind=$1 url=$2 dir="$work/$1" exists=1 pair
	shift 2
	git init -q -b main "$dir"
	if [ -z "$url" ]; then
		local repo
		repo=$(amp "$kind" repositories --json | jq -c '.[] | select(.scope == "user")')
		url=$(jq -r .cloneURL <<<"$repo")
		[ "$(jq -r .exists <<<"$repo")" = true ] || exists=0
		git -C "$dir" config credential.helper '!amp git-credential-helper'
	fi
	git -C "$dir" remote add origin "$url"
	if [ "$exists" = 1 ] && git -C "$dir" ls-remote --exit-code origin refs/heads/main >/dev/null; then
		git -C "$dir" fetch -q origin main
		git -C "$dir" reset -q --hard FETCH_HEAD
	fi

	local owned=()
	for pair in "$@"; do
		local dest=${pair%%=*} src=${pair#*=}
		mkdir -p "$dir/$dest"
		rsync -a --delete --exclude .DS_Store "$root/$src/" "$dir/$dest/"
		owned+=("$dest")
	done

	git -C "$dir" add -A -- "${owned[@]}"
	local other
	other=$(git -C "$dir" status --porcelain -- . "${owned[@]/#/:!}")
	if [ -n "$other" ]; then
		printf 'publish-amp: %s has changes outside %s; pushed nothing:\n%s\n' "$url" "${owned[*]}" "$other" >&2
		exit 1
	fi
	if git -C "$dir" diff --cached --quiet; then
		echo "publish-amp: $kind already at v$version"
		return
	fi
	git -C "$dir" commit -q -m "zettelkasten v$version"
	git -C "$dir" push -q origin HEAD:main || { echo "publish-amp: push to $url failed; it has none of this run's changes" >&2; exit 1; }
	echo "publish-amp: pushed v$version to $kind"
}

publish skill "${AMP_USER_SKILLS_URL:-}" zettel-write=skills/zettel-write zettel-search=skills/zettel-search
publish plugins "${AMP_USER_PLUGINS_URL:-}" zettelkasten=amp/zettelkasten
