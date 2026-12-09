#!/usr/bin/env bash
set -euo pipefail

SPEC_NUMBER=1
SPEC_FILE=".scratch/wayfinder/spec.md"
TRACER_FILE=".scratch/wayfinder/issues/06-tracer-bullet-event-types.md"
TRACER_ISSUE=8

gh issue edit "$SPEC_NUMBER" --body-file "$SPEC_FILE"
gh issue edit "$TRACER_ISSUE" --body-file "$TRACER_FILE"

find_issue() {
  local title="$1"
  gh issue list --state all --limit 200 --json number,title --template '{{range .}}{{.number}}{{"\t"}}{{.title}}{{"\n"}}{{end}}' |
    awk -F '\t' -v t="$title" '$2 == t { print $1; exit }'
}

for file in .scratch/wayfinder/issues/*.md; do
  number="$(basename "$file" | cut -d- -f1)"
  if [ "$number" = "06" ]; then
    continue
  fi
  title="$(head -1 "$file" | sed 's/^# //')"
  issue="$(find_issue "$title")"
  if [ -z "$issue" ]; then
    continue
  fi
  body="$(gh issue view "$issue" --json body --jq .body)"
  if ! grep -q 'Spec: #1' <<<"$body"; then
    tmp="$(mktemp)"
    {
      printf 'Spec: #1\n\n'
      printf '%s\n' "$body"
    } > "$tmp"
    gh issue edit "$issue" --body-file "$tmp" >/dev/null
    rm -f "$tmp"
  fi
done
