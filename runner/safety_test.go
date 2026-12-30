package runner

import (
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"slices"
	"testing"

	"github.com/unren/unren-go/detector"
)

// Archives may only be cleaned when nothing different was left unextracted.
func TestExtractRPAReportsDifferingExistingFiles(t *testing.T) {
	python, err := exec.LookPath("python3")
	if err != nil || runtime.GOOS == "windows" {
		t.Skip("needs a system python3 outside Windows")
	}
	game := t.TempDir()
	archive := filepath.Join(game, "t.rpa")
	build := `import pickle,sys,zlib
data=b"packed"; off=34
idx=zlib.compress(pickle.dumps({"a.txt":[(off,len(data))]},2))
open(sys.argv[1],"wb").write(b"RPA-3.0 %016x %08x\n"%(off+len(data),0)+data+idx)`
	if out, err := exec.Command(python, "-c", build, archive).CombinedOutput(); err != nil {
		t.Fatal(err, string(out))
	}
	// An empty PythonLib lets the system interpreter locate itself.
	r := &Runner{GameInfo: &detector.GameInfo{RootDir: game, GameDir: game}, PythonExe: python, IsPython3: true}
	defer r.Cleanup()
	for _, step := range []struct {
		existing string
		want     error
	}{{"", nil}, {"packed", nil}, {"modded", ErrSkippedExisting}} {
		if step.existing != "" {
			if err := os.WriteFile(filepath.Join(game, "a.txt"), []byte(step.existing), 0o644); err != nil {
				t.Fatal(err)
			}
		}
		if err := r.ExtractRPA(archive); !errors.Is(err, step.want) {
			t.Fatalf("existing %q: err = %v, want %v", step.existing, err, step.want)
		}
	}
}

func TestParallelDecompileCountsEveryScriptOnce(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("uses a shell script as the decoder")
	}
	game := t.TempDir()
	decoder := filepath.Join(t.TempDir(), "decoder")
	// Every fourth script fails; delays make workers finish out of order.
	script := `#!/bin/sh
f=$(basename "$3" .rpyc)
case $f in *0|*4|*8) exit 1;; *1|*5) sleep 0.2;; esac
echo "$f" > "$5/$f.rpy"
`
	if err := os.WriteFile(decoder, []byte(script), 0o755); err != nil {
		t.Fatal(err)
	}
	t.Setenv("UNREN_RPYCDEC", decoder)
	for i := range 20 {
		if err := os.WriteFile(filepath.Join(game, fmt.Sprintf("s%02d.rpyc", i)), []byte("x"), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	r := &Runner{GameInfo: &detector.GameInfo{RootDir: game, GameDir: game}, Jobs: 4}
	success, skipped, failed, done, err := r.DecompileAllRPYCWithFiles()
	if err != nil || success+failed != 20 || skipped != 0 || len(done) != success || !slices.IsSorted(done) {
		t.Fatalf("success=%d skipped=%d failed=%d err=%v done=%v", success, skipped, failed, err, done)
	}
	for _, source := range done {
		output, err := os.ReadFile(source[:len(source)-1])
		want := filepath.Base(source[:len(source)-len(".rpyc")]) + "\n"
		if err != nil || string(output) != want {
			t.Fatalf("%s: output %q, err %v", source, output, err)
		}
	}
}
