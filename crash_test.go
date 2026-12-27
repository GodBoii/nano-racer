package racer

import (
	"os"
	"strings"
	"sync/atomic"
	"testing"
	"time"
)

func TestRunKeepsOtherLanesAfterAPanic(t *testing.T) {
	failed, healthy := 0, 0
	results := New().Laps(5).
		Lane("broken", func() {
			failed++
			if failed == 2 {
				panic("second lap")
			}
		}).
		Lane("fine", func() { healthy++ }).
		Run()
	if failed != 2 || healthy != 5 {
		t.Fatalf("ran %d broken and %d healthy laps, want 2 and 5", failed, healthy)
	}
	if len(results) != 2 || results[0] != (Result{Name: "broken", Crashed: true}) ||
		results[1].Name != "fine" || results[1].Crashed {
		t.Fatalf("unexpected results: %+v", results)
	}
}

func TestCrashedLaneDoesNotKeepBarsRunning(t *testing.T) {
	race := New().Laps(3).Lane("broken", nil).Lane("fine", nil)
	counts := make([]atomic.Int64, 2)
	counts[0].Store(crashedProgress)
	var stillRunning bool
	output := captureOutput(t, func() { stillRunning = race.drawBars(counts) })
	if !stillRunning || !strings.Contains(output, "broken crashed\x1b[K") {
		t.Fatalf("expected one running and one crashed lane, got running=%t: %q", stillRunning, output)
	}
	counts[1].Store(3)
	captureOutput(t, func() { stillRunning = race.drawBars(counts) })
	if stillRunning {
		t.Fatal("bars still running after the healthy lane finished")
	}
}

func TestPrintRanksOnlyFinishers(t *testing.T) {
	broken := Result{Name: "broken", Crashed: true}
	slow := Result{Name: "slow", Total: 2 * time.Second}
	fast := Result{Name: "fast", Total: time.Second}
	output := captureOutput(t, func() { Print([]Result{broken, slow, fast}) })
	lines := strings.Split(strings.TrimSpace(output), "\n")
	if len(lines) != 3 || !strings.HasPrefix(lines[0], "1. fast") || !strings.Contains(lines[0], "fastest") ||
		!strings.HasPrefix(lines[1], "2. slow") || !strings.Contains(lines[1], "slowest") ||
		strings.Join(strings.Fields(lines[2]), " ") != "broken crashed" {
		t.Fatalf("unexpected mixed results:\n%s", output)
	}
	output = captureOutput(t, func() { Print([]Result{broken}) })
	if strings.Join(strings.Fields(output), " ") != "broken crashed" {
		t.Fatalf("unexpected all-crashed output: %q", output)
	}
}

func captureOutput(t *testing.T, print func()) string {
	t.Helper()
	file, err := os.CreateTemp(t.TempDir(), "stdout")
	if err != nil {
		t.Fatal(err)
	}
	defer file.Close()
	original := os.Stdout
	os.Stdout = file
	defer func() { os.Stdout = original }()
	print()
	output, err := os.ReadFile(file.Name())
	if err != nil {
		t.Fatal(err)
	}
	return string(output)
}
