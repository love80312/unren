package detector

import (
	"os"
	"path/filepath"
	"testing"
)

func TestExplicitRenPyVersionUsesGeneratedMetadata(t *testing.T) {
	root := t.TempDir()
	versionPath := filepath.Join(root, "renpy", "vc_version.py")
	if err := os.MkdirAll(filepath.Dir(versionPath), 0755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(versionPath, []byte("version = '7.8.2'\n"), 0644); err != nil {
		t.Fatal(err)
	}

	got := ExplicitRenPyVersion(&GameInfo{RootDir: root})
	if got != 7 {
		t.Fatalf("ExplicitRenPyVersion() = %d, want 7", got)
	}
}

func TestExplicitRenPyVersionAcceptsRenPy8TupleMetadata(t *testing.T) {
	root := t.TempDir()
	versionPath := filepath.Join(root, "renpy", "vc_version.py")
	if err := os.MkdirAll(filepath.Dir(versionPath), 0755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(versionPath, []byte("version = (8, 1, 3)\n"), 0644); err != nil {
		t.Fatal(err)
	}

	got := ExplicitRenPyVersion(&GameInfo{RootDir: root})
	if got != 8 {
		t.Fatalf("ExplicitRenPyVersion() = %d, want 8", got)
	}
}

func TestExplicitRenPyVersionRejectsRuntimeOnlyGuess(t *testing.T) {
	root := t.TempDir()
	lib := filepath.Join(root, "lib")
	if err := os.MkdirAll(filepath.Join(lib, "py2-windows-x86_64"), 0755); err != nil {
		t.Fatal(err)
	}

	got := ExplicitRenPyVersion(&GameInfo{RootDir: root, HasLib: true, LibDir: lib})
	if got != 0 {
		t.Fatalf("runtime-folder heuristics must not count as explicit metadata; got %d", got)
	}
}

func TestExplicitRenPyVersionRejectsRenPy6AndConflictingMetadata(t *testing.T) {
	t.Run("RenPy6", func(t *testing.T) {
		root := t.TempDir()
		versionPath := filepath.Join(root, "renpy", "vc_version.py")
		if err := os.MkdirAll(filepath.Dir(versionPath), 0755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(versionPath, []byte("version = '6.99.12'\n"), 0644); err != nil {
			t.Fatal(err)
		}
		if got := ExplicitRenPyVersion(&GameInfo{RootDir: root}); got != 0 {
			t.Fatalf("Ren'Py 6 metadata must not be accepted, got %d", got)
		}
	})

	t.Run("RenPy6And7Conflict", func(t *testing.T) {
		root := t.TempDir()
		lib := filepath.Join(root, "lib")
		rootVersion := filepath.Join(root, "renpy", "vc_version.py")
		libVersion := filepath.Join(lib, "renpy", "vc_version.py")
		for path, content := range map[string]string{
			rootVersion: "version = '6.99.12'\n",
			libVersion:  "version = '7.8.2'\n",
		} {
			if err := os.MkdirAll(filepath.Dir(path), 0755); err != nil {
				t.Fatal(err)
			}
			if err := os.WriteFile(path, []byte(content), 0644); err != nil {
				t.Fatal(err)
			}
		}
		if got := ExplicitRenPyVersion(&GameInfo{RootDir: root, HasLib: true, LibDir: lib}); got != 0 {
			t.Fatalf("Ren'Py 6/7 conflicting metadata must be rejected, got %d", got)
		}
	})

	t.Run("conflicting", func(t *testing.T) {
		root := t.TempDir()
		lib := filepath.Join(root, "lib")
		rootVersion := filepath.Join(root, "renpy", "vc_version.py")
		libVersion := filepath.Join(lib, "renpy", "vc_version.py")
		for path, content := range map[string]string{
			rootVersion: "version = '7.8.2'\n",
			libVersion:  "version = '8.1.3'\n",
		} {
			if err := os.MkdirAll(filepath.Dir(path), 0755); err != nil {
				t.Fatal(err)
			}
			if err := os.WriteFile(path, []byte(content), 0644); err != nil {
				t.Fatal(err)
			}
		}
		if got := ExplicitRenPyVersion(&GameInfo{RootDir: root, HasLib: true, LibDir: lib}); got != 0 {
			t.Fatalf("conflicting metadata must be rejected, got %d", got)
		}
	})
}
