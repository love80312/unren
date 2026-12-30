package runner

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// Ren'Py 7 keeps part of the Python 2 standard library in lib/pythonlib2.7.
func TestPython2EnvIncludesSharedStdlib(t *testing.T) {
	lib := filepath.Join(t.TempDir(), "lib")
	exeDir := filepath.Join(lib, "windows-i686")
	platformLib := filepath.Join(exeDir, "Lib")
	shared := filepath.Join(lib, "pythonlib2.7")
	for _, dir := range []string{filepath.Join(platformLib, "encodings"), shared} {
		if err := os.MkdirAll(dir, 0o755); err != nil {
			t.Fatal(err)
		}
	}
	r := &Runner{PythonExe: filepath.Join(exeDir, "python.exe"), PythonLib: platformLib}
	want := "PYTHONPATH=" + strings.Join([]string{exeDir, platformLib, shared}, string(os.PathListSeparator))
	env := r.getPythonEnv()
	for _, item := range env {
		if item == want {
			return
		}
	}
	t.Fatalf("missing %q in %v", want, env)
}
