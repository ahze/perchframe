package store

import (
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

type sampleConfig struct {
	Title     string `json:"title"`
	RotateSec int    `json:"rotate_sec"`
}

func TestWriteAtomicAndTornWriteRecovery(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "settings.json")

	v1, _ := json.MarshalIndent(sampleConfig{Title: "First Yard", RotateSec: 30}, "", "  ")
	if err := WriteAtomic(path, v1, 0o600); err != nil {
		t.Fatalf("first WriteAtomic: %v", err)
	}

	v2, _ := json.MarshalIndent(sampleConfig{Title: "Second Yard", RotateSec: 45}, "", "  ")
	if err := WriteAtomic(path, v2, 0o600); err != nil {
		t.Fatalf("second WriteAtomic: %v", err)
	}

	// .bak should hold v1 right after second write.
	var bakCfg sampleConfig
	bakRaw, err := os.ReadFile(path + ".bak")
	if err != nil {
		t.Fatalf("expected .bak file: %v", err)
	}
	if err := json.Unmarshal(bakRaw, &bakCfg); err != nil || bakCfg.Title != "First Yard" {
		t.Fatalf("unexpected .bak content: %+v (err=%v)", bakCfg, err)
	}

	// Third write updates .bak to v2 ("Second Yard").
	v3, _ := json.MarshalIndent(sampleConfig{Title: "Third Yard", RotateSec: 60}, "", "  ")
	if err := WriteAtomic(path, v3, 0o600); err != nil {
		t.Fatalf("third WriteAtomic: %v", err)
	}

	for _, tc := range []struct {
		name     string
		truncate func(raw []byte) []byte
	}{
		{name: "zero_bytes", truncate: func([]byte) []byte { return nil }},
		{name: "one_byte", truncate: func(raw []byte) []byte { return raw[:1] }},
		{name: "half_length", truncate: func(raw []byte) []byte { return raw[:len(raw)/2] }},
	} {
		t.Run(tc.name, func(t *testing.T) {
			// Reset primary to v3 and .bak to v2 before tearing primary.
			_ = os.WriteFile(path+".bak", v2, 0o600)
			_ = os.WriteFile(path, tc.truncate(v3), 0o600)

			var got sampleConfig
			res, err := ReadJSON(path, &got, 0o600)
			if err != nil {
				t.Fatalf("ReadJSON failed to recover from .bak: %v", err)
			}
			if res.Source != SourceBackup || !res.RestoredFromBackup {
				t.Fatalf("expected SourceBackup recovery, got %+v", res)
			}
			if got.Title != "Second Yard" || got.RotateSec != 45 {
				t.Fatalf("recovered unexpected payload: %+v", got)
			}
			if res.CorruptArchivePath == "" || !strings.Contains(res.CorruptArchivePath, ".corrupt-") {
				t.Fatalf("expected corrupt archive path, got %q", res.CorruptArchivePath)
			}
			if _, stErr := os.Stat(res.CorruptArchivePath); stErr != nil {
				t.Fatalf("corrupt archive file missing: %v", stErr)
			}
		})
	}
}

func TestReadJSONCorruptWithoutBackupFailsClosed(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "auth.json")
	if err := os.WriteFile(path, []byte("{corrupt"), 0o600); err != nil {
		t.Fatal(err)
	}
	var dst map[string]string
	res, err := ReadJSON(path, &dst, 0o600)
	if !errors.Is(err, ErrCorrupt) || res.Source != SourceCorrupt {
		t.Fatalf("expected ErrCorrupt/SourceCorrupt, got res=%+v err=%v", res, err)
	}
}

func TestUnknownFieldsAndSchemaRoundTrip(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "settings.json")
	futureJSON := []byte(`{
  "schema": 1,
  "title": "Future Yard",
  "rotate_sec": 40,
  "future_spectrogram": true,
  "future_nested": {"band_hz": [1500, 9000]}
}`)
	if err := WriteAtomic(path, futureJSON, 0o600); err != nil {
		t.Fatal(err)
	}

	known := KnownJSONKeys(sampleConfig{})
	var cfg sampleConfig
	res, err := ReadJSON(path, &cfg, 0o600)
	if err != nil {
		t.Fatal(err)
	}
	extra := ExtractExtra(res.RawMap, known)
	if len(extra) != 2 {
		t.Fatalf("expected 2 unknown fields preserved, got %d", len(extra))
	}

	cfg.RotateSec = 55
	out, err := MarshalWithSchemaAndExtra(CurrentSchema, cfg, extra)
	if err != nil {
		t.Fatal(err)
	}
	var roundTrip map[string]any
	if err := json.Unmarshal(out, &roundTrip); err != nil {
		t.Fatal(err)
	}
	if roundTrip["future_spectrogram"] != true {
		t.Fatalf("lost future_spectrogram field: %+v", roundTrip)
	}
	if int(roundTrip["rotate_sec"].(float64)) != 55 {
		t.Fatalf("updated rotate_sec not saved: %+v", roundTrip)
	}
	if int(roundTrip["schema"].(float64)) != CurrentSchema {
		t.Fatalf("schema stamp missing: %+v", roundTrip)
	}
}
