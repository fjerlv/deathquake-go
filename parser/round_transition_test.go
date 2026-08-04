package parser

import (
	"io"
	"log"
	"testing"

	"github.com/fjerlv/deathquake-go/config"
	"github.com/fjerlv/deathquake-go/models"
)

// Regression test for a bug that caused deathquake-go to silently stop
// counting kills partway through real tournaments. Root cause: warmup was
// only ever exited when a "Server: <mapname>" log line reported a map name
// different from the current one. ioquake3 only emits "Server:" on a fresh
// "map <name>" load - a "map_restart" (or any same-name "map" call, both
// common for rematches/decider rounds in a LAN bracket) prints
// ShutdownGame/VM_Restart/InitGame with NO "Server:" line at all. So after
// the first same-map replay of the night, the game got stuck in
// IsWarmup=true forever and every subsequent kill was dropped in
// Game.RecordKill's warmup early-return - confirmed against
// samples/f24.txt lines 22248-22267, where a q3dm12 rematch reloads with
// zero "Server:" line between the scoreboard and the next round's kills.
//
// Fix: round transitions are now detected via "InitGame:" (emitted on
// every round start, restart included) instead of "Server:", and NewMap no
// longer requires the map name to differ from the previous round.
func TestReproduce_KillsKeepCountingAfterSameMapRestart(t *testing.T) {
	cfg := &config.Config{}
	logger := log.New(io.Discard, "", 0)
	game := models.NewGame(cfg, logger)
	receiving := false

	initGame := func(mapName string) string {
		return "2025-12-05 16:00:00 InitGame: \\dmflags\\0\\fraglimit\\0\\timelimit\\8" +
			"\\g_gametype\\0\\sv_hostname\\Deathquake" +
			"\\version\\ioq3 1.36_GIT_4003a5b-2021-03-17 linux-x86_64 Apr  3 2021" +
			"\\com_gamename\\Quake3Arena\\mapname\\" + mapName + "\\g_needpass\\0"
	}

	feed := func(line string) {
		_, receiving = ParseLine(line, game, logger, receiving)
	}

	// Map #1 load is always warmup.
	feed(initGame("q3dm1"))
	// Map #2 load ends warmup - matches a real tournament's opening rounds.
	feed(initGame("q3dm12"))

	feed("2025-12-05 16:15:10 Kill: 1 2 7: PlayerOne killed PlayerTwo by MOD_ROCKET")
	if got := game.Players["PlayerOne"].RoundKills; got != 1 {
		t.Fatalf("sanity check failed: round 1 kill was not recorded (RoundKills=%d)", got)
	}

	// Round 1 ends -> scoreboard -> Save() -> back into warmup, as designed.
	feed("2025-12-05 16:20:00 score: 15  ping: 20  client: 0 PlayerOne")
	feed("2025-12-05 16:20:00 score: 10  ping: 20  client: 1 PlayerTwo")
	if !game.IsWarmup {
		t.Fatalf("expected IsWarmup=true immediately after Save(), that part is intentional")
	}
	killsAfterRound1 := game.Players["PlayerOne"].Kills

	// Admin replays the SAME map for a decider round ("map_restart").
	feed(initGame("q3dm12"))
	if game.IsWarmup {
		t.Fatalf("BUG: still stuck in warmup after a same-map round restart - kills will be dropped")
	}

	feed("2025-12-05 16:21:00 Kill: 1 2 7: PlayerOne killed PlayerTwo by MOD_ROCKET")
	feed("2025-12-05 16:21:05 Kill: 1 2 7: PlayerOne killed PlayerTwo by MOD_ROCKET")

	gotRoundKills := game.Players["PlayerOne"].RoundKills
	if gotRoundKills != 2 {
		t.Errorf("BUG REPRODUCED: kills stopped counting after a same-map restart. "+
			"expected 2 round kills in round 2, got %d (kills after round 1 were %d)",
			gotRoundKills, killsAfterRound1)
	}
}

func TestParseInitGameMapName(t *testing.T) {
	tests := []struct {
		name string
		line string
		want string
	}{
		{
			name: "simple mapname",
			line: "InitGame: \\dmflags\\0\\fraglimit\\0\\mapname\\q3dm12\\g_needpass\\0",
			want: "q3dm12",
		},
		{
			name: "version cvar contains spaces before mapname",
			line: "InitGame: \\dmflags\\0\\version\\ioq3 1.36_GIT_4003a5b-2021-03-17 linux-x86_64 Apr  3 2021\\com_gamename\\Quake3Arena\\mapname\\q3dm4\\sv_privateClients\\0",
			want: "q3dm4",
		},
		{
			name: "no mapname key",
			line: "InitGame: \\dmflags\\0\\fraglimit\\0",
			want: "",
		},
		{
			name: "mapname is the last key",
			line: "InitGame: \\dmflags\\0\\mapname\\q3tourney2",
			want: "q3tourney2",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := parseInitGameMapName(tt.line); got != tt.want {
				t.Errorf("parseInitGameMapName() = %q, want %q", got, tt.want)
			}
		})
	}
}
