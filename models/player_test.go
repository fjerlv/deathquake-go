package models

import (
	"encoding/json"
	"testing"
)

func TestRecalculateKillDeathRatio(t *testing.T) {
	tests := []struct {
		name            string
		kills           int
		deaths          int
		suicideDeaths   int
		isIgnored       bool
		expectedKDRatio float64
	}{
		{
			name:            "normal k/d calculation",
			kills:           10,
			deaths:          5,
			suicideDeaths:   0,
			isIgnored:       false,
			expectedKDRatio: 2.0,
		},
		{
			name:            "zero deaths",
			kills:           10,
			deaths:          0,
			suicideDeaths:   0,
			isIgnored:       false,
			expectedKDRatio: 10.0,
		},
		{
			name:            "with suicide deaths",
			kills:           10,
			deaths:          8,
			suicideDeaths:   3,
			isIgnored:       false,
			expectedKDRatio: 2.0, // 10 / (8-3)
		},
		{
			name:            "ignored player",
			kills:           10,
			deaths:          5,
			suicideDeaths:   0,
			isIgnored:       true,
			expectedKDRatio: 0.0,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			p := &Player{
				Kills:         tt.kills,
				Deaths:        tt.deaths,
				SuicideDeaths: tt.suicideDeaths,
				IsIgnored:     tt.isIgnored,
			}
			p.RecalculateKillDeathRatio()
			if p.KillDeathRatio != tt.expectedKDRatio {
				t.Errorf("Expected KillDeathRatio %v, got %v", tt.expectedKDRatio, p.KillDeathRatio)
			}
		})
	}
}

func TestIncrementKills(t *testing.T) {
	t.Run("normal player", func(t *testing.T) {
		p := &Player{}
		p.IncrementKills()

		if p.RoundKills != 1 {
			t.Errorf("Expected RoundKills 1, got %d", p.RoundKills)
		}
		if p.RoundCurrentKillingStreak != 1 {
			t.Errorf("Expected RoundCurrentKillingStreak 1, got %d", p.RoundCurrentKillingStreak)
		}
		if p.RoundKillingStreak != 1 {
			t.Errorf("Expected RoundKillingStreak 1, got %d", p.RoundKillingStreak)
		}

		p.IncrementKills()
		if p.RoundKills != 2 {
			t.Errorf("Expected RoundKills 2, got %d", p.RoundKills)
		}
		if p.RoundCurrentKillingStreak != 2 {
			t.Errorf("Expected RoundCurrentKillingStreak 2, got %d", p.RoundCurrentKillingStreak)
		}
		if p.RoundKillingStreak != 2 {
			t.Errorf("Expected RoundKillingStreak 2, got %d", p.RoundKillingStreak)
		}
	})

	t.Run("ignored player", func(t *testing.T) {
		p := &Player{IsIgnored: true}
		p.IncrementKills()

		if p.RoundKills != 0 {
			t.Errorf("Expected RoundKills 0 for ignored player, got %d", p.RoundKills)
		}
	})
}

func TestSubtractKills(t *testing.T) {
	t.Run("normal player", func(t *testing.T) {
		p := &Player{
			RoundKills:                2,
			RoundCurrentKillingStreak: 2,
		}
		p.SubtractKills()

		if p.RoundKills != 1 {
			t.Errorf("Expected RoundKills 1, got %d", p.RoundKills)
		}
		if p.RoundCurrentKillingStreak != 0 {
			t.Errorf("Expected RoundCurrentKillingStreak 0, got %d", p.RoundCurrentKillingStreak)
		}
	})

	t.Run("ignored player", func(t *testing.T) {
		p := &Player{
			IsIgnored:  true,
			RoundKills: 2,
		}
		p.SubtractKills()

		if p.RoundKills != 2 {
			t.Errorf("Expected RoundKills 2 for ignored player, got %d", p.RoundKills)
		}
	})
}

func TestIncrementRocketKills(t *testing.T) {
	t.Run("normal player", func(t *testing.T) {
		p := &Player{}
		p.IncrementRocketKills()

		if p.RoundRocketKills != 1 {
			t.Errorf("Expected RoundRocketKills 1, got %d", p.RoundRocketKills)
		}
	})

	t.Run("ignored player", func(t *testing.T) {
		p := &Player{IsIgnored: true}
		p.IncrementRocketKills()

		if p.RoundRocketKills != 0 {
			t.Errorf("Expected RoundRocketKills 0 for ignored player, got %d", p.RoundRocketKills)
		}
	})
}

