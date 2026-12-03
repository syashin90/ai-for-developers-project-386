#!/usr/bin/env bash
set -euo pipefail

ROOT=".scratch/wayfinder"
SPEC_NUMBER=1
MAP_TITLE="Map: Календарь звонков — путь к сдаче"

gh label create "wayfinder:map" --color "0E8A16" --description "Wayfinder map" 2>/dev/null || true
gh label create "wayfinder:grilling" --color "5319E7" --description "Wayfinder decision ticket" 2>/dev/null || true
gh label create "wayfinder:task" --color "1D76DB" --description "Wayfinder implementation ticket" 2>/dev/null || true
gh label create "ready-for-agent" --color "0E8A16" --description "Ready for an agent" 2>/dev/null || true
gh label create "ready-for-human" --color "FBCA04" --description "Needs a human" 2>/dev/null || true

find_issue() {
  local title="$1"
  gh issue list --state all --search "$title in:title" --json number,title --jq '.[] | "\(.number)\t\(.title)"' |
    awk -F '\t' -v t="$title" '$2 == t { print $1; exit }'
}

create_issue() {
  local title="$1" body_file="$2" label="$3" extra_label="${4:-}"
  local number
  number="$(find_issue "$title")"
  if [ -n "$number" ]; then
    printf '%s\n' "$number"
    return
  fi

  local args=(--title "$title" --body-file "$body_file" --label "$label")
  if [ -n "$extra_label" ]; then
    args+=(--label "$extra_label")
  fi

  gh issue create "${args[@]}" | tail -1 | sed 's#.*/##'
}

decision_links="$(mktemp)"
ticket_links="$(mktemp)"
trap 'rm -f "$decision_links" "$ticket_links"' EXIT

for file in "$ROOT"/issues/*.md; do
  name="$(basename "$file")"
  number="${name%%-*}"
  title="$(head -1 "$file" | sed 's/^# //')"
  tmp="$(mktemp)"
  sed 's/^Spec: .*/Spec: #'"$SPEC_NUMBER"'/' "$file" > "$tmp"

  if [ "$number" -le 5 ]; then
    issue_number="$(create_issue "$title" "$tmp" "wayfinder:grilling")"
    gh issue close "$issue_number" --reason completed >/dev/null 2>&1 || true
    printf -- '- #%s %s\n' "$issue_number" "$title" >> "$decision_links"
  else
    extra_label="ready-for-agent"
    if grep -q '^Status: ready-for-human' "$file"; then
      extra_label="ready-for-human"
    fi
    issue_number="$(create_issue "$title" "$tmp" "wayfinder:task" "$extra_label")"
    printf -- '- #%s %s\n' "$issue_number" "$title" >> "$ticket_links"
  fi

  rm -f "$tmp"
done

map_body="$(mktemp)"
{
  printf '# %s\n\n' "$MAP_TITLE"
  printf '## Destination\n\n'
  printf 'Готовый к сдаче сервис бронирования: контракт, типы встреч, доступность на 14 дней, создание и отмена встреч с защитой от конфликтов, админка, `/events`, API- и браузерные тесты, CI и публичный деплой.\n\n'
  printf '## Notes\n\n'
  printf -- '- Spec: #%s\n' "$SPEC_NUMBER"
  printf -- '- Local tracker source: `.scratch/wayfinder/` (mirrored here).\n'
  printf -- '- Stack: Go 1.22, Postgres, TypeSpec/OpenAPI/Go types/TS SDK, Go templates + HTMX, Docker.\n\n'
  printf '## Decisions so far\n\n'
  cat "$decision_links"
  printf '\n## Tickets\n\n'
  cat "$ticket_links"
  printf '\n## Not yet specified\n\n'
  printf -- '- Нет открытого тумана: оставшиеся детали зафиксированы в тикетах.\n\n'
  printf '## Out of scope\n\n'
  printf -- '- Авторизация, личные кабинеты, несколько владельцев.\n'
  printf -- '- Внешние календари, уведомления, reschedule, отмена гостем, выбор таймзоны.\n'
  printf -- '- Редактирование типа встречи, пагинация, аудит.\n'
} > "$map_body"

map_number="$(find_issue "$MAP_TITLE")"
if [ -n "$map_number" ]; then
  gh issue edit "$map_number" --body-file "$map_body" --add-label "wayfinder:map" >/dev/null
else
  gh issue create --title "$MAP_TITLE" --body-file "$map_body" --label "wayfinder:map" >/dev/null
fi

rm -f "$map_body"
