package api

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"time"

	"github.com/ahze/perchframe/internal/birdnet"
	"github.com/ahze/perchframe/internal/store"
)

var (
	reCorvid     = regexp.MustCompile(`\b(crows?|ravens?|jays?|magpies?)\b`)
	reOwl        = regexp.MustCompile(`\bowls?\b`)
	reRaptor     = regexp.MustCompile(`\b(hawks?|eagles?|falcons?|ospreys?|kestrels?|harriers?)\b`)
	reWoodpecker = regexp.MustCompile(`\b(woodpeckers?|flickers?|sapsuckers?)\b`)
	reRoyalty    = regexp.MustCompile(`\b(cardinals?|bluebirds?|goldfinch(es)?)\b`)
)

// Achievement represents a backyard birding badge and its unlock/progress state.
type Achievement struct {
	ID          string `json:"id"`
	Title       string `json:"title"`
	Description string `json:"description"`
	Icon        string `json:"icon"` // "feather" | "tree" | "sun" | "owl" | "crow" | "hawk" | "spark" | "trophy" | "wave" | "mic"
	Tier        string `json:"tier"` // "bronze" | "silver" | "gold"
	Unlocked    bool   `json:"unlocked"`
	UnlockedAt  string `json:"unlocked_at,omitempty"`
	Detail      string `json:"detail,omitempty"`
	Progress    int    `json:"progress"` // 0..100
}

type savedAchievement struct {
	UnlockedAt string `json:"unlocked_at"`
	Detail     string `json:"detail,omitempty"`
}