func TestIncrementRailgunKills(t *testing.T) {
	t.Run("normal player", func(t *testing.T) {
		p := &Player{}
		p.IncrementRailgunKills()

		if p.RoundRailgunKills != 1 {
			t.Errorf("Expected RoundRailgunKills 1, got %d", p.RoundRailgunKills)
		}
	})

	t.Run("ignored player", func(t *testing.T) {
		p := &Player{IsIgnored: true}
		p.IncrementRailgunKills()

		if p.RoundRailgunKills != 0 {
			t.Errorf("Expected RoundRailgunKills 0 for ignored player, got %d", p.RoundRailgunKills)
		}
	})
}

func TestIncrementGauntletKills(t *testing.T) {
	t.Run("normal player", func(t *testing.T) {
		p := &Player{}
		p.IncrementGauntletKills()

		if p.RoundGauntletKills != 1 {
			t.Errorf("Expected RoundGauntletKills 1, got %d", p.RoundGauntletKills)
		}
	})

	t.Run("ignored player", func(t *testing.T) {
		p := &Player{IsIgnored: true}
		p.IncrementGauntletKills()

		if p.RoundGauntletKills != 0 {
			t.Errorf("Expected RoundGauntletKills 0 for ignored player, got %d", p.RoundGauntletKills)
		}
	})
}

func TestIncrementDeaths(t *testing.T) {
	t.Run("normal player", func(t *testing.T) {
		p := &Player{
			RoundCurrentKillingStreak: 5,
		}
		p.IncrementDeaths()

		if p.RoundDeaths != 1 {
			t.Errorf("Expected RoundDeaths 1, got %d", p.RoundDeaths)
		}
		if p.RoundCurrentKillingStreak != 0 {
			t.Errorf("Expected RoundCurrentKillingStreak 0, got %d", p.RoundCurrentKillingStreak)
		}
	})

	t.Run("ignored player", func(t *testing.T) {
		p := &Player{IsIgnored: true}
		p.IncrementDeaths()

		if p.RoundDeaths != 0 {
			t.Errorf("Expected RoundDeaths 0 for ignored player, got %d", p.RoundDeaths)
		}
	})
}

func TestIncrementSuicideDeaths(t *testing.T) {
	t.Run("normal player", func(t *testing.T) {
		p := &Player{
			RoundCurrentKillingStreak: 5,
		}
		p.IncrementSuicideDeaths()

		if p.RoundSuicideDeaths != 1 {
			t.Errorf("Expected RoundSuicideDeaths 1, got %d", p.RoundSuicideDeaths)
		}
		if p.RoundCurrentKillingStreak != 0 {
			t.Errorf("Expected RoundCurrentKillingStreak 0, got %d", p.RoundCurrentKillingStreak)
		}
	})

	t.Run("ignored player", func(t *testing.T) {
		p := &Player{IsIgnored: true}
		p.IncrementSuicideDeaths()

		if p.RoundSuicideDeaths != 0 {
			t.Errorf("Expected RoundSuicideDeaths 0 for ignored player, got %d", p.RoundSuicideDeaths)
		}
	})
}

