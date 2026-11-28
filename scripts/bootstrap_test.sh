#!/usr/bin/env bash
set -euo pipefail

cd "$(dirname "${BASH_SOURCE[0]}")/.."

fail() {
    printf 'FAIL: %s\n' "$1" >&2
    exit 1
}

expected_module=github.com/BerkinZorba/Insider
export GOWORK=off

[[ -f go.mod ]] || fail 'go.mod is missing'
module_info=$(go list -m -f '{{.Path}} {{.GoVersion}}')
read -r module_path go_version <<< "$module_info"
[[ "$module_path" == "$expected_module" ]] || fail "expected module $expected_module, got $module_path"
[[ "$go_version" =~ ^1\.25(\.[0-9]+)?$ ]] || fail "expected Go 1.25, got ${go_version:-no Go version}"

packages=$(go list ./...)
for package in cmd/{api,worker,provider-mock} internal/{api,domain,repository,queue,ratelimit,delivery,observability}; do
    import_path="$expected_module/$package"
    grep -Fxq -- "$import_path" <<< "$packages" || fail "go list ./... did not find $import_path"
done

services=$(docker compose -f docker-compose.yml config --services | LC_ALL=C sort)
expected_services=$(printf '%s\n' api db migrate provider-mock worker)
[[ "$services" == "$expected_services" ]] || fail "expected Compose services api, db, migrate, provider-mock, worker. Found: ${services:-none}"

printf 'Bootstrap checks passed.\n'
