package main

import (
	"context"
	"flag"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/miseyu/postgres-seeder/pkg/seeder"
)

func main() {
	os.Exit(run())
}

func run() int {
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	cfg, dirs := parseFlags()

	s, err := seeder.New(ctx, cfg.DBURL, cfg.ConflictColumn)
	if err != nil {
		fmt.Fprintln(os.Stderr, err.Error())
		return 1
	}
	defer s.Close(ctx)

	if cfg.SingleCSV != "" {
		if err := s.UpsertCSV(ctx, cfg.SingleCSV, cfg.Table); err != nil {
			fmt.Fprintln(os.Stderr, err.Error())
			return 1
		}
		return 0
	}

	for _, dir := range dirs {
		if err := s.BatchUpsert(ctx, dir); err != nil {
			fmt.Fprintln(os.Stderr, err.Error())
			return 1
		}
	}
	fmt.Println("All done!")
	return 0
}

func parseFlags() (seeder.Config, []string) {
	var cfg seeder.Config

	dbURL := flag.String("db-url", "", "PostgreSQL connection URL (optional; if empty, built from DATABASE_* env vars)")
	flag.StringVar(&cfg.SeedDir, "seeds-dir", "", "Directory containing seed CSV files (default: testdata/csv)")
	flag.StringVar(&cfg.SingleCSV, "csv", "", "Upsert a single CSV file (optional)")
	flag.StringVar(&cfg.Table, "table", "", "Target table name for --csv mode (required when --csv is set)")
	flag.StringVar(&cfg.ConflictColumn, "conflict-column", "id", "Column name used for ON CONFLICT clause")
	flag.Parse()

	cfg.DBURL = strings.TrimSpace(*dbURL)
	if cfg.DBURL == "" {
		cfg.DBURL = seeder.BuildDBURLFromEnv()
	}

	if cfg.SingleCSV != "" && strings.TrimSpace(cfg.Table) == "" {
		fmt.Fprintln(os.Stderr, "--table is required when --csv is set")
		os.Exit(2) //nolint:gocritic // intentional hard exit on invalid flags
	}

	dirs := flag.Args()
	if cfg.SeedDir != "" {
		dirs = append([]string{cfg.SeedDir}, dirs...)
	}
	if len(dirs) == 0 && cfg.SingleCSV == "" {
		dirs = []string{filepath.FromSlash("testdata/csv")}
	}

	return cfg, dirs
}
