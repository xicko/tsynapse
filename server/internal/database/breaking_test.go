package database_test

import (
	"fmt"
	"io/fs"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"testing"

	"github.com/xicko/tsynapse/server/internal/database"
)

var beforeTheMark = []int64{
	20261222000012, 20261222000014, 20261222000015, 20261222000018, 20261222000021, 20261222000024,
	20261223000017, 20261223000021, 20261223000023,
	20261226000007, 20261226000008, 20261226000013, 20261226000018, 20261226000020, 20261226000021, 20261226000037,
}

var harmless = map[int64]string{
	20261225000019: "the new unique index holds for fewer rows than the one it replaces, and the reference to a phone is only taken away",
	20261226000040: "the check of the provider allows more than before, and an address is only wanted where the version before writes nothing",
	20261226000043: "the check of the kinds of agent events only allows one more, which an older hub reads as text",
	20261226000046: "the check of the kinds of agent events only allows one more, which an older hub reads as text",
	20261226000060: "the check of the kinds of jobs only allows one more, which an older hub does not run, and the reference is in a new table",
	20261226000054: "the check only looks at the three new columns, which the version before leaves empty",
	20261226000061: "the check of what begins a session only allows one more, which the version before treats as a session of the owner",
	20261227000006: "the check of what begins a session only allows one more, which the version before treats as a session of the owner",
	20261227000009: "the check of what starts a run only allows two more, which the version before hands on as they are",
	20261227000022: "the check of what begins a session only allows one more, which the version before treats as a session of the owner",
}

var (
	mark        = regexp.MustCompile(`INSERT INTO BREAKING_MIGRATIONS \(VERSION\) VALUES \((\d+)\)`)
	newTable    = regexp.MustCompile(`CREATE TABLE (?:IF NOT EXISTS )?(\w+)`)
	added       = regexp.MustCompile(`\bADD (?:COLUMN )?`)
	uniqueIndex = regexp.MustCompile(`CREATE UNIQUE INDEX (?:\w+ )?ON (\w+)`)
	reference   = regexp.MustCompile(`REFERENCES (\w+)([^,;]*)`)
	dropped     = regexp.MustCompile(`\bDROP (\w+)`)
	takesAway   = regexp.MustCompile(`\bRENAME\b|\bALTER (COLUMN )?\w+ (SET DATA )?TYPE\b|\bSET NOT NULL\b|\bADD (CONSTRAINT|CHECK|UNIQUE|FOREIGN|EXCLUDE|PRIMARY)\b`)
	spaces      = regexp.MustCompile(`\s+`)
)

func whatBreaks(migration string) string {
	statements := spaces.ReplaceAllString(strings.ToUpper(migration), " ")
	statements, _, _ = strings.Cut(statements, "-- +GOOSE DOWN")
	if found := takesAway.FindString(statements); found != "" {
		return found
	}
	for _, drop := range dropped.FindAllStringSubmatch(statements, -1) {
		if !slices.Contains([]string{"NOT", "CONSTRAINT", "INDEX"}, drop[1]) {
			return drop[0]
		}
	}
	var created []string
	for _, table := range newTable.FindAllStringSubmatch(statements, -1) {
		created = append(created, table[1])
	}
	for statement := range strings.SplitSeq(statements, ";") {
		for _, column := range added.Split(statement, -1)[1:] {
			if strings.Contains(column, "NOT NULL") && !strings.Contains(column, "DEFAULT") && !strings.Contains(column, "GENERATED") {
				return "a new column that must have a value"
			}
		}
		if index := uniqueIndex.FindStringSubmatch(statement); index != nil && !slices.Contains(created, index[1]) {
			return "a unique index on " + index[1]
		}
		for _, target := range reference.FindAllStringSubmatch(statement, -1) {
			if !slices.Contains(created, target[1]) && !strings.Contains(target[2], "ON DELETE") {
				return "a reference that keeps rows of " + target[1]
			}
		}
	}
	return ""
}

