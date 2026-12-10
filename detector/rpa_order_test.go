package detector

import (
	"os"
	"path/filepath"
	"reflect"
	"testing"
)

func TestOrderRPAArchivesMatchesRenPyDescendingArchivePriority(t *testing.T) {
	root := t.TempDir()
	game := filepath.Join(root, "game")
	if err := os.MkdirAll(filepath.Join(game, "nested"), 0755); err != nil {
		t.Fatal(err)
	}
	for _, name := range []string{"a.rpa", "middle.rpa", filepath.Join("nested", "z.rpa")} {
		path := filepath.Join(game, name)
		if err := os.WriteFile(path, []byte("test"), 0644); err != nil {
			t.Fatal(err)
		}
	}

	files, _, _, err := scanGameFiles(game)
	if err != nil {
		t.Fatalf("scanGameFiles failed: %v", err)
	}

	got := make([]string, len(files))
	for i, path := range files {
		got[i] = filepath.Base(path)
	}
	want := []string{"z.rpa", "middle.rpa", "a.rpa"}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("archive priority order = %v, want %v", got, want)
	}
}
