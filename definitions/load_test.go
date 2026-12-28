package definitions

import (
	"os"
	"path/filepath"
	"testing"
)

func countOpenFDs(t *testing.T) int {
	t.Helper()
	entries, err := os.ReadDir("/proc/self/fd")
	if err != nil {
		t.Skipf("cannot read /proc/self/fd: %v", err)
	}
	return len(entries)
}

func TestLoadDefinitionsClosesFiles(t *testing.T) {
	dir := t.TempDir()
	const numFiles = 20
	for i := 0; i < numFiles; i++ {
		name := filepath.Join(dir, "def_"+string(rune('a'+i))+".yaml")
		body := "Name: Test Def\nSources:\n  - name: Main Source\n    SQL: SELECT 1\n"
		if err := os.WriteFile(name, []byte(body), 0o600); err != nil {
			t.Fatal(err)
		}
	}

	before := countOpenFDs(t)
	defs, err := LoadDefinitions(dir)
	if err != nil {
		t.Fatalf("LoadDefinitions failed: %v", err)
	}
	if len(defs) != numFiles {
		t.Fatalf("expected %d definitions, got %d", numFiles, len(defs))
	}
	after := countOpenFDs(t)
	if after > before+2 {
		t.Fatalf("file descriptor leak detected: before=%d after=%d (loaded %d files)", before, after, numFiles)
	}
}