func problemOf(version int64, migration string) string {
	marked := mark.FindStringSubmatch(spaces.ReplaceAllString(strings.ToUpper(migration), " "))
	if marked != nil {
		if marked[1] != strconv.FormatInt(version, 10) {
			return "it marks " + marked[1] + " instead of itself"
		}
		return ""
	}
	if found := whatBreaks(migration); found != "" && harmless[version] == "" {
		return fmt.Sprintf("the version before may fail after %q. Mark it with INSERT INTO breaking_migrations (version) VALUES (%d), or give the reason in harmless why it cannot fail", found, version)
	}
	return ""
}

func TestAMigrationThatStopsTheVersionBeforeSaysSo(t *testing.T) {
	t.Parallel()
	migrations, err := database.Migrations()
	if err != nil {
		t.Fatal(err)
	}
	entries, err := fs.ReadDir(migrations, ".")
	if err != nil {
		t.Fatal(err)
	}
	for _, entry := range entries {
		version, err := strconv.ParseInt(strings.SplitN(entry.Name(), "_", 2)[0], 10, 64)
		if err != nil {
			t.Fatal(err)
		}
		content, err := fs.ReadFile(migrations, entry.Name())
		if err != nil {
			t.Fatal(err)
		}
		if problem := problemOf(version, string(content)); problem != "" && !slices.Contains(beforeTheMark, version) {
			t.Errorf("%s: %s", entry.Name(), problem)
		}
	}
}

func TestWhatStopsTheVersionBeforeIsFound(t *testing.T) {
	t.Parallel()
	const version = 29990101000000
	for migration, isFine := range map[string]bool{
		"CREATE TABLE a (id uuid PRIMARY KEY, name text NOT NULL);":                                               true,
		"ALTER TABLE notes ADD COLUMN color text;":                                                                true,
		"ALTER TABLE notes ADD COLUMN color text NOT NULL DEFAULT '', ADD COLUMN size integer;":                   true,
		"CREATE TABLE a (id uuid); CREATE UNIQUE INDEX a_id ON a (id);":                                           true,
		"CREATE TABLE a (note_id uuid REFERENCES notes (id) ON DELETE CASCADE);":                                  true,
		"ALTER TABLE notes\n    ALTER COLUMN title DROP NOT NULL;":                                                true,
		"ALTER TABLE notes ADD COLUMN color text;\n-- +goose Down\nALTER TABLE notes DROP COLUMN color;":          true,
		"ALTER TABLE notes DROP COLUMN title; INSERT INTO breaking_migrations (version) VALUES (29990101000000);": true,
		"ALTER TABLE notes DROP COLUMN title; INSERT INTO breaking_migrations (version) VALUES (29990101000001);": false,
		"DROP INDEX notes_title; ALTER TABLE notes DROP CONSTRAINT short;":                                        true,
		"ALTER TABLE notes DROP title;":                                                                           false,
		"ALTER TABLE notes ADD size integer NOT NULL;":                                                            false,
		"DROP TABLE notes;":                                                            false,
		"ALTER TABLE notes DROP COLUMN title;":                                         false,
		"ALTER TABLE notes\n    RENAME title TO name;":                                 false,
		"ALTER TABLE notes ALTER COLUMN title SET NOT NULL;":                           false,
		"ALTER TABLE notes ALTER title TYPE integer USING 1;":                          false,
		"ALTER TABLE notes ADD COLUMN size integer NOT NULL, ADD COLUMN b text;":       false,
		"ALTER TABLE notes ADD CONSTRAINT short CHECK (length(title) < 9);":            false,
		"CREATE UNIQUE INDEX notes_title ON notes (title);":                            false,
		"CREATE TABLE a (note_id uuid NOT NULL REFERENCES notes (id), other integer);": false,
	} {
		if problem := problemOf(version, "-- +goose Up\n"+migration); (problem == "") != isFine {
			t.Errorf("%s\nproblem = %q", migration, problem)
		}
	}
}
