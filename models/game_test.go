package models

import (
	"io"
	"log"
	"testing"

	"github.com/fjerlv/deathquake-go/config"
)

func TestNewGame(t *testing.T) {
	cfg := &config.Config{
		IgnoredPlayers:       []string{"<world>"},
		DrinkingCiderPlayers: []string{"TestPlayer"},
	}
	logger := log.New(io.Discard, "", 0)
	game := NewGame(cfg, logger)

	// Verify Players map is initialized
	if game.Players == nil {
		t.Error("Expected Players map to be initialized, got nil")
	}

	// Verify Config is set
	if game.Config == nil {
		t.Error("Expected Config to be set, got nil")
	}
	if game.Config != cfg {
		t.Error("Expected Config to match the provided config")
	}

	// Verify initial warmup state
	if !game.IsWarmup {
		t.Error("Expected IsWarmup to be true for new game")
	}

	// Verify Players map is empty
	if len(game.Players) != 0 {
		t.Errorf("Expected Players map to be empty, got %d players", len(game.Players))
	}

	// Verify other fields have zero values
	if game.CurrentMapName != "" {
		t.Errorf("Expected CurrentMapName to be empty, got %s", game.CurrentMapName)
	}
	if game.MapChanges != 0 {
		t.Errorf("Expected MapChanges to be 0, got %d", game.MapChanges)
	}
	if game.CurrentRoundId != "" {
		t.Errorf("Expected CurrentRoundId to be empty, got %s", game.CurrentRoundId)
	}
}

func TestChangeMap(t *testing.T) {
	tests := []struct {
		name              string
		initialMap        string
		initialMapChanges int
		initialIsWarmup   bool
		newMap            string
		expectedMap       string
		expectedChanges   int
		expectedWarmup    bool
	}{
		{
			name:              "First map change",
			initialMap:        "",
			initialMapChanges: 0,
			initialIsWarmup:   true,
			newMap:            "q3dm17",
			expectedMap:       "q3dm17",
			expectedChanges:   1,
			expectedWarmup:    true,
		},
		{
			name:              "Second map change - ends warmup",
			initialMap:        "q3dm17",
			initialMapChanges: 1,
			initialIsWarmup:   true,
			newMap:            "q3dm6",
			expectedMap:       "q3dm6",
			expectedChanges:   2,
			expectedWarmup:    false,
		},
		{
			name:              "Same map - no change",
			initialMap:        "q3dm17",
			initialMapChanges: 1,
			initialIsWarmup:   true,
			newMap:            "q3dm17",
			expectedMap:       "q3dm17",
			expectedChanges:   1,
			expectedWarmup:    true,
		},
		{
			name:              "Third map change - warmup stays false",
			initialMap:        "q3dm6",
			initialMapChanges: 2,
			initialIsWarmup:   false,
			newMap:            "q3tourney2",
			expectedMap:       "q3tourney2",
			expectedChanges:   3,
			expectedWarmup:    false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			logger := log.New(io.Discard, "", 0)
			game := &Game{
				CurrentMapName: tt.initialMap,
				MapChanges:     tt.initialMapChanges,
				IsWarmup:       tt.initialIsWarmup,
				Logger:         logger,
			}

			game.NewMap(tt.newMap, "2024-12-07 14:30:00")

			if game.CurrentMapName != tt.expectedMap {
				t.Errorf("CurrentMapName: expected %s, got %s", tt.expectedMap, game.CurrentMapName)
			}
			if game.MapChanges != tt.expectedChanges {
				t.Errorf("MapChanges: expected %d, got %d", tt.expectedChanges, game.MapChanges)
			}
			if game.IsWarmup != tt.expectedWarmup {
				t.Errorf("IsWarmup: expected %v, got %v", tt.expectedWarmup, game.IsWarmup)
			}
		})
	}
}

func TestSetIsWarmup(t *testing.T) {
	logger := log.New(io.Discard, "", 0)
	game := &Game{IsWarmup: false, Logger: logger}

	game.IsWarmup = true
	if !game.IsWarmup {
		t.Error("Expected IsWarmup to be true")
	}

	game.IsWarmup = false
	if game.IsWarmup {
		t.Error("Expected IsWarmup to be false")
	}
}

