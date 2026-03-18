#!/usr/bin/env bash

set -euo pipefail

## Usage
# ./upsert_csv.sh <csv_file> <target_table> [db_url]
# csv_file     : Path to the CSV file you want to upsert
# target_table : Target table name
# db_url       : (Optional) psql connection URL (e.g. postgresql://user:pass@host/dbname)

## Example
# ./upsert_csv.sh ./testdata/csv/authors.csv authors "postgresql://postgres:postgres@127.0.0.1:15432/postgres"

if [ $# -lt 2 ]; then
  echo "Usage: $0 <csv_file> <target_table> [db_url]"
  echo "  csv_file     : Path to the CSV file you want to upsert"
  echo "  target_table : Target table name"
  echo "  db_url       : (Optional) psql connection URL (e.g. postgresql://user:pass@host/dbname)"
  exit 1
fi

CSV_FILE=$1
TARGET_TABLE=$2
DB_URL=$3

IFS= read -r header < <(head -n1 "$CSV_FILE")
IFS=',' read -ra cols <<< "$header"

cols_list=$(IFS=','; echo "${cols[*]}")

update_clause=""
for col in "${cols[@]}"; do
  if [ "$col" != "id" ]; then
    update_clause+="$col = EXCLUDED.$col, "
  fi
done

update_clause=${update_clause%, }

TMP_TABLE="tmp_${TARGET_TABLE}_$(date +%s)"
psql "$DB_URL" -v ON_ERROR_STOP=1 <<SQL
  CREATE TABLE $TMP_TABLE (LIKE $TARGET_TABLE INCLUDING ALL);
SQL

psql "$DB_URL" -v ON_ERROR_STOP=1 -c "\copy $TMP_TABLE FROM '$CSV_FILE' WITH CSV HEADER"

psql "$DB_URL" -v ON_ERROR_STOP=1 <<SQL
  INSERT INTO $TARGET_TABLE (${cols_list})
  SELECT ${cols_list} FROM $TMP_TABLE
  ON CONFLICT (id) DO UPDATE
    SET $update_clause;
SQL

psql "$DB_URL" -v ON_ERROR_STOP=1 -c "DROP TABLE $TMP_TABLE;"
