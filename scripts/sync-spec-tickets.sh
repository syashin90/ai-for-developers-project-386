#!/usr/bin/env bash
set -euo pipefail

SPEC_NUMBER=1
SPEC_FILE=".scratch/wayfinder/spec.md"
TRACER_FILE=".scratch/wayfinder/issues/06-tracer-bullet-event-types.md"
TRACER_ISSUE=8

gh issue edit "$SPEC_NUMBER" --body-file "$SPEC_FILE"
gh issue edit "$TRACER_ISSUE" --body-file "$TRACER_FILE"

for issue in $(seq 8 18); do
  body="$(gh issue view "$issue" --json body --jq .body)"
  if grep -q 'Spec: #1' <<<"$body"; then
    continue
  fi

  tmp="$(mktemp)"
  {
    printf 'Spec: #1\n\n'
    printf '%s\n' "$body"
  } > "$tmp"
  gh issue edit "$issue" --body-file "$tmp" >/dev/null
  rm -f "$tmp"
done
