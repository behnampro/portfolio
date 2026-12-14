#!/usr/bin/env bash
set -euo pipefail

if [[ $# != 1 ]]; then
    echo "Usage: backup.sh DEPLOY_ROOT" >&2
    exit 2
fi

: "${RESTIC_REPOSITORY:?Configure an off-server restic repository}"
export DEPLOY_ROOT
DEPLOY_ROOT=$(cd -- "$1" && pwd)
current="$DEPLOY_ROOT/state/current.env"
exec 9>"$DEPLOY_ROOT/state/deploy.lock"
flock 9

IFS='=' read -r _ commit < "$current"
if [[ ! $commit =~ ^[0-9a-f]{40}$ ]]; then
    echo "Invalid current release" >&2
    exit 2
fi

compose=(docker compose --env-file "$current" --file "$DEPLOY_ROOT/releases/$commit/compose.yaml")
umask 077
work_dir=$(mktemp -d)
trap 'rm -rf -- "$work_dir"' EXIT

for app in portfolio blog; do
    "${compose[@]}" exec -T postgres sh -c 'exec pg_dump --username "$POSTGRES_USER" --format custom "$1"' sh "$app" \
        > "$work_dir/$app.dump"
    "${compose[@]}" exec -T "$app" tar -C /app/storage -czf - . > "$work_dir/$app-storage.tar.gz"
done

cd -- "$work_dir"
restic backup --tag behnaam portfolio.dump blog.dump portfolio-storage.tar.gz blog-storage.tar.gz
