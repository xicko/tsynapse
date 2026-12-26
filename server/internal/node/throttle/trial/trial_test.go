package trial

import (
	"bytes"
	"context"
	"log/slog"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"testing"
	"time"
)

const untilGone = "until-gone"

func TestMain(m *testing.M) {
	if len(os.Args) > 2 && os.Args[1] == untilGone {
		for _, err := os.Stat(os.Args[2]); err == nil; _, err = os.Stat(os.Args[2]) {
			time.Sleep(10 * time.Millisecond)
		}
		return
	}
	if len(os.Args) > 1 && os.Args[1] == LoadCommand {
		if err := Load(context.Background(), os.Args[2:]); err != nil {
			os.Exit(1)
		}
		return
	}
	os.Exit(m.Run())
}

func planOf(output *bytes.Buffer, limits ...int) Plan {
	program, _ := os.Executable()
	return Plan{Program: program, Limits: limits, Length: time.Second, InTurns: true, Output: output, Messages: os.Stderr, Logger: slog.New(slog.DiscardHandler)}
}

func rowsOf(printed string) (rows [][]float64) {
	number := regexp.MustCompile(`[0-9.]+`)
	for line := range strings.Lines(printed) {
		if !regexp.MustCompile(`^ +[0-9]+% `).MatchString(line) {
			continue
		}
		var row []float64
		for _, found := range number.FindAllString(line, -1) {
			value, _ := strconv.ParseFloat(found, 64)
			row = append(row, value)
		}
		rows = append(rows, row)
	}
	return rows
}

type watched struct {
	bytes.Buffer
	file string
}

func (w *watched) Write(text []byte) (int, error) {
	written, err := w.Buffer.Write(text)
	if len(rowsOf(w.String())) > 0 {
		_ = os.Remove(w.file)
	}
	return written, err
}

func TestATrialPrintsWhatEachLimitLetThrough(t *testing.T) {
	t.Parallel()
	var printed bytes.Buffer
	if err := Run(t.Context(), planOf(&printed, 20, 0, 20)); err != nil {
		t.Fatal(err)
	}
	rows := rowsOf(printed.String())
	if len(rows) != 3 || !strings.Contains(printed.String(), "approximately") {
		t.Fatalf("printed:\n%s", printed.String())
	}
	if rows[0][1] <= 0 || rows[0][1] > 35 || rows[1][1] > 2 || rows[2][1] <= 0 {
		t.Errorf("printed:\n%s", printed.String())
	}
	if processes := slices.Min([]float64{rows[1][6], rows[2][6]}); processes < 4 {
		t.Errorf("%.0f processes are left of the load", processes)
	}
}

func TestATrialWithACommandLastsAsLongAsTheCommand(t *testing.T) {
	t.Parallel()
	printed := &watched{file: filepath.Join(t.TempDir(), "no row is printed yet")}
	if err := os.WriteFile(printed.file, nil, 0o600); err != nil {
		t.Fatal(err)
	}
	plan := planOf(nil, 90)
	plan.Output = printed
	plan.Command = []string{plan.Program, untilGone, printed.file}
	if err := Run(t.Context(), plan); err != nil {
		t.Fatal(err)
	}
	if rows := rowsOf(printed.String()); len(rows) == 0 || !strings.Contains(printed.String(), "on average over") {
		t.Errorf("printed:\n%s", printed.String())
	}
	plan.Command = []string{plan.Program, LoadCommand, "nothing", "1", "4s"}
	if err := Run(t.Context(), plan); err == nil || !strings.Contains(err.Error(), "the command ended") {
		t.Errorf("a command that fails gave %v", err)
	}
	plan.Command = []string{"no such program"}
	if err := Run(t.Context(), plan); err == nil {
		t.Error("a command that does not exist was started")
	}
}

func TestATrialEndsWhenNobodyWaits(t *testing.T) {
	t.Parallel()
	ctx, stop := context.WithTimeout(t.Context(), 2*time.Second)
	defer stop()
	plan := planOf(&bytes.Buffer{}, 20)
	plan.Length = time.Minute
	began := time.Now()
	if err := Run(ctx, plan); err == nil || time.Since(began) > 30*time.Second {
		t.Errorf("the trial ended after %s with %v", time.Since(began), err)
	}
}
