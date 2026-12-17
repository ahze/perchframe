package store

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"time"
)

// CurrentSchema is the on-disk JSON schema version written by this binary.
const CurrentSchema = 1

// ErrCorrupt indicates both the primary file and its .bak fallback exist/failed parsing.
var ErrCorrupt = errors.New("persisted json file and backup are corrupt")

// Source describes where ReadJSON loaded its payload from.
type Source string

const (
	SourceMissing Source = "missing"
	SourcePrimary Source = "primary"
	SourceBackup  Source = "backup"
	SourceCorrupt Source = "corrupt"
)

// ReadResult reports metadata from ReadJSON for migration and recovery diagnostics.
type ReadResult struct {
	Source             Source
	Schema             int
	Raw                []byte
	RawMap             map[string]json.RawMessage
	RestoredFromBackup bool
	CorruptArchivePath string
	Warning            string
}

// WriteAtomic writes data to a temporary file in filepath.Dir(path), fsyncs the temp file,
// preserves any valid existing file at path+".bak", atomically renames into place, and fsyncs
// the parent directory so power loss on ext4/UFS/ZFS cannot leave a 0-byte file.
func WriteAtomic(path string, data []byte, perm os.FileMode) error {
	if perm == 0 {
		perm = 0o600
	}
	dir := filepath.Dir(path)
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return err
	}

	// Preserve current valid file as .bak before replacing it.
	// Never overwrite a good .bak with a 0-byte or invalid JSON file.
	if !strings.HasSuffix(path, ".bak") {
		if existing, err := os.ReadFile(path); err == nil && isHealthySnapshot(path, existing) {
			_ = writeTempAndRename(dir, path+".bak", existing, perm)
		}
	}

	if err := writeTempAndRename(dir, path, data, perm); err != nil {
		return err
	}
	syncDir(dir)
	return nil
}

func isHealthySnapshot(path string, raw []byte) bool {
	trimmed := bytes.TrimSpace(raw)
	if len(trimmed) == 0 {
		return false
	}
	if strings.HasSuffix(strings.ToLower(path), ".json") {
		return json.Valid(trimmed)
	}
	return true
}

func writeTempAndRename(dir, target string, data []byte, perm os.FileMode) error {
	tmp, err := os.CreateTemp(dir, ".tmp-*")
	if err != nil {
		return err
	}
	tmpName := tmp.Name()
	cleanup := func() {
		_ = tmp.Close()
		_ = os.Remove(tmpName)
	}
	if _, err := tmp.Write(data); err != nil {
		cleanup()
		return err
	}
	if err := tmp.Chmod(perm); err != nil {
		cleanup()
		return err
	}
	if err := tmp.Sync(); err != nil {
		cleanup()
		return err
	}
	if err := tmp.Close(); err != nil {
		_ = os.Remove(tmpName)
		return err
	}
	if err := os.Rename(tmpName, target); err != nil {
		_ = os.Remove(tmpName)
		return err
	}
	return nil
}

func syncDir(dir string) {
	d, err := os.Open(dir)
	if err != nil {
		return
	}
	_ = d.Sync()
	_ = d.Close()
}

// ReadJSON loads JSON from path into dst, automatically recovering from path+".bak" if path
// is missing, 0-byte, or truncated after an unclean power cut. Corrupt primary files are
// preserved as path+".corrupt-<unixnano>" and never silently overwritten with defaults.
func ReadJSON(path string, dst any, perm os.FileMode) (ReadResult, error) {
	if perm == 0 {
		perm = 0o600
	}
	bakPath := path + ".bak"

	raw, err := os.ReadFile(path)
	if err != nil {
		if !errors.Is(err, os.ErrNotExist) {
			return ReadResult{
				Source:  SourceCorrupt,
				Warning: fmt.Sprintf("unable to read %s: %v", filepath.Base(path), err),
			}, err
		}
		// Primary does not exist; check if a .bak survived an interrupted rename.
		bakRaw, bakErr := os.ReadFile(bakPath)
		if bakErr != nil {
			if errors.Is(bakErr, os.ErrNotExist) {
				return ReadResult{Source: SourceMissing}, nil
			}
			return ReadResult{
				Source:  SourceCorrupt,
				Warning: fmt.Sprintf("unable to read backup %s: %v", filepath.Base(bakPath), bakErr),
			}, bakErr
		}
		if res, uerr := decodePayload(bakRaw, dst); uerr == nil {
			_ = WriteAtomic(path, bakRaw, perm)
			res.Source = SourceBackup
			res.RestoredFromBackup = true
			res.Warning = fmt.Sprintf("Restored %s from backup after interrupted write.", filepath.Base(path))
			return res, nil
		}
		return ReadResult{
			Source:  SourceCorrupt,
			Warning: fmt.Sprintf("Backup %s is damaged and could not be parsed.", filepath.Base(bakPath)),
		}, ErrCorrupt
	}

	if res, uerr := decodePayload(raw, dst); uerr == nil {
		res.Source = SourcePrimary
		return res, nil
	}

	// Primary file exists on disk but is 0-byte or invalid JSON.
	archivePath := fmt.Sprintf("%s.corrupt-%d", path, time.Now().UTC().UnixNano())
	_ = writeTempAndRename(filepath.Dir(path), archivePath, raw, perm)
	syncDir(filepath.Dir(path))

	if bakRaw, bakErr := os.ReadFile(bakPath); bakErr == nil {
		if res, uerr := decodePayload(bakRaw, dst); uerr == nil {
			_ = writeTempAndRename(filepath.Dir(path), path, bakRaw, perm)
			syncDir(filepath.Dir(path))
			res.Source = SourceBackup
			res.RestoredFromBackup = true
			res.CorruptArchivePath = archivePath
			res.Warning = fmt.Sprintf("Restored %s from last good backup after an unclean shutdown.", filepath.Base(path))
			return res, nil
		}
	}

	return ReadResult{
		Source:             SourceCorrupt,
		CorruptArchivePath: archivePath,
		Warning:            fmt.Sprintf("%s is damaged and no valid backup was found.", filepath.Base(path)),
	}, ErrCorrupt
}

