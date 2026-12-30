package runner

import (
	"os"
	"path/filepath"
	"runtime"
	"testing"

	"github.com/unren/unren-go/detector"
)

// unrpyc is preferred; rpycdec takes over only when unrpyc's result is unusable.
func TestUnrpycIsPrimaryAndIncompleteOutputFallsBack(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("uses shell scripts as the interpreter and decoder")
	}
	tools := t.TempDir()
	write := func(name, body string) string {
		path := filepath.Join(tools, name)
		if err := os.WriteFile(path, []byte("#!/bin/sh\n"+body), 0o755); err != nil {
			t.Fatal(err)
		}
		return path
	}
	python := write("python", `[ "$2" = "-c" ] && exit 0
for last; do :; done
base=${last%.rpyc}
case $base in *partial) echo "pass # <<<COULD NOT DECOMPILE: x>>>" > "$base.rpy";; *) echo unrpyc > "$base.rpy";; esac
echo "> 1 file were successfully decompiled."
`)
	t.Setenv("UNREN_RPYCDEC", write("decoder", `f=$(basename "$3" .rpyc); echo rpycdec > "$5/$f.rpy"
`))
	game := t.TempDir()
	for _, name := range []string{"good", "partial"} {
		if err := os.WriteFile(filepath.Join(game, name+".rpyc"), []byte("x"), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	r := &Runner{GameInfo: &detector.GameInfo{RootDir: game, GameDir: game}, PythonExe: python, IsPython3: true}
	defer r.Cleanup()
	success, _, failed, _, err := r.DecompileAllRPYCWithFiles()
	if err != nil || success != 2 || failed != 0 {
		t.Fatalf("success=%d failed=%d err=%v", success, failed, err)
	}
	for name, want := range map[string]string{"good": "unrpyc\n", "partial": "rpycdec\n"} {
		if data, err := os.ReadFile(filepath.Join(game, name+".rpy")); err != nil || string(data) != want {
			t.Fatalf("%s: %q, %v", name, data, err)
		}
	}
}
