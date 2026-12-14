package media

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestCustomArtPackLoader(t *testing.T) {
	dataDir := t.TempDir()
	store, err := NewStore(dataDir)
	if err != nil {
		t.Fatalf("NewStore failed: %v", err)
	}

	packDir := filepath.Join(dataDir, "packs", "my-watercolor")
	if err := os.MkdirAll(filepath.Join(packDir, "birds"), 0o755); err != nil {
		t.Fatal(err)
	}
	manifest := `{
		"id": "my-watercolor",
		"name": "Backyard Watercolors",
		"description": "Hand-painted backyard birds",
		"author": "Test Artist",
		"license": "CC-BY-4.0",
		"fit": "contain",
		"background": "paper",
		"species": {
			"northern-cardinal": "birds/cardinal-custom.svg",
			"escape-attempt": "../../etc/passwd"
		}
	}`
	if err := os.WriteFile(filepath.Join(packDir, "pack.json"), []byte(manifest), 0o644); err != nil {
		t.Fatal(err)
	}
	svg := `<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 100 100"><circle cx="50" cy="50" r="40" fill="red"/></svg>`
	if err := os.WriteFile(filepath.Join(packDir, "birds", "cardinal-custom.svg"), []byte(svg), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(packDir, "birds", "american-crow.svg"), []byte(svg), 0o644); err != nil {
		t.Fatal(err)
	}

	packs := store.ListCustomPacks()
	if len(packs) != 1 || packs[0].ID != "my-watercolor" || packs[0].StyleKey != Style("pack:my-watercolor") {
		t.Fatalf("unexpected packs: %+v", packs)
	}

	// Explicit species mapping lookup
	raw, ctype, st, err := store.GetImageByOrderSized(context.Background(), "northern-cardinal", "Northern Cardinal", "Cardinalis cardinalis", []Style{"pack:my-watercolor"}, 0)
	if err != nil || st != Style("pack:my-watercolor") || ctype != "image/svg+xml" || !strings.Contains(string(raw), "<svg") {
		t.Fatalf("expected custom pack SVG for cardinal, got err=%v st=%q ctype=%q", err, st, ctype)
	}

	// Convention-based filename lookup
	raw2, ctype2, ok2 := store.GetCustomPackImage("my-watercolor", "American Crow", "Corvus brachyrhynchos")
	if !ok2 || ctype2 != "image/svg+xml" || len(raw2) == 0 {
		t.Fatalf("expected convention lookup for American Crow to succeed")
	}

	// Path traversal blocked
	if _, _, ok := store.GetCustomPackImage("my-watercolor", "escape-attempt", ""); ok {
		t.Fatalf("expected path traversal attempt to be blocked")
	}
}