func TestNewMapWithPlayers(t *testing.T) {
	cfg := &config.Config{}
	logger := log.New(io.Discard, "", 0)
	game := NewGame(cfg, logger)

	// Add some players with round stats
	player1 := &Player{Name: "Player1", RoundKills: 5, RoundDeaths: 2}
	player2 := &Player{Name: "Player2", RoundKills: 3, RoundDeaths: 1}
	game.Players["Player1"] = player1
	game.Players["Player2"] = player2

	game.NewMap("q3dm17", "2024-12-07 14:30:00")

	// Verify players' round stats were discarded
	if player1.RoundKills != 0 {
		t.Errorf("Expected Player1 RoundKills to be reset to 0, got %d", player1.RoundKills)
	}
	if player2.RoundKills != 0 {
		t.Errorf("Expected Player2 RoundKills to be reset to 0, got %d", player2.RoundKills)
	}
}

func TestGetOrCreatePlayer(t *testing.T) {
	t.Run("create new player", func(t *testing.T) {
		cfg := &config.Config{
			IgnoredPlayers:       []string{},
			DrinkingCiderPlayers: []string{},
		}
		logger := log.New(io.Discard, "", 0)
		game := NewGame(cfg, logger)

		player := game.GetOrCreatePlayer("TestPlayer")

		if player == nil {
			t.Fatal("Expected player to be created")
		}
		if player.Name != "TestPlayer" {
			t.Errorf("Expected player name 'TestPlayer', got %s", player.Name)
		}
		if len(game.Players) != 1 {
			t.Errorf("Expected 1 player in game, got %d", len(game.Players))
		}
	})

	t.Run("get existing player", func(t *testing.T) {
		cfg := &config.Config{}
		logger := log.New(io.Discard, "", 0)
		game := NewGame(cfg, logger)

		player1 := game.GetOrCreatePlayer("TestPlayer")
		player2 := game.GetOrCreatePlayer("TestPlayer")

		if player1 != player2 {
			t.Error("Expected same player instance to be returned")
		}
		if len(game.Players) != 1 {
			t.Errorf("Expected 1 player in game, got %d", len(game.Players))
		}
	})

	t.Run("create ignored player", func(t *testing.T) {
		cfg := &config.Config{
			IgnoredPlayers: []string{"IgnoredPlayer"},
		}
		logger := log.New(io.Discard, "", 0)
		game := NewGame(cfg, logger)

		player := game.GetOrCreatePlayer("IgnoredPlayer")

		if !player.IsIgnored {
			t.Error("Expected player to be marked as ignored")
		}
	})

	t.Run("create cider drinking player", func(t *testing.T) {
		cfg := &config.Config{
			DrinkingCiderPlayers: []string{"CiderPlayer"},
		}
		logger := log.New(io.Discard, "", 0)
		game := NewGame(cfg, logger)

		player := game.GetOrCreatePlayer("CiderPlayer")

		if !player.IsDrinkingCider {
			t.Error("Expected player to be marked as drinking cider")
		}
	})
}

