#!/usr/bin/env bash

# batch_upsert_csv.sh

set -euo pipefail

## Usage
# ./batch_upsert_seed_data.sh [DB_URL]
# DB_URL is the PostgreSQL connection URL (default is postgresql://postgres:postgres@127.0.0.1:15432/postgres)

## Example
# ./batch_upsert_seed_data.sh "postgresql://postgres:postgres@127.0.0.1:15432/postgres"

CURRENT_DIR=$(cd "$(dirname "$0")" && pwd)
SEEDS_DIR=$CURRENT_DIR/../testdata/csv
DB_URL="postgresql://${DATABASE_USER:-postgres}:${DATABASE_PASSWORD:-password}@${DATABASE_HOST:-localhost}:${DATABASE_PORT:-15432}/${DATABASE_NAME:-postgres}?sslmode=${DATABASE_SSL_MODE:-disable}"

if [ ! -d "$SEEDS_DIR" ]; then
  echo "Error: seeds directory not found: $SEEDS_DIR" >&2
  exit 1
fi

shopt -s nullglob
for csv_path in "$SEEDS_DIR"/*.csv; do
  table_name=$(basename "$csv_path" .csv | sed -E 's/^[0-9]+_//')

  echo "[$(date +'%Y-%m-%d %H:%M:%S')] Upserting '$csv_path' to '$table_name'"

  "$CURRENT_DIR/upsert_csv.sh" \
    "$csv_path" \
    "$table_name" \
    "$DB_URL"
done

echo "All done!"