func TestSaveRound(t *testing.T) {
	t.Run("normal player", func(t *testing.T) {
		p := &Player{
			Name:                      "TestPlayer",
			Score:                     5.0,
			RoundKills:                10,
			RoundDeaths:               2,
			RoundRocketKills:          3,
			RoundRailgunKills:         2,
			RoundGauntletKills:        1,
			RoundSuicideDeaths:        1,
			RoundKillingStreak:        5,
			RoundCurrentKillingStreak: 3,
			IsDrinkingCider:           false,
		}

		fragLimit := 20
		p.SaveRound(fragLimit)

		// Check score calculation: 5.0 + (10/20) = 5.5
		if p.Score != 5.5 {
			t.Errorf("Expected Score 5.5, got %v", p.Score)
		}

		// Check diff: 10/20 = 0.5
		if p.Diff != 0.5 {
			t.Errorf("Expected Diff 0.5, got %v", p.Diff)
		}

		// Check that Score14 and Diff14 are set
		if p.Score14 == "" {
			t.Error("Expected Score14 to be set")
		}
		if p.Diff14 == "" {
			t.Error("Expected Diff14 to be set")
		}

		// Check that round stats were committed to overall stats
		if p.Kills != 10 {
			t.Errorf("Expected Kills 10, got %d", p.Kills)
		}
		if p.Deaths != 2 {
			t.Errorf("Expected Deaths 2, got %d", p.Deaths)
		}
		if p.RocketKills != 3 {
			t.Errorf("Expected RocketKills 3, got %d", p.RocketKills)
		}
		if p.RailgunKills != 2 {
			t.Errorf("Expected RailgunKills 2, got %d", p.RailgunKills)
		}
		if p.GauntletKills != 1 {
			t.Errorf("Expected GauntletKills 1, got %d", p.GauntletKills)
		}
		if p.SuicideDeaths != 1 {
			t.Errorf("Expected SuicideDeaths 1, got %d", p.SuicideDeaths)
		}
		if p.KillingStreak != 5 {
			t.Errorf("Expected KillingStreak 5, got %d", p.KillingStreak)
		}

		// Check that round stats were reset
		if p.RoundKills != 0 {
			t.Errorf("Expected RoundKills reset to 0, got %d", p.RoundKills)
		}
		if p.RoundDeaths != 0 {
			t.Errorf("Expected RoundDeaths reset to 0, got %d", p.RoundDeaths)
		}
		if p.RoundRocketKills != 0 {
			t.Errorf("Expected RoundRocketKills reset to 0, got %d", p.RoundRocketKills)
		}
		if p.RoundRailgunKills != 0 {
			t.Errorf("Expected RoundRailgunKills reset to 0, got %d", p.RoundRailgunKills)
		}
		if p.RoundGauntletKills != 0 {
			t.Errorf("Expected RoundGauntletKills reset to 0, got %d", p.RoundGauntletKills)
		}
		if p.RoundSuicideDeaths != 0 {
			t.Errorf("Expected RoundSuicideDeaths reset to 0, got %d", p.RoundSuicideDeaths)
		}
	})

	t.Run("ignored player", func(t *testing.T) {
		p := &Player{
			IsIgnored:  true,
			RoundKills: 10,
		}

		fragLimit := 20
		p.SaveRound(fragLimit)

		if p.Score != 0 {
			t.Errorf("Expected Score 0 for ignored player, got %v", p.Score)
		}
	})

	t.Run("cider drinking player", func(t *testing.T) {
		p := &Player{
			Name:            "CiderPlayer",
			IsDrinkingCider: true,
			RoundKills:      10,
		}

		fragLimit := 20
		p.SaveRound(fragLimit)

		// Score should be set (0 + 10/20 = 0.5)
		if p.Score != 0.5 {
			t.Errorf("Expected Score 0.5, got %v", p.Score)
		}

		// Score14 should contain "cider"
		if p.Score14 == "" {
			t.Error("Expected Score14 to be set for cider player")
		}
	})
}

func TestDiscardRound(t *testing.T) {
	t.Run("normal player", func(t *testing.T) {
		p := &Player{
			RoundKills:         10,
			RoundDeaths:        2,
			RoundRocketKills:   3,
			RoundRailgunKills:  2,
			RoundGauntletKills: 1,
			RoundSuicideDeaths: 1,
			RoundKillingStreak: 5,
		}

		p.DiscardRound()

		// All round stats should be reset
		if p.RoundKills != 0 {
			t.Errorf("Expected RoundKills 0, got %d", p.RoundKills)
		}
		if p.RoundDeaths != 0 {
			t.Errorf("Expected RoundDeaths 0, got %d", p.RoundDeaths)
		}
		if p.RoundRocketKills != 0 {
			t.Errorf("Expected RoundRocketKills 0, got %d", p.RoundRocketKills)
		}
		if p.RoundRailgunKills != 0 {
			t.Errorf("Expected RoundRailgunKills 0, got %d", p.RoundRailgunKills)
		}
		if p.RoundGauntletKills != 0 {
			t.Errorf("Expected RoundGauntletKills 0, got %d", p.RoundGauntletKills)
		}
		if p.RoundSuicideDeaths != 0 {
			t.Errorf("Expected RoundSuicideDeaths 0, got %d", p.RoundSuicideDeaths)
		}
		if p.RoundKillingStreak != 0 {
			t.Errorf("Expected RoundKillingStreak 0, got %d", p.RoundKillingStreak)
		}
	})

	t.Run("ignored player", func(t *testing.T) {
		p := &Player{
			IsIgnored:  true,
			RoundKills: 10,
		}

		p.DiscardRound()

		if p.RoundKills != 10 {
			t.Errorf("Expected RoundKills unchanged for ignored player, got %d", p.RoundKills)
		}
	})
}

func TestSetDrinkingCider(t *testing.T) {
	p := &Player{}

	p.SetDrinkingCider(true)
	if !p.IsDrinkingCider {
		t.Error("Expected IsDrinkingCider to be true")
	}

	p.SetDrinkingCider(false)
	if p.IsDrinkingCider {
		t.Error("Expected IsDrinkingCider to be false")
	}
}