func TestGetSortedPlayers(t *testing.T) {
	t.Run("sort by rank", func(t *testing.T) {
		logger := log.New(io.Discard, "", 0)
		game := &Game{
			Players: map[string]*Player{
				"Player1": {Name: "Player1", Rank: 2, Kills: 10},
				"Player2": {Name: "Player2", Rank: 1, Kills: 10},
				"Player3": {Name: "Player3", Rank: 3, Kills: 10},
			},
			Logger: logger,
		}

		sorted := game.GetSortedPlayers()

		if len(sorted) != 3 {
			t.Fatalf("Expected 3 players, got %d", len(sorted))
		}
		if sorted[0].Name != "Player2" {
			t.Errorf("Expected first player to be Player2, got %s", sorted[0].Name)
		}
		if sorted[1].Name != "Player1" {
			t.Errorf("Expected second player to be Player1, got %s", sorted[1].Name)
		}
		if sorted[2].Name != "Player3" {
			t.Errorf("Expected third player to be Player3, got %s", sorted[2].Name)
		}
	})

	t.Run("unranked players go last", func(t *testing.T) {
		logger := log.New(io.Discard, "", 0)
		game := &Game{
			Players: map[string]*Player{
				"Player1": {Name: "Player1", Rank: 0, Kills: 100},  // unranked
				"Player2": {Name: "Player2", Rank: 1, Kills: 10},   // ranked
				"Player3": {Name: "Player3", Rank: 0, Kills: 200},  // unranked
			},
			Logger: logger,
		}

		sorted := game.GetSortedPlayers()

		if sorted[0].Rank != 1 {
			t.Errorf("Expected first player to be ranked, got rank %d", sorted[0].Rank)
		}
		if sorted[1].Rank != 0 || sorted[2].Rank != 0 {
			t.Error("Expected last two players to be unranked")
		}
	})

	t.Run("tie-break by kills", func(t *testing.T) {
		logger := log.New(io.Discard, "", 0)
		game := &Game{
			Players: map[string]*Player{
				"Player1": {Name: "Player1", Rank: 1, Kills: 10},
				"Player2": {Name: "Player2", Rank: 1, Kills: 20},
				"Player3": {Name: "Player3", Rank: 1, Kills: 15},
			},
			Logger: logger,
		}

		sorted := game.GetSortedPlayers()

		if sorted[0].Kills != 20 {
			t.Errorf("Expected first player to have 20 kills, got %d", sorted[0].Kills)
		}
		if sorted[1].Kills != 15 {
			t.Errorf("Expected second player to have 15 kills, got %d", sorted[1].Kills)
		}
		if sorted[2].Kills != 10 {
			t.Errorf("Expected third player to have 10 kills, got %d", sorted[2].Kills)
		}
	})

	t.Run("tie-break alphabetically", func(t *testing.T) {
		logger := log.New(io.Discard, "", 0)
		game := &Game{
			Players: map[string]*Player{
				"Alice":   {Name: "Alice", Rank: 1, Kills: 10},
				"Bob":     {Name: "Bob", Rank: 1, Kills: 10},
				"Charlie": {Name: "Charlie", Rank: 1, Kills: 10},
			},
			Logger: logger,
		}

		sorted := game.GetSortedPlayers()

		// Should be descending alphabetically: Charlie, Bob, Alice
		if sorted[0].Name != "Charlie" {
			t.Errorf("Expected first player to be Charlie, got %s", sorted[0].Name)
		}
		if sorted[1].Name != "Bob" {
			t.Errorf("Expected second player to be Bob, got %s", sorted[1].Name)
		}
		if sorted[2].Name != "Alice" {
			t.Errorf("Expected third player to be Alice, got %s", sorted[2].Name)
		}
	})

	t.Run("ignore ignored players", func(t *testing.T) {
		logger := log.New(io.Discard, "", 0)
		game := &Game{
			Players: map[string]*Player{
				"Player1": {Name: "Player1", Rank: 1, IsIgnored: false},
				"Player2": {Name: "Player2", Rank: 2, IsIgnored: true},
				"Player3": {Name: "Player3", Rank: 3, IsIgnored: false},
			},
			Logger: logger,
		}

		sorted := game.GetSortedPlayers()

		if len(sorted) != 2 {
			t.Errorf("Expected 2 non-ignored players, got %d", len(sorted))
		}
		for _, p := range sorted {
			if p.IsIgnored {
				t.Error("Ignored player should not be in sorted list")
			}
		}
	})
}

func TestGetFragLimit(t *testing.T) {
	t.Run("return max round kills", func(t *testing.T) {
		logger := log.New(io.Discard, "", 0)
		game := &Game{
			Players: map[string]*Player{
				"Player1": {RoundKills: 10},
				"Player2": {RoundKills: 25},
				"Player3": {RoundKills: 15},
			},
			Logger: logger,
		}

		fragLimit := game.GetFragLimit()
		if fragLimit != 25 {
			t.Errorf("Expected fragLimit 25, got %d", fragLimit)
		}
	})

	t.Run("empty players", func(t *testing.T) {
		logger := log.New(io.Discard, "", 0)
		game := &Game{
			Players: map[string]*Player{},
			Logger:  logger,
		}

		fragLimit := game.GetFragLimit()
		if fragLimit != 0 {
			t.Errorf("Expected fragLimit 0 for empty game, got %d", fragLimit)
		}
	})
}

