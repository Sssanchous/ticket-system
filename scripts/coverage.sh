#!/bin/sh
set -eu
cd "$(dirname "$0")/.."

export LC_ALL=C
reports_dir=$(mktemp -d)
trap 'rm -rf "$reports_dir"' EXIT
profile="${1:-$reports_dir/coverage.out}"
minimum=50

# учитываем вызовы между пакетами внутри каждого сервиса
for service in ticket history notification; do
  GOWORK=off go -C "$service" test -count=1 -coverpkg=./... -coverprofile="$reports_dir/$service.out" ./...
done
awk 'FNR > 1 || NR == 1' "$reports_dir"/*.out > "$profile"

app_profile="$reports_dir/app.out"
grep -v '/internal/pb/' "$profile" > "$app_profile"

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
