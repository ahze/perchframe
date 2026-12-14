package api

import (
	"path/filepath"
	"testing"
	"time"

	"github.com/ahze/perchframe/internal/birdnet"
)

func TestEvaluateAchievements(t *testing.T) {
	dir := t.TempDir()
	s := &Server{framesDir: dir + "/frames"}

	life := []birdnet.SpeciesSummary{
		{CommonName: "American Crow", Count: 40, MaxConfidence: 96, LastSource: "Deck Camera"},
		{CommonName: "Blue Jay", Count: 5, MaxConfidence: 88, LastSource: "Front Door"},
		{CommonName: "Northern Saw-whet Owl", Count: 1, MaxConfidence: 90, LastSource: "Deck Camera"},
		{CommonName: "Northern Cardinal", Count: 3, MaxConfidence: 92, LastSource: "Deck Camera"},
		{CommonName: "Downy Woodpecker", Count: 2, MaxConfidence: 85, LastSource: "Front Door"},
	}
	hourly := make([]int, 24)
	hourly[5] = 4
	hourly[6] = 10
	hourly[7] = 8

	list := s.evaluateAchievements(time.Now(), life, life, nil, hourly, 51, 5)
	byID := make(map[string]Achievement, len(list))
	for _, a := range list {
		byID[a.ID] = a
	}
	for _, want := range []string{
		"first_visitor", "corvid_club", "night_owl", "dawn_chorus", "early_bird",
		"regular_25", "crystal_clear", "woodpecker_watch", "cardinal_royalty", "multi_mic",
	} {
		if !byID[want].Unlocked {
			t.Errorf("expected badge %q to be unlocked, got %+v", want, byID[want])
		}
	}
	if byID["life_25"].Unlocked {
		t.Errorf("expected life_25 to remain locked")
	}

	// Verify persistence: even with empty data on a later call, previously unlocked badges stay unlocked.
	later := s.evaluateAchievements(time.Now(), nil, nil, nil, make([]int, 24), 0, 0)
	for _, a := range later {
		if a.ID == "night_owl" && !a.Unlocked {
			t.Errorf("expected persisted night_owl badge to remain unlocked")
		}
	}
}

func TestAchievementsWholeWordNoFalsePositives(t *testing.T) {
	srv := &Server{
		framesDir: filepath.Join(t.TempDir(), "frames"),
	}
	now := time.Date(2026, 4, 10, 12, 0, 0, 0, time.UTC)
	species := []birdnet.SpeciesSummary{
		{CommonName: "Eastern Meadowlark", Count: 2},
		{CommonName: "Greater Yellowlegs", Count: 1},
		{CommonName: "White-crowned Sparrow", Count: 3},
		{CommonName: "Golden-crowned Kinglet", Count: 2},
		{CommonName: "Common Nighthawk", Count: 1},
	}
	got := srv.evaluateAchievements(now, species, species, nil, make([]int, 24), 9, len(species))
	byID := make(map[string]Achievement, len(got))
	for _, a := range got {
		byID[a.ID] = a
	}
	if byID["night_owl"].Unlocked {
		t.Fatalf("Meadowlark/Yellowlegs must not unlock night_owl: %+v", byID["night_owl"])
	}
	if byID["corvid_club"].Unlocked {
		t.Fatalf("White-crowned Sparrow / Golden-crowned Kinglet must not unlock corvid_club: %+v", byID["corvid_club"])
	}
	if byID["raptor_watch"].Unlocked {
		t.Fatalf("Common Nighthawk must not unlock raptor_watch: %+v", byID["raptor_watch"])
	}
}