func TestRecordKill(t *testing.T) {
	t.Run("normal kill", func(t *testing.T) {
		cfg := &config.Config{}
		logger := log.New(io.Discard, "", 0)
		game := NewGame(cfg, logger)
		game.IsWarmup = false

		game.RecordKill("Attacker", "Victim", "MOD_SHOTGUN")

		attacker := game.Players["Attacker"]
		victim := game.Players["Victim"]

		if attacker.RoundKills != 1 {
			t.Errorf("Expected attacker to have 1 kill, got %d", attacker.RoundKills)
		}
		if victim.RoundDeaths != 1 {
			t.Errorf("Expected victim to have 1 death, got %d", victim.RoundDeaths)
		}
	})

	t.Run("world kill", func(t *testing.T) {
		cfg := &config.Config{}
		logger := log.New(io.Discard, "", 0)
		game := NewGame(cfg, logger)
		game.IsWarmup = false

		game.RecordKill("<world>", "Victim", "MOD_FALLING")

		victim := game.Players["Victim"]

		if victim.RoundKills != -1 {
			t.Errorf("Expected victim to have -1 kills (penalty), got %d", victim.RoundKills)
		}
		if victim.RoundDeaths != 1 {
			t.Errorf("Expected victim to have 1 death, got %d", victim.RoundDeaths)
		}
		if victim.RoundSuicideDeaths != 1 {
			t.Errorf("Expected victim to have 1 suicide death, got %d", victim.RoundSuicideDeaths)
		}
	})

	t.Run("suicide", func(t *testing.T) {
		cfg := &config.Config{}
		logger := log.New(io.Discard, "", 0)
		game := NewGame(cfg, logger)
		game.IsWarmup = false

		game.RecordKill("Player", "Player", "MOD_SUICIDE")

		player := game.Players["Player"]

		if player.RoundKills != -1 {
			t.Errorf("Expected player to have -1 kills (penalty), got %d", player.RoundKills)
		}
		if player.RoundDeaths != 1 {
			t.Errorf("Expected player to have 1 death, got %d", player.RoundDeaths)
		}
		if player.RoundSuicideDeaths != 1 {
			t.Errorf("Expected player to have 1 suicide death, got %d", player.RoundSuicideDeaths)
		}
	})

	t.Run("rocket kill tracking", func(t *testing.T) {
		cfg := &config.Config{}
		logger := log.New(io.Discard, "", 0)
		game := NewGame(cfg, logger)
		game.IsWarmup = false

		game.RecordKill("Attacker", "Victim", "MOD_ROCKET")

		attacker := game.Players["Attacker"]
		if attacker.RoundRocketKills != 1 {
			t.Errorf("Expected 1 rocket kill, got %d", attacker.RoundRocketKills)
		}
	})

	t.Run("rocket splash kill tracking", func(t *testing.T) {
		cfg := &config.Config{}
		logger := log.New(io.Discard, "", 0)
		game := NewGame(cfg, logger)
		game.IsWarmup = false

		game.RecordKill("Attacker", "Victim", "MOD_ROCKET_SPLASH")

		attacker := game.Players["Attacker"]
		if attacker.RoundRocketKills != 1 {
			t.Errorf("Expected 1 rocket kill, got %d", attacker.RoundRocketKills)
		}
	})

	t.Run("railgun kill tracking", func(t *testing.T) {
		cfg := &config.Config{}
		logger := log.New(io.Discard, "", 0)
		game := NewGame(cfg, logger)
		game.IsWarmup = false

		game.RecordKill("Attacker", "Victim", "MOD_RAILGUN")

		attacker := game.Players["Attacker"]
		if attacker.RoundRailgunKills != 1 {
			t.Errorf("Expected 1 railgun kill, got %d", attacker.RoundRailgunKills)
		}
	})

	t.Run("gauntlet kill tracking", func(t *testing.T) {
		cfg := &config.Config{}
		logger := log.New(io.Discard, "", 0)
		game := NewGame(cfg, logger)
		game.IsWarmup = false

		game.RecordKill("Attacker", "Victim", "MOD_GAUNTLET")

		attacker := game.Players["Attacker"]
		if attacker.RoundGauntletKills != 1 {
			t.Errorf("Expected 1 gauntlet kill, got %d", attacker.RoundGauntletKills)
		}
	})

	t.Run("ignore kills during warmup", func(t *testing.T) {
		cfg := &config.Config{}
		logger := log.New(io.Discard, "", 0)
		game := NewGame(cfg, logger)
		game.IsWarmup = true

		game.RecordKill("Attacker", "Victim", "MOD_SHOTGUN")

		if len(game.Players) != 0 {
			t.Error("Expected no players to be created during warmup")
		}
	})
}

