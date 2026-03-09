package migrator

import (
	"context"
	"os"
	"path/filepath"
	"testing"
)

func TestMigrateFromFile(t *testing.T) {
	tmpDir := t.TempDir()

	inFile := filepath.Join(tmpDir, "test_in.json")
	err := os.WriteFile(inFile, []byte(`{"widgets": []}`), 0644)
	if err != nil {
		t.Fatalf("failed to create input file: %v", err)
	}

	outFile := filepath.Join(tmpDir, "test_out.json")

	err = MigrateFromFile(context.Background(), inFile, outFile)
	if err != nil {
		t.Fatalf("MigrateFromFile failed: %v", err)
	}

	if _, err := os.Stat(outFile); os.IsNotExist(err) {
		t.Fatalf("expected output file %s to be created", outFile)
	}
}

func TestMigrateFromFolder(t *testing.T) {
	inDir := t.TempDir()
	outDir := filepath.Join(t.TempDir(), "output")

	// Create 100 files to test concurrency and potential race conditions
	for i := 0; i < 100; i++ {
		filename := filepath.Join(inDir, "dash_"+string(rune('A'+(i%26)))+string(rune('0'+(i%10)))+".json")
		err := os.WriteFile(filename, []byte(`{"widgets": [{"type": "metric"}]}`), 0644)
		if err != nil {
			t.Fatalf("failed to create file %d: %v", i, err)
		}
	}

	// Also add some non-json files
	os.WriteFile(filepath.Join(inDir, "ignore.txt"), []byte("not json"), 0644)

	err := MigrateFromFolder(context.Background(), inDir, outDir)
	if err != nil {
		t.Fatalf("MigrateFromFolder failed: %v", err)
	}

	files, err := os.ReadDir(outDir)
	if err != nil {
		t.Fatalf("failed to read outdir: %v", err)
	}

	// Should be 100 files, no duplicates, exactly what we wrote
	// Wait, the filenames might overlap since i%26 + i%10 only has 260 combos, 100 is fine
	if len(files) != 100 {
		t.Fatalf("expected 100 output files, got %d", len(files))
	}
}
