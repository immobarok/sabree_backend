#!/usr/bin/env bash
set -euo pipefail

if [ -f .env ]; then
  set -a
  source .env
  set +a
fi

: "${POSTGRES_DSN:?POSTGRES_DSN must be set}"

TIMESTAMP=$(date -u +"%Y%m%dT%H%M%SZ")
BACKUP_DIR="${BACKUP_DIR:-./backups}"
mkdir -p "$BACKUP_DIR"

BACKUP_FILE="${BACKUP_DIR}/sabree_${TIMESTAMP}.dump"
CHECKSUM_FILE="${BACKUP_FILE}.sha256"

echo "[1/4] Creating compressed PostgreSQL dump..."
pg_dump --format=custom --compress=9 --no-owner --no-privileges "$POSTGRES_DSN" -f "$BACKUP_FILE"

if command -v sha256sum >/dev/null 2>&1; then
  sha256sum "$BACKUP_FILE" > "$CHECKSUM_FILE"
else
  shasum -a 256 "$BACKUP_FILE" > "$CHECKSUM_FILE"
fi
echo "[2/4] Checksum generated: $(cat "$CHECKSUM_FILE")"

if [ -n "${RESTORE_TEST_DSN:-}" ]; then
  echo "[3/4] Running automated restore verification..."
  pg_restore --clean --if-exists --no-owner --no-privileges --exit-on-error -d "$RESTORE_TEST_DSN" "$BACKUP_FILE"

  psql "$RESTORE_TEST_DSN" -v ON_ERROR_STOP=1 -c "
    SELECT
      (SELECT count(*) FROM organizations) AS organizations,
      (SELECT count(*) FROM users) AS users,
      (SELECT count(*) FROM projects) AS projects,
      (SELECT count(*) FROM programme_revisions) AS revisions,
      (SELECT count(*) FROM audit_logs) AS audit_logs;
  "
  echo "[3/4] Restore test PASSED."
else
  echo "[3/4] RESTORE_TEST_DSN not set, skipping restore verification."
fi

if [ -n "${BACKUP_STORAGE_BUCKET:-}" ]; then
  echo "[4/4] Uploading backup to object storage bucket ${BACKUP_STORAGE_BUCKET}..."
  ENDPOINT_ARGS=()
  if [ -n "${BACKUP_STORAGE_ENDPOINT:-}" ]; then
    ENDPOINT_ARGS=(--endpoint-url "$BACKUP_STORAGE_ENDPOINT")
  fi

  AWS_ACCESS_KEY_ID="${BACKUP_STORAGE_ACCESS_KEY_ID:-${STORAGE_ACCESS_KEY_ID:-}}" \
  AWS_SECRET_ACCESS_KEY="${BACKUP_STORAGE_SECRET_ACCESS_KEY:-${STORAGE_SECRET_ACCESS_KEY:-}}" \
  AWS_DEFAULT_REGION="${BACKUP_STORAGE_REGION:-auto}" \
  aws s3 cp "$BACKUP_FILE" "s3://${BACKUP_STORAGE_BUCKET}/nightly/$(basename "$BACKUP_FILE")" "${ENDPOINT_ARGS[@]}"

  AWS_ACCESS_KEY_ID="${BACKUP_STORAGE_ACCESS_KEY_ID:-${STORAGE_ACCESS_KEY_ID:-}}" \
  AWS_SECRET_ACCESS_KEY="${BACKUP_STORAGE_SECRET_ACCESS_KEY:-${STORAGE_SECRET_ACCESS_KEY:-}}" \
  AWS_DEFAULT_REGION="${BACKUP_STORAGE_REGION:-auto}" \
  aws s3 cp "$CHECKSUM_FILE" "s3://${BACKUP_STORAGE_BUCKET}/nightly/$(basename "$CHECKSUM_FILE")" "${ENDPOINT_ARGS[@]}"

  echo "[4/4] Backup uploaded successfully."
else
  echo "[4/4] BACKUP_STORAGE_BUCKET not set; backup kept locally at ${BACKUP_FILE}."
fi
