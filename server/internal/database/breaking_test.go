package database

import (
	"os"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"testing"
)

func TestEveryShapeChangeIsMarkedBreaking(t *testing.T) {
	t.Parallel()
	files, err := filepath.Glob("migrations/*.sql")
	if err != nil || len(files) == 0 {
		t.Fatalf("read migrations: %v", err)
	}
	shapeChange := regexp.MustCompile(`(?i)\b(drop\s+table|drop\s+column|rename\s+(to|column)|alter\s+column\s+\w+\s+(set\s+data\s+)?type)\b`)
	marks := regexp.MustCompile(`\b(2\d{13})\b`)
	var cutoff int64
	marked := map[int64]bool{}
	ups := map[int64]string{}
	for _, file := range files {
		version, err := strconv.ParseInt(strings.SplitN(filepath.Base(file), "_", 2)[0], 10, 64)
		if err != nil {
			t.Fatalf("a migration name has no version: %s", file)
		}
		body, err := os.ReadFile(file)
		if err != nil {
			t.Fatal(err)
		}
		up := upOf(string(body))
		ups[version] = up
		if strings.Contains(strings.ToLower(up), "create table breaking_migrations") {
			cutoff = version
		}
		if idx := strings.Index(strings.ToLower(up), "insert into breaking_migrations"); idx >= 0 {
			for _, found := range marks.FindAllString(up[idx:], -1) {
				if v, err := strconv.ParseInt(found, 10, 64); err == nil {
					marked[v] = true
				}
			}
		}
	}
	if cutoff == 0 {
		t.Fatal("no migration creates breaking_migrations")
	}
	for version, up := range ups {
		if version <= cutoff || !shapeChange.MatchString(withoutComments(up)) {
			continue
		}
		if !marked[version] {
			t.Errorf("migration %d renames, drops or rewrites a table or column but is not marked breaking. Add INSERT INTO breaking_migrations (version) VALUES (%d) in a migration", version, version)
		}
	}
}

func upOf(body string) string {
	_, rest, found := strings.Cut(body, "+goose Up")
	if !found {
		return ""
	}
	if down := strings.Index(rest, "+goose Down"); down >= 0 {
		rest = rest[:down]
	}
	return rest
}

func withoutComments(sql string) string {
	var kept []string
	for line := range strings.SplitSeq(sql, "\n") {
		if trimmed := strings.TrimSpace(line); !strings.HasPrefix(trimmed, "--") {
			kept = append(kept, line)
		}
	}
	return strings.Join(kept, "\n")
}
