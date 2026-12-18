#!/usr/bin/env bash
# Create the release tag v<Version> from version.go on GITHUB_SHA and write it to GITHUB_OUTPUT as tag.
#
# The tag follows the Go module's semantic version (the module path ends in /v2),
# so `go install github.com/stoneream/diary-generator/v2@latest` keeps resolving it.
# The tag is created through the API before anything is built: creating a ref that
# already exists fails, so a version can never be released twice. Bump version.go first.
#
# Needs GH_TOKEN with contents: write, GITHUB_REPOSITORY, GITHUB_SHA and GITHUB_OUTPUT.
set -euo pipefail

version=$(sed -n 's/^const Version = "\(.*\)"$/\1/p' version.go)
if [[ ! "$version" =~ ^(0|[1-9][0-9]*)\.(0|[1-9][0-9]*)\.(0|[1-9][0-9]*)$ ]]; then
  echo "::error file=version.go::Could not read a version of the form X.Y.Z from version.go (got '$version')."
  exit 1
fi

tag="v$version"
if output=$(gh api -X POST "repos/$GITHUB_REPOSITORY/git/refs" \
  -f ref="refs/tags/$tag" -f sha="$GITHUB_SHA" 2>&1); then
  echo "tag=$tag" >>"$GITHUB_OUTPUT"
  echo "Reserved tag $tag for commit $GITHUB_SHA."
  exit 0
fi

if [[ "$output" == *"Reference already exists"* ]]; then
  echo "::error file=version.go::Tag $tag already exists. Bump Version in version.go before releasing."
else
  echo "$output" >&2
fi
exit 1