func decodePayload(raw []byte, dst any) (ReadResult, error) {
	trimmed := bytes.TrimSpace(raw)
	if len(trimmed) == 0 {
		return ReadResult{}, errors.New("empty json file")
	}
	if err := json.Unmarshal(trimmed, dst); err != nil {
		return ReadResult{}, err
	}
	res := ReadResult{
		Schema: CurrentSchema,
		Raw:    append([]byte(nil), trimmed...),
	}
	if len(trimmed) > 0 && trimmed[0] == '{' {
		var rawMap map[string]json.RawMessage
		if err := json.Unmarshal(trimmed, &rawMap); err == nil {
			res.RawMap = rawMap
			if scRaw, ok := rawMap["schema"]; ok {
				var sc int
				if json.Unmarshal(scRaw, &sc) == nil && sc > 0 {
					res.Schema = sc
				}
			} else {
				res.Schema = 1
			}
		}
	}
	return res, nil
}

// KnownJSONKeys returns the set of top-level JSON field names defined on struct type T.
func KnownJSONKeys(sample any) map[string]bool {
	t := reflect.TypeOf(sample)
	for t.Kind() == reflect.Pointer {
		t = t.Elem()
	}
	out := map[string]bool{"schema": true}
	if t.Kind() != reflect.Struct {
		return out
	}
	for i := 0; i < t.NumField(); i++ {
		f := t.Field(i)
		if f.PkgPath != "" {
			continue
		}
		tag := f.Tag.Get("json")
		if tag == "-" {
			continue
		}
		name, _, _ := strings.Cut(tag, ",")
		if name == "" {
			name = f.Name
		}
		out[name] = true
	}
	return out
}

// ExtractExtra returns unknown top-level JSON keys from rawMap that are not in knownKeys.
func ExtractExtra(rawMap map[string]json.RawMessage, knownKeys map[string]bool) map[string]json.RawMessage {
	if len(rawMap) == 0 {
		return nil
	}
	var extra map[string]json.RawMessage
	for k, v := range rawMap {
		if knownKeys[k] {
			continue
		}
		if extra == nil {
			extra = make(map[string]json.RawMessage)
		}
		extra[k] = append(json.RawMessage(nil), v...)
	}
	return extra
}

// MergeExtra overlays unknown top-level JSON keys from incomingRaw onto baseExtra.
func MergeExtra(baseExtra, incomingRaw map[string]json.RawMessage, knownKeys map[string]bool) map[string]json.RawMessage {
	var out map[string]json.RawMessage
	for k, v := range baseExtra {
		if knownKeys[k] {
			continue
		}
		if out == nil {
			out = make(map[string]json.RawMessage)
		}
		out[k] = append(json.RawMessage(nil), v...)
	}
	for k, v := range incomingRaw {
		if knownKeys[k] {
			continue
		}
		if out == nil {
			out = make(map[string]json.RawMessage)
		}
		out[k] = append(json.RawMessage(nil), v...)
	}
	return out
}

// MarshalWithSchemaAndExtra serializes val as indented JSON with "schema": schema and any
// preserved unknown fields from extra re-attached so rolling back never drops future keys.
func MarshalWithSchemaAndExtra(schema int, val any, extra map[string]json.RawMessage) ([]byte, error) {
	if schema <= 0 {
		schema = CurrentSchema
	}
	base, err := json.Marshal(val)
	if err != nil {
		return nil, err
	}
	var m map[string]json.RawMessage
	if err := json.Unmarshal(base, &m); err != nil {
		return nil, err
	}
	scBytes, _ := json.Marshal(schema)
	m["schema"] = scBytes
	for k, v := range extra {
		if _, exists := m[k]; !exists && k != "schema" {
			m[k] = v
		}
	}
	return json.MarshalIndent(m, "", "  ")
}
