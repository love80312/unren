package runner

import (
	"os"
	"path/filepath"
	"testing"
)

func TestRenPy8StdlibBesidePlatformDir(t *testing.T) {
	root := filepath.Join(t.TempDir(), "Game [v1]")
	exeDir := filepath.Join(root, "lib", "py3-windows-x86_64")
	stdlib := filepath.Join(root, "lib", "python3.9")
	for _, dir := range []string{exeDir, filepath.Join(stdlib, "encodings"), filepath.Join(root, "lib", "python2.7", "encodings")} {
		if err := os.MkdirAll(dir, 0o755); err != nil {
			t.Fatal(err)
		}
	}
	r := &Runner{PythonExe: filepath.Join(exeDir, "python.exe"), IsPython3: true}
	r.PythonLib = r.findPythonLib(exeDir, true)
	if r.PythonLib != stdlib {
		t.Fatalf("PythonLib = %q, want %q", r.PythonLib, stdlib)
	}
	if got := r.pythonHomeDir(); got != root {
		t.Fatalf("home = %q, want %q", got, root)
	}
}
