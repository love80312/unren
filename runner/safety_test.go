package runner

import (
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"slices"
	"strings"
	"testing"

	"github.com/unren/unren-go/detector"
)

// The test binary doubles as a stand-in for rpycdec, so these tests also run on
// Windows, where a shell script cannot be executed.
func TestMain(m *testing.M) {
	if mode := os.Getenv("UNREN_FAKE_DECODER"); mode != "" {
		fakeDecoder(mode, os.Args[1:])
		return
	}
	os.Exit(m.Run())
}

func fakeDecoder(mode string, args []string) {
	fail := func(err error) {
		if err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
	}
	switch args[0] + " " + args[1] {
	case "rpyc decompile": // every fourth script fails
		name := strings.TrimSuffix(filepath.Base(args[2]), ".rpyc")
		if strings.HasSuffix(name, "0") || strings.HasSuffix(name, "4") || strings.HasSuffix(name, "8") {
			os.Exit(1)
		}
		fail(os.WriteFile(filepath.Join(args[4], name+".rpy"), []byte(name), 0o644))
	case "rpa list":
		if mode == "traversal" {
			fmt.Println("           1  ../evil")
		}
		fmt.Println("           6  sub/a.txt")
	case "rpa unpack":
		data := "packed"
		if mode == "truncated" {
			data = "pack"
		}
		if mode == "warning" {
			fmt.Fprintln(os.Stderr, "WARNING:rpycdec.rpa:something was skipped")
		}
		dir := filepath.Join(args[4], "sub")
		fail(os.MkdirAll(dir, 0o755))
		fail(os.WriteFile(filepath.Join(dir, "a.txt"), []byte(data), 0o644))
	}
}

func TestRPYCDecFallbackInstallsOnlyVerifiedArchives(t *testing.T) {
	decoder, err := os.Executable()
	if err != nil {
		t.Fatal(err)
	}
	game := t.TempDir()
	archive := filepath.Join(game, "t.rpa")
	target := filepath.Join(game, "sub", "a.txt")
	for _, mode := range []string{"traversal", "truncated", "warning"} {
		t.Setenv("UNREN_FAKE_DECODER", mode)
		if err := extractRPAWithRPYCDec(decoder, archive); err == nil {
			t.Fatalf("%s: accepted", mode)
		}
		if _, err := os.Stat(target); !os.IsNotExist(err) {
			t.Fatalf("%s: a file was installed", mode)
		}
	}
	t.Setenv("UNREN_FAKE_DECODER", "good")
	checkExistingFilePolicy(t, target, func() error { return extractRPAWithRPYCDec(decoder, archive) })
	if left, _ := filepath.Glob(filepath.Join(game, ".unren-*")); len(left) != 0 {
		t.Fatalf("staging directories left behind: %v", left)
	}
}

// A new, identical and then modified loose file.
func checkExistingFilePolicy(t *testing.T, target string, extract func() error) {
	t.Helper()
	for _, step := range []struct {
		existing string
		want     error
	}{{"", nil}, {"packed", nil}, {"modded", ErrSkippedExisting}} {
		if step.existing != "" {
			if err := os.WriteFile(target+".new", []byte(step.existing), 0o644); err != nil {
				t.Fatal(err)
			}
			if err := os.Rename(target+".new", target); err != nil {
				t.Fatal(err)
			}
		}
		if err := extract(); !errors.Is(err, step.want) {
			t.Fatalf("existing %q: err = %v, want %v", step.existing, err, step.want)
		}
		want := step.existing
		if want == "" {
			want = "packed"
		}
		if data, err := os.ReadFile(target); err != nil || string(data) != want {
			t.Fatalf("existing %q: content %q, err %v", step.existing, data, err)
		}
	}
}

// buildArchive writes a one-member RPA-3.0 archive using the system Python.
func buildArchive(t *testing.T, path string) string {
	t.Helper()
	name := "python3"
	if runtime.GOOS == "windows" {
		name = "python" // python3 may be the Microsoft Store placeholder
	}
	python, err := exec.LookPath(name)
	if err != nil {
		t.Skip("needs a system Python")
	}
	build := `import pickle,sys,zlib
data=b"packed"; off=34
idx=zlib.compress(pickle.dumps({"sub/a.txt":[(off,len(data))]},2))
open(sys.argv[1],"wb").write(b"RPA-3.0 %016x %08x\n"%(off+len(data),0)+data+idx)`
	if out, err := exec.Command(python, "-c", build, path).CombinedOutput(); err != nil {
		t.Fatal(err, string(out))
	}
	return python
}

// Archives may only be cleaned when nothing different was left unextracted.
func TestExtractRPAReportsDifferingExistingFiles(t *testing.T) {
	game := t.TempDir()
	archive := filepath.Join(game, "t.rpa")
	python := buildArchive(t, archive)
	// An empty PythonLib lets the system interpreter locate itself.
	r := &Runner{GameInfo: &detector.GameInfo{RootDir: game, GameDir: game}, PythonExe: python, IsPython3: true}
	defer r.Cleanup()
	checkExistingFilePolicy(t, filepath.Join(game, "sub", "a.txt"), func() error { return r.extractRPAWithPython(archive) })
}

// CI supplies the packaged decoder; this covers its real list and unpack output.
func TestRPYCDecFallbackWithRealDecoder(t *testing.T) {
	decoder := os.Getenv("UNREN_RPYCDEC")
	if decoder == "" {
		t.Skip("UNREN_RPYCDEC is not set")
	}
	game := t.TempDir()
	archive := filepath.Join(game, "t.rpa")
	buildArchive(t, archive)
	checkExistingFilePolicy(t, filepath.Join(game, "sub", "a.txt"), func() error { return extractRPAWithRPYCDec(decoder, archive) })
}

func TestParallelDecompileCountsEveryScriptOnce(t *testing.T) {
	decoder, err := os.Executable()
	if err != nil {
		t.Fatal(err)
	}
	t.Setenv("UNREN_FAKE_DECODER", "good")
	t.Setenv("UNREN_RPYCDEC", decoder)
	game := t.TempDir()
	for i := range 20 {
		if err := os.WriteFile(filepath.Join(game, fmt.Sprintf("s%02d.rpyc", i)), []byte("x"), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	r := &Runner{GameInfo: &detector.GameInfo{RootDir: game, GameDir: game}, Jobs: 4}
	success, skipped, failed, done, err := r.DecompileAllRPYCWithFiles()
	if err != nil || success+failed != 20 || failed == 0 || skipped != 0 || len(done) != success || !slices.IsSorted(done) {
		t.Fatalf("success=%d skipped=%d failed=%d err=%v done=%v", success, skipped, failed, err, done)
	}
	for _, source := range done {
		output, err := os.ReadFile(source[:len(source)-1])
		want := strings.TrimSuffix(filepath.Base(source), ".rpyc")
		if err != nil || string(output) != want {
			t.Fatalf("%s: output %q, err %v", source, output, err)
		}
	}
}
