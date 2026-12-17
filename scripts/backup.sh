#!/bin/sh
set -eu

stamp=$(date -u +%Y%m%dT%H%M%SZ)
target="backups/$stamp"
mkdir -p "$target"
docker compose exec -T postgres sh -c 'pg_dump --format=custom --username="$POSTGRES_USER" "$POSTGRES_DB"' > "$target/database.dump"
docker compose cp api:/data/media "$target/media"
printf 'Backup written to %s\n' "$target"
