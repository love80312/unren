package detector

import (
	"os"
	"path/filepath"
	"strings"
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

func TestExplicitRenPyVersionUsesScriptVersionAsAuthoritativeSource(t *testing.T) {
	for _, tc := range []struct {
		name    string
		content string
		want    int
	}{
		{name: "RenPy7", content: "(7, 8, 2)\n", want: 7},
		{name: "RenPy8", content: "(8, 0, 3)", want: 8},
		{name: "extra tuple component and trailing comma", content: "(8, 1, 3, 24010101,)\r\n", want: 8},
	} {
		t.Run(tc.name, func(t *testing.T) {
			root := t.TempDir()
			gameDir := filepath.Join(root, "game")
			writeVersionFixture(t, filepath.Join(gameDir, "script_version.txt"), tc.content)

			// Deliberately contradictory and malformed secondary metadata must
			// not override a valid script_version.txt.
			writeVersionFixture(t, filepath.Join(root, "renpy", "vc_version.py"), "version = '6.99.12'\n")
			writeVersionFixture(t, filepath.Join(root, "lib", "py3-windows-x86_64", "renpy", "vc_version.py"), "not a version file\n")

			detection := DetectExplicitRenPyVersion(&GameInfo{RootDir: root, GameDir: gameDir})
			if detection.Major != tc.want {
				t.Fatalf("DetectExplicitRenPyVersion().Major = %d, want %d; diagnostics: %v", detection.Major, tc.want, detection.Diagnostics)
			}
			if detection.Source != filepath.Join(gameDir, "script_version.txt") {
				t.Fatalf("source = %q, want script_version.txt", detection.Source)
			}
			if !strings.Contains(strings.Join(detection.Diagnostics, "\n"), "不再讓 vc_version.py 覆蓋") {
				t.Fatalf("expected authoritative-source diagnostic, got: %v", detection.Diagnostics)
			}
		})
	}
}

func TestExplicitRenPyVersionReportsMalformedScriptVersionAndDoesNotFallback(t *testing.T) {
	root := t.TempDir()
	gameDir := filepath.Join(root, "game")
	writeVersionFixture(t, filepath.Join(gameDir, "script_version.txt"), "Ren'Py 7.8.2")
	writeVersionFixture(t, filepath.Join(root, "renpy", "vc_version.py"), "version = '7.8.2.24090902'\n")

	detection := DetectExplicitRenPyVersion(&GameInfo{RootDir: root, GameDir: gameDir})
	if detection.Major != 0 {
		t.Fatalf("malformed primary metadata must fail closed, got %d", detection.Major)
	}
	joined := strings.Join(detection.Diagnostics, "\n")
	if !strings.Contains(joined, "格式不符") || !strings.Contains(joined, "不使用其他檔案猜測") {
		t.Fatalf("missing useful diagnostics: %v", detection.Diagnostics)
	}
}

func TestExplicitRenPyVersionRejectsUnsupportedScriptVersionWithoutFallback(t *testing.T) {
	root := t.TempDir()
	gameDir := filepath.Join(root, "game")
	writeVersionFixture(t, filepath.Join(gameDir, "script_version.txt"), "(6, 99, 12)")
	writeVersionFixture(t, filepath.Join(root, "renpy", "vc_version.py"), "version = '7.8.2.24090902'\n")

	detection := DetectExplicitRenPyVersion(&GameInfo{RootDir: root, GameDir: gameDir})
	if detection.Major != 0 {
		t.Fatalf("Ren'Py 6 script_version must not fall back to Ren'Py 7 vc metadata, got %d", detection.Major)
	}
	if !strings.Contains(strings.Join(detection.Diagnostics, "\n"), "僅支援 7.x／8.x") {
		t.Fatalf("missing unsupported-version diagnostic: %v", detection.Diagnostics)
	}
}

func TestExplicitRenPyVersionFallsBackToVCVersionWhenScriptVersionIsAbsent(t *testing.T) {
	root := t.TempDir()
	writeVersionFixture(t, filepath.Join(root, "renpy", "vc_version.py"), "version = '7.8.2.24090902'\n")

	detection := DetectExplicitRenPyVersion(&GameInfo{RootDir: root})
	if detection.Major != 7 {
		t.Fatalf("DetectExplicitRenPyVersion().Major = %d, want 7; diagnostics: %v", detection.Major, detection.Diagnostics)
	}
	if detection.Source != filepath.Join(root, "renpy", "vc_version.py") {
		t.Fatalf("unexpected fallback source: %q", detection.Source)
	}
}

func TestExplicitRenPyVersionIgnoresMalformedVCWhenAnotherVCIsValid(t *testing.T) {
	root := t.TempDir()
	lib := filepath.Join(root, "lib")
	writeVersionFixture(t, filepath.Join(root, "renpy", "vc_version.py"), "version = '8.1.3.24010101'\n")
	writeVersionFixture(t, filepath.Join(lib, "py3-windows-x86_64", "renpy", "vc_version.py"), "unrecognized metadata\n")

	detection := DetectExplicitRenPyVersion(&GameInfo{RootDir: root, HasLib: true, LibDir: lib})
	if detection.Major != 8 {
		t.Fatalf("valid VC metadata should be accepted despite unrelated malformed candidate, got %d; diagnostics: %v", detection.Major, detection.Diagnostics)
	}
}

func TestExplicitRenPyVersionRejectsConflictingValidVCMetadata(t *testing.T) {
	root := t.TempDir()
	lib := filepath.Join(root, "lib")
	writeVersionFixture(t, filepath.Join(root, "renpy", "vc_version.py"), "version = '7.8.2.24010101'\n")
	writeVersionFixture(t, filepath.Join(lib, "renpy", "vc_version.py"), "version = '8.1.3.24010101'\n")

	detection := DetectExplicitRenPyVersion(&GameInfo{RootDir: root, HasLib: true, LibDir: lib})
	if detection.Major != 0 {
		t.Fatalf("conflicting fallback metadata must be rejected, got %d", detection.Major)
	}
	if !strings.Contains(strings.Join(detection.Diagnostics, "\n"), "互相矛盾") {
		t.Fatalf("missing conflict diagnostic: %v", detection.Diagnostics)
	}
}

func TestExplicitRenPyVersionDoesNotGuessFromRuntimeDirectories(t *testing.T) {
	root := t.TempDir()
	lib := filepath.Join(root, "lib")
	if err := os.MkdirAll(filepath.Join(lib, "py3-windows-x86_64"), 0755); err != nil {
		t.Fatal(err)
	}

	detection := DetectExplicitRenPyVersion(&GameInfo{RootDir: root, HasLib: true, LibDir: lib})
	if detection.Major != 0 {
		t.Fatalf("runtime-folder heuristics must not count as explicit metadata; got %d", detection.Major)
	}
	if !strings.Contains(strings.Join(detection.Diagnostics, "\n"), "找不到可用的明確版本中繼資料") {
		t.Fatalf("missing no-metadata diagnostic: %v", detection.Diagnostics)
	}
}

func TestExplicitRenPyVersionReportsActualScriptPathWhenGameDirIsWrong(t *testing.T) {
	root := t.TempDir()
	gameDir := filepath.Join(root, "game")
	writeVersionFixture(t, filepath.Join(gameDir, "script_version.txt"), "(7, 8, 2)")

	// The diagnostic must make a path-selection error visible instead of
	// returning the same generic "version not confirmed" message only.
	detection := DetectExplicitRenPyVersion(&GameInfo{RootDir: root, GameDir: filepath.Join(root, "wrong-game-dir")})
	if detection.Major != 0 {
		t.Fatalf("wrong GameDir unexpectedly resolved a version: %d", detection.Major)
	}
	if !strings.Contains(strings.Join(detection.Diagnostics, "\n"), filepath.Join(root, "wrong-game-dir", "script_version.txt")) {
		t.Fatalf("diagnostic did not print the attempted path: %v", detection.Diagnostics)
	}
}
