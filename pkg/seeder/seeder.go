package seeder

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"
)

// Seeder holds a persistent database connection and performs
// CSV-based upsert operations against a PostgreSQL database.
type Seeder struct {
	conn        *pgx.Conn
	conflictCol string
}

// New creates a Seeder with a live database connection.
// conflictCol is the column name used in the ON CONFLICT clause (e.g. "id").
func New(ctx context.Context, dbURL, conflictCol string) (*Seeder, error) {
	conn, err := pgx.Connect(ctx, dbURL)
	if err != nil {
		return nil, fmt.Errorf("connecting to database: %w", err)
	}
	return &Seeder{
		conn:        conn,
		conflictCol: conflictCol,
	}, nil
}

// Close releases the database connection.
func (s *Seeder) Close(ctx context.Context) {
	s.conn.Close(ctx)
}

// BatchUpsert reads every .csv file in seedDir (sorted alphabetically),
// derives a table name from each filename, and upserts all rows.
func (s *Seeder) BatchUpsert(ctx context.Context, seedDir string) error {
	st, err := os.Stat(seedDir)
	if err != nil || !st.IsDir() {
		return fmt.Errorf("seeds directory not found: %s", seedDir)
	}
	entries, err := os.ReadDir(seedDir)
	if err != nil {
		return fmt.Errorf("reading seeds directory: %w", err)
	}

	var csvPaths []string
	for _, e := range entries {
		if e.IsDir() {
			continue
		}
		if strings.EqualFold(filepath.Ext(e.Name()), ".csv") {
			csvPaths = append(csvPaths, filepath.Join(seedDir, e.Name()))
		}
	}
	sort.Strings(csvPaths)

	for _, csvPath := range csvPaths {
		tableName := TableNameFromPath(csvPath)
		ts := time.Now().Format("2006-01-02 15:04:05")
		fmt.Printf("[%s] Upserting '%s' to '%s'\n", ts, csvPath, tableName)
		if err := s.UpsertCSV(ctx, csvPath, tableName); err != nil {
			return err
		}
	}
	return nil
}

// UpsertCSV loads a single CSV file into targetTable using a
// temporary table + INSERT ... ON CONFLICT strategy, all within a transaction.
func (s *Seeder) UpsertCSV(ctx context.Context, csvPath, targetTable string) error {
	csvPath = filepath.Clean(csvPath)
	if _, err := os.Stat(csvPath); err != nil {
		return fmt.Errorf("CSV file not found: %w", err)
	}

	cols, err := ReadCSVHeader(csvPath)
	if err != nil {
		return err
	}
	if len(cols) == 0 {
		return fmt.Errorf("CSV header is empty: %s", csvPath)
	}

	colQuoted := make([]string, 0, len(cols))
	for _, c := range cols {
		colQuoted = append(colQuoted, pgx.Identifier{c}.Sanitize())
	}

	updateAssignments := make([]string, 0, len(cols))
	for _, c := range cols {
		if c == s.conflictCol {
			continue
		}
		q := pgx.Identifier{c}.Sanitize()
		updateAssignments = append(updateAssignments, fmt.Sprintf("%s = EXCLUDED.%s", q, q))
	}
	if len(updateAssignments) == 0 {
		return fmt.Errorf("no updatable columns (header only contains %q?): %s", s.conflictCol, csvPath)
	}

	targetSanitized := parseIdent(targetTable).Sanitize()
	conflictSanitized := pgx.Identifier{s.conflictCol}.Sanitize()

	tmpName := fmt.Sprintf("tmp_%s_%d", strings.ReplaceAll(targetTable, ".", "_"), time.Now().UnixNano())
	tmpSanitized := pgx.Identifier{tmpName}.Sanitize()

	tx, err := s.conn.Begin(ctx)
	if err != nil {
		return fmt.Errorf("beginning transaction: %w", err)
	}
	defer tx.Rollback(ctx) //nolint:errcheck // rollback on committed tx is harmless

	createSQL := fmt.Sprintf(
		"CREATE TEMP TABLE %s (LIKE %s INCLUDING ALL) ON COMMIT DROP",
		tmpSanitized, targetSanitized,
	)
	if _, err := tx.Exec(ctx, createSQL); err != nil {
		return fmt.Errorf("creating temp table: %w", err)
	}

	if err := copyCSVIntoTx(ctx, tx, tmpSanitized, csvPath); err != nil {
		return fmt.Errorf("copying CSV data: %w", err)
	}

	colsList := strings.Join(colQuoted, ", ")
	insertSQL := fmt.Sprintf(
		"INSERT INTO %s (%s) SELECT %s FROM %s ON CONFLICT (%s) DO UPDATE SET %s",
		targetSanitized,
		colsList,
		colsList,
		tmpSanitized,
		conflictSanitized,
		strings.Join(updateAssignments, ", "),
	)
	if _, err := tx.Exec(ctx, insertSQL); err != nil {
		return fmt.Errorf("upserting data: %w", err)
	}

	return tx.Commit(ctx)
}

// parseIdent splits a dot-separated name into a pgx.Identifier
// so that "public.users" becomes pgx.Identifier{"public", "users"}.
func parseIdent(name string) pgx.Identifier {
	return pgx.Identifier(strings.Split(name, "."))
}

func copyCSVIntoTx(ctx context.Context, tx pgx.Tx, tableSanitized, csvPath string) error {
	f, err := os.Open(csvPath)
	if err != nil {
		return err
	}
	defer f.Close()

	sql := fmt.Sprintf("COPY %s FROM STDIN WITH (FORMAT csv, HEADER true)", tableSanitized)
	_, err = tx.Conn().PgConn().CopyFrom(ctx, f, sql)
	return err
}
