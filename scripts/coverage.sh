#!/bin/sh
set -eu
cd "$(dirname "$0")/.."

export LC_ALL=C
reports_dir=$(mktemp -d)
trap 'rm -rf "$reports_dir"' EXIT
profile="${1:-$reports_dir/coverage.out}"
minimum=50

# запускаем все тесты один раз
go test -count=1 -coverprofile="$profile" ./...

# второй отчёт без пакетов protobuf и Swagger
app_profile="$reports_dir/app.out"
awk '!/^ticket-system\/internal\/pb\//' "$profile" > "$app_profile"

check_coverage() {
  report=$(go tool cover -func="$1")
  coverage=$(printf '%s\n' "$report" | awk '
    /^total:/ { sub(/%$/, "", $NF); print $NF; found = 1 }
    END { if (!found) exit 1 }
  ')
  printf '%s: %s%%\n' "$2" "$coverage"
  if ! awk -v coverage="$coverage" -v minimum="$minimum" 'BEGIN { exit !(coverage >= minimum) }'; then
    failed=1
  fi
}

failed=0
check_coverage "$profile" "Statement coverage (all packages)"
check_coverage "$app_profile" "Statement coverage (excluding internal/pb)"
if [ "$failed" -ne 0 ]; then
  printf 'Coverage is below the required minimum of %s%%.\n' "$minimum" >&2
  exit 1
fi
