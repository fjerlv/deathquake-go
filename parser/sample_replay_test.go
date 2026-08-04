package parser

import (
	"bufio"
	"bytes"
	"log"
	"os"
	"strings"
	"testing"

	"github.com/fjerlv/deathquake-go/config"
	"github.com/fjerlv/deathquake-go/models"
)

// TestReplaySampleLog feeds a real event's log (samples/f24.txt) through the
// actual parser line-by-line (bypassing file tailing, which isn't needed for
// this check). samples/f24.txt contains several same-map round restarts
// (e.g. q3dm12 around line 22248) that reproduce the "kills stop counting"
// bug this package guards against. If warmup ever gets stuck after the
// tournament is underway, kills silently get dropped and logged only as
// "Ignoring kill during warmup" in debug output - so this asserts that
// message never appears once the second round has started.
func TestReplaySampleLog(t *testing.T) {
	f, err := os.Open("../samples/f24.txt")
	if err != nil {
		t.Fatalf("failed to open sample log: %v", err)
	}
	defer f.Close()

	var logBuf bytes.Buffer
	logger := log.New(&logBuf, "", 0)
	cfg := &config.Config{}
	game := models.NewGame(cfg, logger)
	receiving := false

	totalKillLines := 0
	droppedAfterEventStarted := 0
	eventStarted := false
	scanner := bufio.NewScanner(f)
	buf := make([]byte, 0, 1024*1024)
	scanner.Buffer(buf, 1024*1024)
	for scanner.Scan() {
		line := scanner.Text()
		if strings.Contains(line, "Kill:") {
			totalKillLines++
		}
		before := logBuf.Len()
		_, receiving = ParseLine(line, game, logger, receiving)
		if !eventStarted && !game.IsWarmup {
			// Round 2 has begun for the first time - the very first map is
			// legitimately warmup (per README) and kills dropped before this
			// point are expected. Anything dropped from here on is the bug.
			eventStarted = true
		}
		if eventStarted && strings.Contains(logBuf.String()[before:], "Ignoring kill during warmup") {
			droppedAfterEventStarted++
		}
	}
	if err := scanner.Err(); err != nil {
		t.Fatalf("error scanning sample log: %v", err)
	}

	if game.MapChanges < 15 {
		t.Fatalf("sanity check failed: expected many rounds across this event, only saw MapChanges=%d", game.MapChanges)
	}
	if totalKillLines < 1000 {
		t.Fatalf("sanity check failed: expected thousands of kill lines in this sample, only found %d", totalKillLines)
	}

	if droppedAfterEventStarted > 0 {
		t.Errorf("BUG: %d kills were dropped as 'during warmup' AFTER the event was already underway "+
			"while replaying a real event log (saw %d map/round changes, %d kill lines total) - "+
			"warmup likely got stuck after a same-map restart",
			droppedAfterEventStarted, game.MapChanges, totalKillLines)
	}
}
