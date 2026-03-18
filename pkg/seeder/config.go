package seeder

import (
	"fmt"
	"os"
	"strings"
)

// Config holds all the runtime settings for the seeder CLI.
type Config struct {
	SeedDir        string
	DBURL          string
	SingleCSV      string
	Table          string
	ConflictColumn string
}

// BuildDBURLFromEnv constructs a PostgreSQL connection URL from DATABASE_* environment variables.
func BuildDBURLFromEnv() string {
	user := getenvDefault("DATABASE_USER", "postgres")
	pass := getenvDefault("DATABASE_PASSWORD", "password")
	host := getenvDefault("DATABASE_HOST", "localhost")
	port := getenvDefault("DATABASE_PORT", "15432")
	name := getenvDefault("DATABASE_NAME", "postgres")
	ssl := getenvDefault("DATABASE_SSL_MODE", "disable")

	return fmt.Sprintf(
		"postgresql://%s:%s@%s:%s/%s?sslmode=%s",
		urlEscapeUserPass(user),
		urlEscapeUserPass(pass),
		host,
		port,
		name,
		ssl,
	)
}

func getenvDefault(key, def string) string {
	v, ok := os.LookupEnv(key)
	if !ok {
		return def
	}
	v = strings.TrimSpace(v)
	if v == "" {
		return def
	}
	return v
}

// Minimal percent-encoding for the userinfo part of a connection URL.
func urlEscapeUserPass(s string) string {
	r := strings.NewReplacer(":", "%3A", "@", "%40", "/", "%2F", "?", "%3F", "#", "%23")
	return r.Replace(s)
}
