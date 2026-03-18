package seeder

import (
	"encoding/csv"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"regexp"
	"strings"
)

var numPrefixRE = regexp.MustCompile(`^[0-9]+_`)

// TableNameFromPath derives a table name from a CSV filename by stripping
// the extension and any leading numeric prefix (e.g. "001_users.csv" -> "users").
func TableNameFromPath(csvPath string) string {
	base := strings.TrimSuffix(filepath.Base(csvPath), filepath.Ext(csvPath))
	return numPrefixRE.ReplaceAllString(base, "")
}

// ReadCSVHeader returns the column names from the first row of a CSV file.
func ReadCSVHeader(path string) ([]string, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer f.Close()

	r := csv.NewReader(f)
	header, err := r.Read()
	if err != nil {
		if errors.Is(err, io.EOF) {
			return nil, fmt.Errorf("empty CSV file: %s", path)
		}
		return nil, err
	}

	out := make([]string, 0, len(header))
	for _, h := range header {
		h = strings.TrimSpace(h)
		if h == "" {
			return nil, fmt.Errorf("empty column name in CSV header: %s", path)
		}
		out = append(out, h)
	}
	return out, nil
}
