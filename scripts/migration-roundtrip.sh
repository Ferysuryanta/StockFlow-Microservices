#!/usr/bin/env bash
#
# Migration chain integrity check for one service.
#
# Runs every migration in <service>/migrations with golang-migrate, exactly as a
# developer or deployment would, and verifies:
#   1. migration files are well-formed (unique versions, every up has a down);
#   2. `up` reaches the highest version found in the directory, not dirty;
#   3. `down -all` removes every table except schema_migrations;
#   4. a second `up` succeeds again and reaches the same version.
#
# Migrations are discovered from the directory, never listed by hand, so a
# broken file cannot be skipped silently.
#
# Usage:
#   DATABASE_BASE_URL=postgres://user:password@localhost:5432 \
#     scripts/migration-roundtrip.sh services/inventory-service inventory_db
#
# Requirements: migrate (golang-migrate, built with the postgres tag), psql.
# The target database must already exist and must be disposable: this script
# drops all of its migration-managed objects.

set -euo pipefail

service_dir="${1:?usage: $0 <service-dir> <database>}"
database="${2:?usage: $0 <service-dir> <database>}"
base_url="${DATABASE_BASE_URL:?DATABASE_BASE_URL is required}"
migrate_bin="${MIGRATE_BIN:-migrate}"

migrations_dir="${service_dir}/migrations"
db_url="${base_url}/${database}?sslmode=${PGSSLMODE:-disable}"

fail() {
  echo "FAIL [${database}]: $*" >&2
  exit 1
}

log() {
  echo "==> [${database}] $*"
}

run_migrate() {
  "${migrate_bin}" -path "${migrations_dir}" -database "${db_url}" "$@"
}

current_version() {
  # golang-migrate prints the version (and " (dirty)" when dirty) on stderr.
  run_migrate version 2>&1 | tail -n 1
}

user_tables() {
  psql "${db_url}" -v ON_ERROR_STOP=1 -At -c \
    "SELECT COALESCE(string_agg(tablename, ',' ORDER BY tablename), '')
       FROM pg_tables
      WHERE schemaname = 'public' AND tablename <> 'schema_migrations'"
}

[[ -d "${migrations_dir}" ]] || fail "migrations directory not found: ${migrations_dir}"

# 1. File structure checks.
mapfile -t up_files < <(find "${migrations_dir}" -maxdepth 1 -name '*.up.sql' -printf '%f\n' | sort)
[[ ${#up_files[@]} -gt 0 ]] || fail "no *.up.sql files in ${migrations_dir}"

duplicates="$(printf '%s\n' "${up_files[@]}" | cut -d_ -f1 | uniq -d)"
[[ -z "${duplicates}" ]] || fail "duplicate migration versions: ${duplicates}"

for up in "${up_files[@]}"; do
  down="${up%.up.sql}.down.sql"
  [[ -f "${migrations_dir}/${down}" ]] || fail "missing down migration for ${up}"
done

expected_version="$((10#$(printf '%s\n' "${up_files[@]}" | tail -n 1 | cut -d_ -f1)))"
log "discovered ${#up_files[@]} migrations; expected final version ${expected_version}"

# 2. Clean install.
log "migrate up"
run_migrate up
version="$(current_version)"
[[ "${version}" == "${expected_version}" ]] || fail "after up: version '${version}', expected '${expected_version}'"

# 3. Full rollback.
log "migrate down -all"
run_migrate down -all
remaining="$(user_tables)"
[[ -z "${remaining}" ]] || fail "tables left after down -all: ${remaining}"

# 4. Re-apply.
log "migrate up (second pass)"
run_migrate up
version="$(current_version)"
[[ "${version}" == "${expected_version}" ]] || fail "after second up: version '${version}', expected '${expected_version}'"

log "OK: up -> down -all -> up reached version ${expected_version}"