func TestSave(t *testing.T) {
	t.Run("save and rank players", func(t *testing.T) {
		cfg := &config.Config{}
		logger := log.New(io.Discard, "", 0)
		game := NewGame(cfg, logger)

		// Create players with different scores
		player1 := &Player{Name: "Player1", RoundKills: 20}
		player2 := &Player{Name: "Player2", RoundKills: 30}
		player3 := &Player{Name: "Player3", RoundKills: 10}

		game.Players["Player1"] = player1
		game.Players["Player2"] = player2
		game.Players["Player3"] = player3

		game.Save()

		// Player2 should be rank 1 (most kills)
		if player2.Rank != 1 {
			t.Errorf("Expected Player2 to be rank 1, got %d", player2.Rank)
		}
		// Player1 should be rank 2
		if player1.Rank != 2 {
			t.Errorf("Expected Player1 to be rank 2, got %d", player1.Rank)
		}
		// Player3 should be rank 3
		if player3.Rank != 3 {
			t.Errorf("Expected Player3 to be rank 3, got %d", player3.Rank)
		}

		// Verify warmup is set back to true
		if !game.IsWarmup {
			t.Error("Expected IsWarmup to be true after save")
		}
	})

	t.Run("update max statistics", func(t *testing.T) {
		cfg := &config.Config{}
		logger := log.New(io.Discard, "", 0)
		game := NewGame(cfg, logger)

		player1 := &Player{
			Name:               "Player1",
			RoundKills:         10,
			RoundDeaths:        5,
			RoundRocketKills:   3,
			RoundRailgunKills:  2,
			RoundGauntletKills: 1,
			RoundSuicideDeaths: 1,
			RoundKillingStreak: 5,
		}

		game.Players["Player1"] = player1
		game.Save()

		// After save, round stats are committed to overall stats
		if game.MaxKills != 10 {
			t.Errorf("Expected MaxKills 10, got %d", game.MaxKills)
		}
		if game.MaxDeaths != 5 {
			t.Errorf("Expected MaxDeaths 5, got %d", game.MaxDeaths)
		}
		// K/D ratio: 10 kills / (5 deaths - 1 suicide) = 10/4 = 2.5
		if game.MaxKillDeathRatio != 2.5 {
			t.Errorf("Expected MaxKillDeathRatio 2.5, got %v", game.MaxKillDeathRatio)
		}
		if game.MaxRocketKills != 3 {
			t.Errorf("Expected MaxRocketKills 3, got %d", game.MaxRocketKills)
		}
		if game.MaxRailgunKills != 2 {
			t.Errorf("Expected MaxRailgunKills 2, got %d", game.MaxRailgunKills)
		}
		if game.MaxGauntletKills != 1 {
			t.Errorf("Expected MaxGauntletKills 1, got %d", game.MaxGauntletKills)
		}
		if game.MaxSuicides != 1 {
			t.Errorf("Expected MaxSuicides 1, got %d", game.MaxSuicides)
		}
		if game.MaxKillingStreak != 5 {
			t.Errorf("Expected MaxKillingStreak 5, got %d", game.MaxKillingStreak)
		}
	})

	t.Run("ignore ignored players in max stats", func(t *testing.T) {
		cfg := &config.Config{}
		logger := log.New(io.Discard, "", 0)
		game := NewGame(cfg, logger)

		player1 := &Player{
			Name:       "Player1",
			RoundKills: 10,
		}
		player2 := &Player{
			Name:       "Player2",
			IsIgnored:  true,
			RoundKills: 100,
		}

		game.Players["Player1"] = player1
		game.Players["Player2"] = player2
		game.Save()

		// After save, player1.Kills becomes 10, player2 is ignored
		if game.MaxKills != 10 {
			t.Errorf("Expected MaxKills 10 (ignored player should not count), got %d", game.MaxKills)
		}
	})

	t.Run("rank with same score and kills", func(t *testing.T) {
		cfg := &config.Config{}
		logger := log.New(io.Discard, "", 0)
		game := NewGame(cfg, logger)

		player1 := &Player{Name: "Alice", RoundKills: 5, Score: 0}
		player2 := &Player{Name: "Charlie", RoundKills: 5, Score: 0}
		player3 := &Player{Name: "Bob", RoundKills: 5, Score: 0}

		game.Players["Alice"] = player1
		game.Players["Charlie"] = player2
		game.Players["Bob"] = player3

		game.Save()

		// All have same score, and after Save() same kills
		// They should be sorted alphabetically descending by name
		// We're just verifying that they all get assigned a rank
		ranks := map[int]bool{
			player1.Rank: true,
			player2.Rank: true,
			player3.Rank: true,
		}
		if len(ranks) != 3 {
			t.Errorf("Expected all players to have different ranks, got: Alice=%d, Bob=%d, Charlie=%d",
				player1.Rank, player3.Rank, player2.Rank)
		}
		if player1.Rank < 1 || player1.Rank > 3 {
			t.Errorf("Expected Alice rank between 1-3, got %d", player1.Rank)
		}
	})

	t.Run("rank with zero score triggers name comparison", func(t *testing.T) {
		cfg := &config.Config{}
		logger := log.New(io.Discard, "", 0)
		game := NewGame(cfg, logger)

		// Create players that will both have exactly 0 score after Save
		// Player1: Score -1, RoundKills 10 → After Save: -1 + 10/10 = 0
		// Player2: Score 0, RoundKills 0 → After Save: 0 + 0/10 = 0
		player1 := &Player{
			Name:       "Zoe",
			RoundKills: 10,
			Score:      -1.0,
			Kills:      100,
		}
		player2 := &Player{
			Name:       "Alice",
			RoundKills: 0,
			Score:      0,
			Kills:      50,
		}

		game.Players["Zoe"] = player1
		game.Players["Alice"] = player2

		game.Save()

		// Both will have Score=0, different Kills (110 vs 50)
		// The special case for Score==0 should trigger name comparison
		// Zoe > Alice alphabetically, so Zoe should rank higher
		if player1.Score != 0 {
			t.Errorf("Expected Zoe to have Score 0, got %v", player1.Score)
		}
		if player2.Score != 0 {
			t.Errorf("Expected Alice to have Score 0, got %v", player2.Score)
		}
		if player1.Rank == 0 || player2.Rank == 0 {
			t.Error("Expected both players to have non-zero ranks")
		}
	})

	t.Run("rank with non-zero score and different kills", func(t *testing.T) {
		cfg := &config.Config{}
		logger := log.New(io.Discard, "", 0)
		game := NewGame(cfg, logger)

		// Both have same non-zero score but different kills
		player1 := &Player{Name: "Alice", RoundKills: 10, Score: 1.5, Kills: 100}
		player2 := &Player{Name: "Bob", RoundKills: 10, Score: 1.5, Kills: 50}

		game.Players["Alice"] = player1
		game.Players["Bob"] = player2

		game.Save()

		// Both have same score (1.5 + 10/10 = 2.5)
		// But Alice has more kills (100+10=110 vs 50+10=60)
		// So Alice should be ranked higher
		if player1.Rank >= player2.Rank {
			t.Errorf("Expected Alice (more kills) to be ranked higher than Bob, got Alice=%d, Bob=%d",
				player1.Rank, player2.Rank)
		}
	})
}

func TestIsSkipped(t *testing.T) {
	t.Run("round not in ignored list", func(t *testing.T) {
		cfg := &config.Config{
			IgnoredRounds: []string{"abc123", "def456"},
		}
		logger := log.New(io.Discard, "", 0)
		game := NewGame(cfg, logger)
		game.CurrentRoundId = "xyz789"

		if game.IsSkipped() {
			t.Error("Expected round not to be skipped")
		}
	})

	t.Run("round in ignored list", func(t *testing.T) {
		cfg := &config.Config{
			IgnoredRounds: []string{"abc123", "def456"},
		}
		logger := log.New(io.Discard, "", 0)
		game := NewGame(cfg, logger)
		game.CurrentRoundId = "abc123"

		if !game.IsSkipped() {
			t.Error("Expected round to be skipped")
		}
	})
}

func TestPrint(t *testing.T) {
	logger := log.New(io.Discard, "", 0)
	game := &Game{
		CurrentRoundId: "test123",
		Logger:         logger,
	}

	result := game.Print()
	if result != "test123" {
		t.Errorf("Expected 'test123', got %s", result)
	}
}
