package indexer

import (
	"encoding/json"
	"os"
	"path/filepath"
	"testing"
)

func TestAtomicJSONCreateAndReplace(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "resolve.json")
	for _, version := range []int{1, 2} {
		if err := writeAtomicJSON(path, map[string]int{"version": version}); err != nil {
			t.Fatal(err)
		}
		data, err := os.ReadFile(path)
		if err != nil {
			t.Fatal(err)
		}
		var got map[string]int
		if err := json.Unmarshal(data, &got); err != nil || got["version"] != version {
			t.Fatalf("read version %d: %s (%v)", version, data, err)
		}
	}
	if err := writeAtomicJSON(dir, nil); err == nil {
		t.Fatal("expected rename over a directory to fail")
	}
	if err := writeAtomicJSON(filepath.Join(dir, "missing", "index.json"), nil); err == nil {
		t.Fatal("expected missing parent to fail")
	}
}
