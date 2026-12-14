#!/usr/bin/env sh
set -eu

cd "$(dirname "$0")"

BACKUP_DIR="${BACKUP_DIR:-./backups}"
RETENTION_DAYS="${BACKUP_RETENTION_DAYS:-14}"
STAMP="$(date -u +%Y%m%dT%H%M%SZ)"

mkdir -p "$BACKUP_DIR"
docker compose -f docker-compose.saas.yml exec -T postgres \
  pg_dump -U zuno -d zuno | gzip > "$BACKUP_DIR/zuno-$STAMP.sql.gz"

find "$BACKUP_DIR" -type f -name 'zuno-*.sql.gz' -mtime "+$RETENTION_DAYS" -delete
echo "backup written: $BACKUP_DIR/zuno-$STAMP.sql.gz"
