#!/usr/bin/env bash
set -euo pipefail

note="$(pwd)/releases/$RELEASE_TAG.md"
title=$(head -n 1 "$note")
cd "$1"
archives=("arg_${RELEASE_TAG}_darwin_arm64.tar.gz" "arg_${RELEASE_TAG}_linux_amd64.tar.gz")
sha256sum "${archives[@]}" > SHA256SUMS
files=("${archives[@]}" SHA256SUMS)
release=(gh release)
repo=(--repo "$GITHUB_REPOSITORY")

if git show-ref --verify --quiet "refs/tags/$RELEASE_TAG"; then
  test "$(git rev-parse "$RELEASE_TAG^{commit}")" = "$RELEASE_SHA"
fi
if ! state=$("${release[@]}" view "$RELEASE_TAG" "${repo[@]}" --json isDraft,targetCommitish,assets); then
  "${release[@]}" create "$RELEASE_TAG" "${repo[@]}" --target "$RELEASE_SHA" \
    --draft --title "${title#\# }" --notes-file "$note"
  state=$("${release[@]}" view "$RELEASE_TAG" "${repo[@]}" --json isDraft,targetCommitish,assets)
fi

draft=$(jq -r '.isDraft' <<< "$state")
if [[ "$draft" == true ]]; then
  jq -e --arg sha "$RELEASE_SHA" '.targetCommitish == $sha' <<< "$state" > /dev/null
else
  test "$(git rev-parse --verify "$RELEASE_TAG^{commit}")" = "$RELEASE_SHA"
fi

download=$(mktemp -d)
trap 'rm -rf -- "$download"' EXIT
for file in "${files[@]}"; do
  asset_state=$(jq -r --arg file "$file" '.assets[] | select(.name == $file) | (.state // "present")' <<< "$state")
  if [[ "$draft" == true && "$asset_state" == starter ]]; then
    "${release[@]}" delete-asset "$RELEASE_TAG" "$file" "${repo[@]}" --yes
    asset_state=
  fi
  if [[ -z "$asset_state" ]]; then
    test "$draft" = true
    "${release[@]}" upload "$RELEASE_TAG" "${repo[@]}" "$file"
  fi
  "${release[@]}" download "$RELEASE_TAG" "${repo[@]}" --pattern "$file" --dir "$download"
  cmp "$file" "$download/$file"
done
expected=$(printf '%s\n' "${files[@]}" | LC_ALL=C sort)
actual=$("${release[@]}" view "$RELEASE_TAG" "${repo[@]}" --json assets --jq '.assets[].name' | LC_ALL=C sort)
test "$actual" = "$expected"
if [[ "$draft" == true ]]; then
  "${release[@]}" edit "$RELEASE_TAG" "${repo[@]}" --draft=false
fi
