package media

import (
	"bytes"
	"encoding/json"
	"image"
	"image/color"
	"image/png"
	"testing"
)

func TestNormalizeStyleAndOrder(t *testing.T) {
	if got := NormalizeStyle("paperplume"); got != StylePaperBIRB {
		t.Fatalf("expected paperbirb, got %q", got)
	}
	order := ParseOrder("paperplume,illustrated,photo,paperbirb", StylePhoto)
	if len(order) != 3 || order[0] != StylePaperBIRB || order[1] != StyleIllustrated || order[2] != StylePhoto {
		t.Fatalf("unexpected order: %v", order)
	}
}

func TestDownscaleJPEG(t *testing.T) {
	src := image.NewNRGBA(image.Rect(0, 0, 1600, 1200))
	for y := 0; y < 1200; y += 10 {
		for x := 0; x < 1600; x += 10 {
			src.SetNRGBA(x, y, color.NRGBA{R: 180, G: 60, B: 40, A: 200})
		}
	}
	var pngBuf bytes.Buffer
	if err := png.Encode(&pngBuf, src); err != nil {
		t.Fatal(err)
	}
	out, err := downscaleJPEG(pngBuf.Bytes(), 480, 82)
	if err != nil {
		t.Fatalf("downscaleJPEG failed: %v", err)
	}
	cfg, format, err := image.DecodeConfig(bytes.NewReader(out))
	if err != nil {
		t.Fatalf("decode resized jpeg: %v", err)
	}
	if format != "jpeg" || cfg.Width != 480 || cfg.Height != 360 {
		t.Fatalf("expected 480x360 jpeg, got %s %dx%d", format, cfg.Width, cfg.Height)
	}
}

func TestProjectPaperCatalogV1AndV2(t *testing.T) {
	v1JSON := `{
		"canonical_anchors": {"feet": [265, 416]},
		"species": [
			{
				"slug": "northern-cardinal",
				"common_name": "Northern Cardinal",
				"scientific_name": "Cardinalis cardinalis",
				"archetype": "crested",
				"relative_scale": 0.62,
				"anchors": {"crown": [256, 138], "feet": [265, 416]},
				"file": "birds/northern-cardinal.svg"
			}
		],
		"props": [
			{
				"slug": "branch-twig",
				"name": "Leafy Perch Branch",
				"layer": "back",
				"category": "natural",
				"anchor": "feet",
				"contexts": ["portrait"],
				"file": "props/branch-twig.svg"
			}
		]
	}`

	var rawV1 rawPaperCatalog
	if err := json.Unmarshal([]byte(v1JSON), &rawV1); err != nil {
		t.Fatalf("unmarshal v1: %v", err)
	}
	catV1, _, _ := projectPaperCatalog(rawV1, "https://paperbirb.perchframe.org/")
	if catV1.SchemaVersion != 0 {
		t.Fatalf("expected schema_version 0 for v1, got %d", catV1.SchemaVersion)
	}
	if catV1.SpeciesArchetypes["northern cardinal"] != "crested" {
		t.Fatalf("expected archetype crested, got %q", catV1.SpeciesArchetypes["northern cardinal"])
	}
	if len(catV1.SpeciesZones) != 0 {
		t.Fatalf("expected empty species_zones for v1, got %v", catV1.SpeciesZones)
	}
	if catV1.Props[0].Triggers == nil {
		t.Fatalf("expected non-nil triggers slice when omitted in catalog")
	}

	v2JSON := `{
		"schema_version": 2,
		"canonical_anchors": {"feet": [265, 416]},
		"species": [
			{
				"slug": "emperor-penguin",
				"common_name": "Emperor Penguin",
				"scientific_name": "Aptenodytes forsteri",
				"archetype": "penguin",
				"relative_scale": 0.95,
				"zones": ["shore", "ground"],
				"biomes": ["polar", "coastal"],
				"activity": "diurnal",
				"regions": ["polar"],
				"anchors": {"feet": [256, 468]},
				"file": "birds/emperor-penguin.svg"
			},
			{
				"slug": "new-zealand-pigeon",
				"common_name": "New Zealand Pigeon",
				"maori_name": "Kererū",
				"scientific_name": "Hemiphaga novaeseelandiae",
				"archetype": "pigeon",
				"relative_scale": 0.78,
				"zones": ["canopy", "ground"],
				"biomes": ["forest", "bush"],
				"activity": "diurnal",
				"regions": ["nz"],
				"anchors": {"feet": [262, 420]},
				"file": "birds/new-zealand-pigeon.svg"
			}
		],
		"props": [
			{
				"slug": "scene-ice-floe",
				"name": "Polar Ice Floe",
				"layer": "back",
				"category": "scene",
				"anchor": "none",
				"contexts": ["shadowbox"],
				"triggers": ["natural"],
				"zones": ["shore", "ground", "water"],
				"biomes": ["polar"],
				"regions": ["polar"],
				"surface_y": 0.56,
				"file": "props/scene-ice-floe.svg"
			}
		]
	}`

	var rawV2 rawPaperCatalog
	if err := json.Unmarshal([]byte(v2JSON), &rawV2); err != nil {
		t.Fatalf("unmarshal v2: %v", err)
	}
	catV2, _, propURLs := projectPaperCatalog(rawV2, "https://paperbirb.perchframe.org/")
	if catV2.SchemaVersion != 2 {
		t.Fatalf("expected schema_version 2, got %d", catV2.SchemaVersion)
	}
	if got := catV2.SpeciesZones["emperor penguin"]; len(got) != 2 || got[0] != "shore" || got[1] != "ground" {
		t.Fatalf("unexpected zones: %v", got)
	}
	if got := catV2.SpeciesBiomes["aptenodytes forsteri"]; len(got) != 2 || got[0] != "polar" {
		t.Fatalf("unexpected scientific name biomes: %v", got)
	}
	if catV2.SpeciesActivity["emperor penguin"] != "diurnal" {
		t.Fatalf("unexpected activity: %q", catV2.SpeciesActivity["emperor penguin"])
	}
	if got := catV2.SpeciesRegions["kererū"]; len(got) != 1 || got[0] != "nz" {
		t.Fatalf("expected maori key regions [nz], got %v", got)
	}
	if catV2.SpeciesMaoriNames["new zealand pigeon"] != "Kererū" {
		t.Fatalf("unexpected maori name: %q", catV2.SpeciesMaoriNames["new zealand pigeon"])
	}
	if catV2.SpeciesAnchors["emperor penguin"]["feet"] != [2]int{256, 468} {
		t.Fatalf("unexpected feet anchor: %v", catV2.SpeciesAnchors["emperor penguin"]["feet"])
	}
	if len(catV2.Props) != 1 || catV2.Props[0].Category != "scene" || catV2.Props[0].SurfaceY != 0.56 {
		t.Fatalf("unexpected scene prop: %+v", catV2.Props[0])
	}
	if propURLs["scene-ice-floe"] != "https://paperbirb.perchframe.org/props/scene-ice-floe.svg" {
		t.Fatalf("unexpected prop url: %q", propURLs["scene-ice-floe"])
	}
}