func TestSetIsIgnored(t *testing.T) {
	p := &Player{}

	p.SetIsIgnored(true)
	if !p.IsIgnored {
		t.Error("Expected IsIgnored to be true")
	}

	p.SetIsIgnored(false)
	if p.IsIgnored {
		t.Error("Expected IsIgnored to be false")
	}
}

func TestSetRank(t *testing.T) {
	t.Run("normal player", func(t *testing.T) {
		p := &Player{Rank: 1}

		p.SetRank(2)
		if p.Rank != 2 {
			t.Errorf("Expected Rank 2, got %d", p.Rank)
		}
		if p.PrevRank != 1 {
			t.Errorf("Expected PrevRank 1, got %d", p.PrevRank)
		}

		p.SetRank(3)
		if p.Rank != 3 {
			t.Errorf("Expected Rank 3, got %d", p.Rank)
		}
		if p.PrevRank != 2 {
			t.Errorf("Expected PrevRank 2, got %d", p.PrevRank)
		}
	})

	t.Run("ignored player", func(t *testing.T) {
		p := &Player{IsIgnored: true, Rank: 1}

		p.SetRank(2)
		if p.Rank != 1 {
			t.Errorf("Expected Rank unchanged for ignored player, got %d", p.Rank)
		}
	})
}

func TestToJson(t *testing.T) {
	t.Run("normal player", func(t *testing.T) {
		p := &Player{
			Name:  "TestPlayer",
			Rank:  1,
			Score: 10.5,
			Kills: 20,
		}

		jsonStr := p.ToJson()
		if jsonStr == "" {
			t.Error("Expected non-empty JSON string")
		}

		// Verify it's valid JSON by unmarshaling
		var decoded Player
		err := json.Unmarshal([]byte(jsonStr), &decoded)
		if err != nil {
			t.Errorf("Failed to unmarshal JSON: %v", err)
		}

		if decoded.Name != "TestPlayer" {
			t.Errorf("Expected Name 'TestPlayer', got %s", decoded.Name)
		}
		if decoded.Rank != 1 {
			t.Errorf("Expected Rank 1, got %d", decoded.Rank)
		}
		if decoded.Score != 10.5 {
			t.Errorf("Expected Score 10.5, got %v", decoded.Score)
		}
		if decoded.Kills != 20 {
			t.Errorf("Expected Kills 20, got %d", decoded.Kills)
		}
	})
}

