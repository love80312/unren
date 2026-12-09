package detector

import (
	"errors"
	"os"
	"path/filepath"
	"testing"
)

func TestDetectRenPyVersionFromPycacheDirectory(t *testing.T) {
	root := t.TempDir()
	cacheDir := filepath.Join(root, "renpy", "__pycache__")
	if err := os.MkdirAll(cacheDir, 0755); err != nil {
		t.Fatal(err)
	}
	if got := detectRenPyVersion(&GameInfo{RootDir: root}); got != 8 {
		t.Fatalf("expected Ren'Py 8 from __pycache__ directory, got %d", got)
	}
}

func TestDetectRenPyVersionDoesNotTreatPycacheFileAsDirectory(t *testing.T) {
	root := t.TempDir()
	cachePath := filepath.Join(root, "renpy", "__pycache__")
	if err := os.MkdirAll(filepath.Dir(cachePath), 0755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(cachePath, []byte("not a directory"), 0644); err != nil {
		t.Fatal(err)
	}
	if got := detectRenPyVersion(&GameInfo{RootDir: root}); got != 0 {
		t.Fatalf("expected unknown version from a regular __pycache__ file, got %d", got)
	}
}

func TestDetectRenPyVersionUsesGeneratedVersionBeforeRuntimeFolders(t *testing.T) {
	root := t.TempDir()
	lib := filepath.Join(root, "lib")
	for _, name := range []string{"py2-windows-x86_64", "py3-windows-x86_64"} {
		if err := os.MkdirAll(filepath.Join(lib, name), 0755); err != nil {
			t.Fatal(err)
		}
	}
	versionPath := filepath.Join(root, "renpy", "vc_version.py")
	if err := os.MkdirAll(filepath.Dir(versionPath), 0755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(versionPath, []byte("version = '7.8.2'\n"), 0644); err != nil {
		t.Fatal(err)
	}
	if got := detectRenPyVersion(&GameInfo{RootDir: root, HasLib: true, LibDir: lib}); got != 7 {
		t.Fatalf("expected explicit Ren'Py 7 version to win over mixed runtimes, got %d", got)
	}
}

func TestDetectRenPyVersionParsesTupleVersionMetadata(t *testing.T) {
	root := t.TempDir()
	versionPath := filepath.Join(root, "renpy", "vc_version.py")
	if err := os.MkdirAll(filepath.Dir(versionPath), 0755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(versionPath, []byte("version = (7, 8, 2)\nversion_tuple = version\n"), 0644); err != nil {
		t.Fatal(err)
	}
	if got := detectRenPyVersion(&GameInfo{RootDir: root}); got != 7 {
		t.Fatalf("expected Ren'Py 7 from tuple version metadata, got %d", got)
	}
}

func TestDetectRenPyVersionReturnsUnknownForConflictingRuntimeFolders(t *testing.T) {
	root := t.TempDir()
	lib := filepath.Join(root, "lib")
	for _, name := range []string{"py2-windows-x86_64", "py3-windows-x86_64"} {
		if err := os.MkdirAll(filepath.Join(lib, name), 0755); err != nil {
			t.Fatal(err)
		}
	}
	if got := detectRenPyVersion(&GameInfo{RootDir: root, HasLib: true, LibDir: lib}); got != 0 {
		t.Fatalf("expected ambiguous mixed runtime version 0, got %d", got)
	}
}

func TestDetectRenPyVersionFromSingleRuntimeFolder(t *testing.T) {
	for _, test := range []struct {
		name string
		want int
	}{
		{name: "py2-windows-x86_64", want: 7},
		{name: "py3-windows-x86_64", want: 8},
	} {
		t.Run(test.name, func(t *testing.T) {
			root := t.TempDir()
			lib := filepath.Join(root, "lib")
			if err := os.MkdirAll(filepath.Join(lib, test.name), 0755); err != nil {
				t.Fatal(err)
			}
			if got := detectRenPyVersion(&GameInfo{RootDir: root, HasLib: true, LibDir: lib}); got != test.want {
				t.Fatalf("expected Ren'Py %d, got %d", test.want, got)
			}
		})
	}
}

func TestDetectGameRejectsMissingGameDirectory(t *testing.T) {
	missingGameDir := filepath.Join(t.TempDir(), "game")
	_, err := DetectGame(missingGameDir)
	if err == nil {
		t.Fatal("DetectGame should reject a non-existent path named game")
	}
	var notFound *GameNotFoundError
	if !errors.As(err, &notFound) {
		t.Fatalf("expected GameNotFoundError, got %T: %v", err, err)
	}
}

func TestDetectGameAcceptsExistingGameDirectory(t *testing.T) {
	root := t.TempDir()
	gameDir := filepath.Join(root, "game")
	if err := os.Mkdir(gameDir, 0755); err != nil {
		t.Fatal(err)
	}
	info, err := DetectGame(gameDir)
	if err != nil {
		t.Fatalf("DetectGame returned an unexpected error: %v", err)
	}
	if info.RootDir != root {
		t.Fatalf("unexpected root directory: got %q, want %q", info.RootDir, root)
	}
	if info.GameDir != gameDir {
		t.Fatalf("unexpected game directory: got %q, want %q", info.GameDir, gameDir)
	}
}

func TestDetectGameFindsRPYCAndRPYMCFiles(t *testing.T) {
	root := t.TempDir()
	gameDir := filepath.Join(root, "game")
	if err := os.MkdirAll(filepath.Join(gameDir, "nested"), 0755); err != nil {
		t.Fatal(err)
	}
	for _, name := range []string{
		"script.rpyc",
		"nested/module.rpymc",
		"ignore.txt",
	} {
		if err := os.WriteFile(filepath.Join(gameDir, name), []byte("fixture"), 0644); err != nil {
			t.Fatal(err)
		}
	}

	info, err := DetectGame(root)
	if err != nil {
		t.Fatalf("DetectGame returned an unexpected error: %v", err)
	}
	if len(info.RPYCFiles) != 1 || filepath.Base(info.RPYCFiles[0]) != "script.rpyc" {
		t.Fatalf("unexpected RPYC files: %#v", info.RPYCFiles)
	}
	if len(info.RPYMCFiles) != 1 || filepath.Base(info.RPYMCFiles[0]) != "module.rpymc" {
		t.Fatalf("unexpected RPYMC files: %#v", info.RPYMCFiles)
	}
	if !info.HasRPYCFiles() || !info.HasRPYMCFiles() {
		t.Fatal("compiled script presence helpers should include their respective formats")
	}
}

func TestScanGameFilesReturnsTraversalErrors(t *testing.T) {
	missing := filepath.Join(t.TempDir(), "does-not-exist")
	if _, _, _, err := scanGameFiles(missing); err == nil {
		t.Fatal("scanGameFiles must report a traversal error instead of returning partial empty lists")
	}
}