func (s *Server) evaluateAchievements(
	now time.Time,
	lifeList []birdnet.SpeciesSummary,
	todaySpecies []birdnet.SpeciesSummary,
	dets []birdnet.Detection,
	hourly []int,
	detectionsToday int,
	speciesToday int,
) []Achievement {
	allNames := make(map[string]birdnet.SpeciesSummary, len(lifeList)+len(todaySpecies))
	for _, sp := range lifeList {
		allNames[strings.ToLower(strings.TrimSpace(sp.CommonName))] = sp
	}
	for _, sp := range todaySpecies {
		k := strings.ToLower(strings.TrimSpace(sp.CommonName))
		if _, ok := allNames[k]; !ok {
			allNames[k] = sp
		}
	}
	lifeCount := len(allNames)

	// Dawn chorus calls (5 AM - 8 AM) & Early Bird (before 6 AM)
	dawnCalls := 0
	for hr := 5; hr <= 7 && hr < len(hourly); hr++ {
		dawnCalls += hourly[hr]
	}
	earlyCalls := 0
	for hr := 4; hr <= 5 && hr < len(hourly); hr++ {
		earlyCalls += hourly[hr]
	}

	// Top single-species count today, max confidence, & active microphones
	topVisitorName := ""
	topVisitorCount := 0
	maxConf := 0
	maxConfName := ""
	micSet := make(map[string]struct{})
	for _, sp := range todaySpecies {
		if sp.Count > topVisitorCount {
			topVisitorCount = sp.Count
			topVisitorName = sp.CommonName
		}
		if sp.MaxConfidence > maxConf {
			maxConf = sp.MaxConfidence
			maxConfName = sp.CommonName
		}
		if src := strings.TrimSpace(sp.LastSource); src != "" {
			micSet[src] = struct{}{}
		}
	}
	for _, d := range dets {
		if d.Confidence > maxConf {
			maxConf = d.Confidence
			maxConfName = d.CommonName
		}
		if src := strings.TrimSpace(d.Source); src != "" {
			micSet[src] = struct{}{}
		}
	}

	// Species group checks across all known yard species (require >=75% confidence or >=2 detections so a single 50% false-positive noise spike doesn't unlock Night Owl / Raptor Watch)
	var corvids []string
	owlName := ""
	raptorName := ""
	woodpeckerName := ""
	royaltyName := ""
	for _, sp := range allNames {
		if sp.MaxConfidence > 0 && sp.MaxConfidence < 75 && sp.Count < 2 {
			continue
		}
		low := strings.ToLower(sp.CommonName)
		if reCorvid.MatchString(low) {
			corvids = append(corvids, sp.CommonName)
		}
		if owlName == "" && reOwl.MatchString(low) {
			owlName = sp.CommonName
		}
		if raptorName == "" && !strings.Contains(low, "nighthawk") && reRaptor.MatchString(low) {
			raptorName = sp.CommonName
		}
		if woodpeckerName == "" && reWoodpecker.MatchString(low) {
			woodpeckerName = sp.CommonName
		}
		if royaltyName == "" && reRoyalty.MatchString(low) {
			royaltyName = sp.CommonName
		}
	}

	pct := func(val, target int) int {
		if target <= 0 || val <= 0 {
			return 0
		}
		if val >= target {
			return 100
		}
		return (val * 100) / target
	}

	type evalBadge struct {
		Achievement
		met bool
	}

	defs := []evalBadge{
		{
			Achievement: Achievement{
				ID:          "first_visitor",
				Title:       "First Visitor",
				Description: "Log your very first backyard bird species",
				Icon:        "feather",
				Tier:        "bronze",
				Progress:    pct(lifeCount, 1),
				Detail:      fmt.Sprintf("%d species", lifeCount),
			},
			met: lifeCount >= 1,
		},
		{
			Achievement: Achievement{
				ID:          "life_10",
				Title:       "Flock of Ten",
				Description: "Reach 10 unique species on your yard life list",
				Icon:        "tree",
				Tier:        "bronze",
				Progress:    pct(lifeCount, 10),
				Detail:      fmt.Sprintf("%d / 10 species", min(lifeCount, 10)),
			},
			met: lifeCount >= 10,
		},
		{
			Achievement: Achievement{
				ID:          "life_25",
				Title:       "Quarter Century",
				Description: "Reach 25 unique species on your yard life list",
				Icon:        "trophy",
				Tier:        "silver",
				Progress:    pct(lifeCount, 25),
				Detail:      fmt.Sprintf("%d / 25 species", min(lifeCount, 25)),
			},
			met: lifeCount >= 25,
		},
		{
			Achievement: Achievement{
				ID:          "life_50",
				Title:       "Backyard Sanctuary",
				Description: "Reach 50 unique species on your yard life list",
				Icon:        "trophy",
				Tier:        "gold",
				Progress:    pct(lifeCount, 50),
				Detail:      fmt.Sprintf("%d / 50 species", min(lifeCount, 50)),
			},
			met: lifeCount >= 50,
		},
		{
			Achievement: Achievement{
				ID:          "day_10",
				Title:       "Full Oak Tree",
				Description: "Hear 10 or more unique species in a single day",
				Icon:        "tree",
				Tier:        "silver",
				Progress:    pct(speciesToday, 10),
				Detail:      fmt.Sprintf("%d species today", speciesToday),
			},
			met: speciesToday >= 10,
		},
		{
			Achievement: Achievement{
				ID:          "day_20",
				Title:       "Biodiversity Boom",
				Description: "Hear 20 or more unique species in a single day",
				Icon:        "tree",
				Tier:        "gold",
				Progress:    pct(speciesToday, 20),
				Detail:      fmt.Sprintf("%d / 20 species today", min(speciesToday, 20)),
			},
			met: speciesToday >= 20,
		},
		{
			Achievement: Achievement{
				ID:          "calls_100",
				Title:       "Century Chorus",
				Description: "Log 100 or more bird calls in a single day",
				Icon:        "wave",
				Tier:        "silver",
				Progress:    pct(detectionsToday, 100),
				Detail:      fmt.Sprintf("%d / 100 calls today", min(detectionsToday, 100)),
			},
			met: detectionsToday >= 100,
		},
		{
			Achievement: Achievement{
				ID:          "calls_250",
				Title:       "Symphony Yard",
				Description: "Log 250 or more bird calls in a single day",
				Icon:        "wave",
				Tier:        "gold",
				Progress:    pct(detectionsToday, 250),
				Detail:      fmt.Sprintf("%d / 250 calls today", min(detectionsToday, 250)),
			},
			met: detectionsToday >= 250,
		},
		{
			Achievement: Achievement{
				ID:          "dawn_chorus",
				Title:       "Dawn Chorus",
				Description: "Log 15+ calls between 5 AM and 8 AM",
				Icon:        "sun",
				Tier:        "bronze",
				Progress:    pct(dawnCalls, 15),
				Detail:      fmt.Sprintf("%d morning calls", dawnCalls),
			},
			met: dawnCalls >= 15,
		},
		{
			Achievement: Achievement{
				ID:          "early_bird",
				Title:       "Early Bird",
				Description: "Log a backyard bird call before 6:00 AM",
				Icon:        "sun",
				Tier:        "bronze",
				Progress:    pct(earlyCalls, 1),
				Detail:      fmt.Sprintf("%d pre-6 AM calls", earlyCalls),
			},
			met: earlyCalls >= 1,
		},
		{
			Achievement: Achievement{
				ID:          "regular_25",
				Title:       "Backyard Regular",
				Description: "One species visits 25 or more times in a day",
				Icon:        "spark",
				Tier:        "silver",
				Progress:    pct(topVisitorCount, 25),
				Detail: func() string {
					if topVisitorName == "" {
						return "0 / 25 visits"
					}
					return fmt.Sprintf("%s · %d×", topVisitorName, topVisitorCount)
				}(),
			},
			met: topVisitorCount >= 25,
		},
		{
			Achievement: Achievement{
				ID:          "corvid_club",
				Title:       "Corvid Club",
				Description: "Detect 2+ corvid species (Crow, Raven, Blue Jay, Magpie)",
				Icon:        "crow",
				Tier:        "bronze",
				Progress:    pct(len(corvids), 2),
				Detail:      fmt.Sprintf("%d / 2 corvids", min(len(corvids), 2)),
			},
			met: len(corvids) >= 2,
		},
		{
			Achievement: Achievement{
				ID:          "woodpecker_watch",
				Title:       "Woodpecker Watch",
				Description: "Detect a Woodpecker, Flicker, or Sapsucker in your yard",
				Icon:        "tree",
				Tier:        "bronze",
				Progress:    pct(boolInt(woodpeckerName != ""), 1),
				Detail:      woodpeckerName,
			},
			met: woodpeckerName != "",
		},
		{
			Achievement: Achievement{
				ID:          "cardinal_royalty",
				Title:       "Backyard Royalty",
				Description: "Spot a Cardinal, Bluebird, or Goldfinch in your yard",
				Icon:        "feather",
				Tier:        "bronze",
				Progress:    pct(boolInt(royaltyName != ""), 1),
				Detail:      royaltyName,
			},
			met: royaltyName != "",
		},
		{
			Achievement: Achievement{
				ID:          "night_owl",
				Title:       "Night Owl",
				Description: "Detect an owl species visiting your yard",
				Icon:        "owl",
				Tier:        "gold",
				Progress:    pct(boolInt(owlName != ""), 1),
				Detail:      owlName,
			},
			met: owlName != "",
		},
		{
			Achievement: Achievement{
				ID:          "raptor_watch",
				Title:       "Raptor Watch",
				Description: "Detect a hawk, eagle, falcon, osprey, or kestrel",
				Icon:        "hawk",
				Tier:        "gold",
				Progress:    pct(boolInt(raptorName != ""), 1),
				Detail:      raptorName,
			},
			met: raptorName != "",
		},
		{
			Achievement: Achievement{
				ID:          "multi_mic",
				Title:       "Stereo Backyard",
				Description: "Log bird calls across 2+ microphones or cameras in one day",
				Icon:        "mic",
				Tier:        "silver",
				Progress:    pct(len(micSet), 2),
				Detail:      fmt.Sprintf("%d active mics", len(micSet)),
			},
			met: len(micSet) >= 2,
		},
		{
			Achievement: Achievement{
				ID:          "crystal_clear",
				Title:       "Crystal Clear",
				Description: "Capture a bird call with 95%+ match confidence",
				Icon:        "wave",
				Tier:        "silver",
				Progress:    pct(maxConf, 95),
				Detail: func() string {
					if maxConfName == "" {
						return "Best: 0%"
					}
					return fmt.Sprintf("%s · %d%%", maxConfName, maxConf)
				}(),
			},
			met: maxConf >= 95,
		},
	}

	diskPath := filepath.Join(filepath.Dir(s.framesDir), "achievements.json")
	s.mu.Lock()
	if !s.achievementsLoaded {
		s.achievementsCache = make(map[string]savedAchievement)
		var loaded map[string]savedAchievement
		res, err := store.ReadJSON(diskPath, &loaded, 0o600)
		if err == nil && (res.Source == store.SourcePrimary || res.Source == store.SourceBackup) {
			s.achievementsCache = loaded
			s.achievementsLoaded = true
		} else if res.Source == store.SourceMissing {
			s.achievementsLoaded = true
		}
		if res.Warning != "" {
			s.storeWarnings = append(s.storeWarnings, res.Warning)
		}
	}
	saved := s.achievementsCache
	if saved == nil {
		saved = make(map[string]savedAchievement)
		s.achievementsCache = saved
	}
	hadExistingFile := len(saved) > 0
	if !hadExistingFile {
		if _, stErr := os.Stat(diskPath); stErr == nil {
			hadExistingFile = true
		}
	}
	dirty := false
	todayLabel := now.Format("Jan 2, 2006")
	out := make([]Achievement, 0, len(defs))
	var newlyUnlocked []Achievement
	for _, d := range defs {
		a := d.Achievement
		if prev, ok := saved[a.ID]; ok {
			a.Unlocked = true
			a.UnlockedAt = prev.UnlockedAt
			a.Progress = 100
			if prev.Detail != "" {
				a.Detail = prev.Detail
			}
		} else if d.met {
			a.Unlocked = true
			a.UnlockedAt = todayLabel
			a.Progress = 100
			saved[a.ID] = savedAchievement{
				UnlockedAt: todayLabel,
				Detail:     a.Detail,
			}
			dirty = true
			if hadExistingFile {
				newlyUnlocked = append(newlyUnlocked, a)
			}
		}
		out = append(out, a)
	}
	if dirty {
		if raw, err := json.MarshalIndent(saved, "", "  "); err == nil {
			_ = store.WriteAtomic(diskPath, raw, 0o600)
		}
	}
	s.mu.Unlock()

	if len(newlyUnlocked) > 0 && s.clients != nil {
		for _, unlocked := range newlyUnlocked {
			s.broadcast("badge_unlocked", unlocked)
		}
	}
	return out
}

func boolInt(b bool) int {
	if b {
		return 1
	}
	return 0
}
