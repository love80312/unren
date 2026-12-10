package detector

import (
	"os"
	"path/filepath"
	"testing"
)

func writeVersionFixture(t *testing.T, path, content string) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(path), 0755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte(content), 0644); err != nil {
		t.Fatal(err)
	}
}

func TestExplicitRenPyVersionUsesPackagedScriptVersionTxt(t *testing.T) {
	for _, tc := range []struct {
		name    string
		content string
		want    int
	}{
		{name: "RenPy7", content: "(7, 8, 2)", want: 7},
		{name: "RenPy8", content: "(8, 0, 3)", want: 8},
	} {
		t.Run(tc.name, func(t *testing.T) {
			root := t.TempDir()
			gameDir := filepath.Join(root, "game")
			writeVersionFixture(t, filepath.Join(gameDir, "script_version.txt"), tc.content)

			got := ExplicitRenPyVersion(&GameInfo{RootDir: root, GameDir: gameDir})
			if got != tc.want {
				t.Fatalf("ExplicitRenPyVersion() = %d, want %d", got, tc.want)
			}
		})
	}
}

func TestExplicitRenPyVersionFallsBackToVCVersionWhenScriptVersionIsAbsent(t *testing.T) {
	root := t.TempDir()
	writeVersionFixture(t, filepath.Join(root, "renpy", "vc_version.py"), "version = '7.8.2.24090902'\n")

	got := ExplicitRenPyVersion(&GameInfo{RootDir: root})
	if got != 7 {
		t.Fatalf("ExplicitRenPyVersion() = %d, want 7", got)
	}
}

func TestExplicitRenPyVersionCrossChecksBothMetadataSources(t *testing.T) {
	t.Run("matching", func(t *testing.T) {
		root := t.TempDir()
		gameDir := filepath.Join(root, "game")
		writeVersionFixture(t, filepath.Join(gameDir, "script_version.txt"), "(8, 1, 3)")
		writeVersionFixture(t, filepath.Join(root, "renpy", "vc_version.py"), "version = '8.1.3.24010101'\n")

		got := ExplicitRenPyVersion(&GameInfo{RootDir: root, GameDir: gameDir})
		if got != 8 {
			t.Fatalf("matching metadata should resolve Ren'Py 8, got %d", got)
		}
	})

	t.Run("conflicting", func(t *testing.T) {
		root := t.TempDir()
		gameDir := filepath.Join(root, "game")
		writeVersionFixture(t, filepath.Join(gameDir, "script_version.txt"), "(7, 8, 2)")
		writeVersionFixture(t, filepath.Join(root, "renpy", "vc_version.py"), "version = '8.1.3.24010101'\n")

		if got := ExplicitRenPyVersion(&GameInfo{RootDir: root, GameDir: gameDir}); got != 0 {
			t.Fatalf("conflicting metadata must be rejected, got %d", got)
		}
	})
}

func TestExplicitRenPyVersionRejectsUnsupportedOrMalformedScriptVersion(t *testing.T) {
	for _, tc := range []struct {
		name    string
		content string
	}{
		{name: "RenPy6", content: "(6, 99, 12)"},
		{name: "malformed", content: "Ren'Py 7.8.2"},
		{name: "empty", content: ""},
	} {
		t.Run(tc.name, func(t *testing.T) {
			root := t.TempDir()
			gameDir := filepath.Join(root, "game")
			writeVersionFixture(t, filepath.Join(gameDir, "script_version.txt"), tc.content)

			if got := ExplicitRenPyVersion(&GameInfo{RootDir: root, GameDir: gameDir}); got != 0 {
				t.Fatalf("unsupported or malformed metadata must be rejected, got %d", got)
			}
		})
	}
}

func TestExplicitRenPyVersionRejectsRuntimeOnlyGuess(t *testing.T) {
	root := t.TempDir()
	lib := filepath.Join(root, "lib")
	if err := os.MkdirAll(filepath.Join(lib, "py3-windows-x86_64"), 0755); err != nil {
		t.Fatal(err)
	}

	got := ExplicitRenPyVersion(&GameInfo{RootDir: root, HasLib: true, LibDir: lib})
	if got != 0 {
		t.Fatalf("runtime-folder heuristics must not count as explicit metadata; got %d", got)
	}
}

func TestExplicitRenPyVersionRejectsConflictingVCMetadata(t *testing.T) {
	root := t.TempDir()
	lib := filepath.Join(root, "lib")
	writeVersionFixture(t, filepath.Join(root, "renpy", "vc_version.py"), "version = '7.8.2.24010101'\n")
	writeVersionFixture(t, filepath.Join(lib, "renpy", "vc_version.py"), "version = '8.1.3.24010101'\n")

	if got := ExplicitRenPyVersion(&GameInfo{RootDir: root, HasLib: true, LibDir: lib}); got != 0 {
		t.Fatalf("conflicting VC metadata must be rejected, got %d", got)
	}
}
