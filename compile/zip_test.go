package compile

import (
	"archive/zip"
	"encoding/json"
	"io"
	"path/filepath"
	"testing"

	"github.com/Velocidex/SQLiteHunter/api"
	"github.com/Velocidex/ordereddict"
)

func TestArtifactWriteZip(t *testing.T) {
	art := &Artifact{
		Name:     "Generic.Forensic.SQLiteHunter",
		Category: ordereddict.NewDict().Set("Browser", true),
		Rules:    map[string]bool{"TestRule": true},
		Spec: api.Spec{
			Sources: ordereddict.NewDict(),
		},
	}

	zipPath := filepath.Join(t.TempDir(), "out.zip")
	if err := art.WriteZip(zipPath); err != nil {
		t.Fatalf("WriteZip failed: %v", err)
	}

	r, err := zip.OpenReader(zipPath)
	if err != nil {
		t.Fatalf("OpenReader failed: %v", err)
	}
	defer r.Close()

	entries := make(map[string][]byte, len(r.File))
	for _, f := range r.File {
		rc, err := f.Open()
		if err != nil {
			t.Fatalf("open %s: %v", f.Name, err)
		}
		data, err := io.ReadAll(rc)
		_ = rc.Close()
		if err != nil {
			t.Fatalf("read %s: %v", f.Name, err)
		}
		entries[f.Name] = data
	}

	for _, name := range []string{"SQLiteHunter.yaml", "spec.json", "definitions.json"} {
		if len(entries[name]) == 0 {
			t.Fatalf("expected non-empty %s in archive", name)
		}
	}
	var specObj map[string]any
	if err := json.Unmarshal(entries["spec.json"], &specObj); err != nil {
		t.Fatalf("invalid spec.json: %v", err)
	}
}
