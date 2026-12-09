#!/usr/bin/env bash
set -euo pipefail

SPEC_NUMBER=1
SPEC_FILE=".scratch/wayfinder/spec.md"

issue_for_file() {
  case "$1" in
    06-tracer-bullet-event-types.md) echo 8 ;;
    07-create-event-type.md) echo 9 ;;
    08-availability-and-booking-page.md) echo 10 ;;
    09-create-booking.md) echo 11 ;;
    10-events-and-cancel.md) echo 12 ;;
    11-browser-e2e.md) echo 13 ;;
    12-deploy-readme.md) echo 14 ;;
    13-ci-checks.md) echo 15 ;;
    14-release-please.md) echo 16 ;;
    15-generated-client-sdk.md) echo 17 ;;
    16-conflict-coverage.md) echo 18 ;;
    *) echo "" ;;
  esac
}

gh issue edit "$SPEC_NUMBER" --body-file "$SPEC_FILE" >/dev/null

for file in .scratch/wayfinder/issues/*.md; do
  name="$(basename "$file")"
  issue="$(issue_for_file "$name")"
  if [ -z "$issue" ]; then
    continue
  fi

  body_file="$file"
  tmp=""
  if ! grep -q '^Spec: #1' "$file"; then
    tmp="$(mktemp)"
    {
      printf 'Spec: #1\n\n'
      cat "$file"
    } > "$tmp"
    body_file="$tmp"
  fi

  gh issue edit "$issue" --body-file "$body_file" >/dev/null
  if [ -n "$tmp" ]; then
    rm -f "$tmp"
  fi
done
