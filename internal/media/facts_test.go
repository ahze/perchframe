package media

import (
	"context"
	"testing"
)

func TestGetSpeciesFactsEmbedded(t *testing.T) {
	store, err := NewStore(t.TempDir())
	if err != nil {
		t.Fatalf("NewStore failed: %v", err)
	}

	f := store.GetSpeciesFacts(context.Background(), "Northern Cardinal", "Cardinalis cardinalis")
	if f.Source != "field_guide" {
		t.Fatalf("expected source=field_guide, got %q", f.Source)
	}
	if f.Habitat == "" || f.Diet == "" || f.Song == "" || f.EBird == "" {
		t.Fatalf("expected populated field guide facts for Northern Cardinal, got %+v", f)
	}

	// Scientific-name fallback lookup
	fSci := store.GetSpeciesFacts(context.Background(), "", "Corvus brachyrhynchos")
	if fSci.Source != "field_guide" || fSci.Name != "American Crow" {
		t.Fatalf("expected American Crow by scientific name, got %+v", fSci)
	}
}
