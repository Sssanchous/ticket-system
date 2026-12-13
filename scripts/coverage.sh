#!/bin/sh
set -eu
cd "$(dirname "$0")/.."

export LC_ALL=C
profile="${1:-coverage.out}"
minimum=50

packages=$(go list ./internal/...)
# Для отчёта берём прикладные пакеты internal с их собственными тестами.
tested_packages=$(printf '%s\n' "$packages" | awk '!/\/internal\/(pb|events)\//')
go test -count=1 -cover -coverprofile="$profile" $tested_packages
report=$(go tool cover -func="$profile")
coverage=$(printf '%s\n' "$report" | awk '
  /^total:/ { sub(/%$/, "", $NF); print $NF; found = 1 }
  END { if (!found) exit 1 }
')

printf '\nStatement coverage: %s%%\n' "$coverage"
if ! awk -v coverage="$coverage" -v minimum="$minimum" 'BEGIN { exit !(coverage >= minimum) }'; then
  printf 'Coverage is below the required minimum.\n' >&2
  exit 1
fi