func TestCalculateScore14(t *testing.T) {
	tests := []struct {
		name          string
		score         float64
		drinkingCider bool
		expected      string
	}{
		// Cider mode tests
		{
			name:          "cider mode: zero score",
			score:         0.0,
			drinkingCider: true,
			expected:      "0.00 cider",
		},
		{
			name:          "cider mode: small positive score",
			score:         0.5,
			drinkingCider: true,
			expected:      "0.33 cider",
		},
		{
			name:          "cider mode: at 1 cider boundary",
			score:         1.515,
			drinkingCider: true,
			expected:      "1.00 cider",
		},
		{
			name:          "cider mode: just over 1 cider (plural)",
			score:         1.53,
			drinkingCider: true,
			expected:      "1.01 ciders",
		},
		{
			name:          "cider mode: medium score",
			score:         5.0,
			drinkingCider: true,
			expected:      "3.30 ciders",
		},
		{
			name:          "cider mode: high score",
			score:         17.0,
			drinkingCider: true,
			expected:      "11.22 ciders",
		},
		{
			name:          "cider mode: negative score",
			score:         -1.0,
			drinkingCider: true,
			expected:      "-0.66 cider",
		},
		{
			name:          "cider mode: fractional score",
			score:         3.75,
			drinkingCider: true,
			expected:      "2.48 ciders",
		},

		// Beer mode tests - Zero and empty results
		{
			name:          "beer mode: zero score",
			score:         0.0,
			drinkingCider: false,
			expected:      "",
		},
		{
			name:          "beer mode: very small score rounds to 0",
			score:         0.035,
			drinkingCider: false,
			expected:      "",
		},

		// Beer mode tests - Only sips (score < 1)
		{
			name:          "beer mode: exactly 1 sip",
			score:         1.0 / 14.0,
			drinkingCider: false,
			expected:      "1 sip",
		},
		{
			name:          "beer mode: 2 sips",
			score:         2.0 / 14.0,
			drinkingCider: false,
			expected:      "2 sips",
		},
		{
			name:          "beer mode: 7 sips",
			score:         0.5,
			drinkingCider: false,
			expected:      "7 sips",
		},
		{
			name:          "beer mode: 13 sips",
			score:         13.0 / 14.0,
			drinkingCider: false,
			expected:      "13 sips",
		},

		// Beer mode tests - Exactly 14 sips should round to 1 beer
		{
			name:          "beer mode: 14 sips rounds to 1 beer",
			score:         0.9999,
			drinkingCider: false,
			expected:      "1 beer",
		},

		// Beer mode tests - Only beers (whole numbers)
		{
			name:          "beer mode: exactly 1 beer",
			score:         1.0,
			drinkingCider: false,
			expected:      "1 beer",
		},
		{
			name:          "beer mode: exactly 2 beers",
			score:         2.0,
			drinkingCider: false,
			expected:      "2 beers",
		},
		{
			name:          "beer mode: exactly 10 beers",
			score:         10.0,
			drinkingCider: false,
			expected:      "10 beers",
		},
		{
			name:          "beer mode: exactly 17 beers",
			score:         17.0,
			drinkingCider: false,
			expected:      "17 beers",
		},

		// Beer mode tests - Beers and sips combinations
		{
			name:          "beer mode: 1 beer & 1 sip",
			score:         1.0 + 1.0/14.0,
			drinkingCider: false,
			expected:      "1 beer & 1 sip",
		},
		{
			name:          "beer mode: 1 beer & 2 sips",
			score:         1.0 + 2.0/14.0,
			drinkingCider: false,
			expected:      "1 beer & 2 sips",
		},
		{
			name:          "beer mode: 1 beer & 7 sips",
			score:         1.5,
			drinkingCider: false,
			expected:      "1 beer & 7 sips",
		},
		{
			name:          "beer mode: 2 beers & 1 sip",
			score:         2.0 + 1.0/14.0,
			drinkingCider: false,
			expected:      "2 beers & 1 sip",
		},
		{
			name:          "beer mode: 2 beers & 7 sips",
			score:         2.5,
			drinkingCider: false,
			expected:      "2 beers & 7 sips",
		},
		{
			name:          "beer mode: 5 beers & 3 sips",
			score:         5.0 + 3.0/14.0,
			drinkingCider: false,
			expected:      "5 beers & 3 sips",
		},
		{
			name:          "beer mode: 10 beers & 10 sips",
			score:         10.0 + 10.0/14.0,
			drinkingCider: false,
			expected:      "10 beers & 10 sips",
		},

		// Beer mode tests - Edge case where sips round to 14
		{
			name:          "beer mode: 1 beer & 13.5 sips rounds to 13 sips",
			score:         1.0 + 13.5/14.0,
			drinkingCider: false,
			expected:      "1 beer & 13 sips",
		},
		{
			name:          "beer mode: 5 beers & rounds to 14 sips",
			score:         5.9999,
			drinkingCider: false,
			expected:      "6 beers",
		},

		// Beer mode tests - Negative scores
		{
			name:          "beer mode: -1 score",
			score:         -1.0,
			drinkingCider: false,
			expected:      "",
		},
		{
			name:          "beer mode: -0.5 score",
			score:         -0.5,
			drinkingCider: false,
			expected:      "",
		},

		// Beer mode tests - Various fractional beers
		{
			name:          "beer mode: 0.25 beers (3-4 sips)",
			score:         0.25,
			drinkingCider: false,
			expected:      "4 sips",
		},
		{
			name:          "beer mode: 0.75 beers (10-11 sips)",
			score:         0.75,
			drinkingCider: false,
			expected:      "11 sips",
		},
		{
			name:          "beer mode: 3.14159 beers",
			score:         3.14159,
			drinkingCider: false,
			expected:      "3 beers & 2 sips",
		},
		{
			name:          "beer mode: 8.9 beers",
			score:         8.9,
			drinkingCider: false,
			expected:      "8 beers & 13 sips",
		},
		{
			name:          "beer mode: 16.5 beers",
			score:         16.5,
			drinkingCider: false,
			expected:      "16 beers & 7 sips",
		},
		{
			name:          "beer mode: 16.99 beers rounds to 17",
			score:         16.99,
			drinkingCider: false,
			expected:      "17 beers",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := calculateScore14(tt.score, tt.drinkingCider)
			if result != tt.expected {
				t.Errorf("calculateScore14(%v, %v) = %q, want %q",
					tt.score, tt.drinkingCider, result, tt.expected)
			}
		})
	}
}
