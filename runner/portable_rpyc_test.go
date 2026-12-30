package runner

import (
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"

	"github.com/unren/unren-go/detector"
)

func TestFindPortableRPYCDecoderUsesExplicitOverride(t *testing.T) {
	dir := t.TempDir()
	decoder := filepath.Join(dir, "custom-rpycdec.exe")
	if err := os.WriteFile(decoder, []byte("test"), 0755); err != nil {
		t.Fatal(err)
	}
	t.Setenv("UNREN_RPYCDEC", decoder)
	got := findPortableRPYCDecoder()
	if got == "" || filepath.Clean(got) != filepath.Clean(decoder) {
		t.Fatalf("findPortableRPYCDecoder() = %q, want %q", got, decoder)
	}
}

func TestCleanPythonEnvironmentRemovesInheritedOverrides(t *testing.T) {
	input := []string{
		"PATH=C:\\Windows",
		"PYTHONHOME=C:\\OldPython",
		"PYTHONPATH=C:\\OldModules",
		"PathExtra=keep",
		"PYTHONUSERBASE=C:\\UserSite",
		"TEMP=C:\\Temp",
	}
	got := strings.Join(cleanPythonEnvironment(input), "\n")
	for _, forbidden := range []string{"PYTHONHOME=", "PYTHONPATH=", "PYTHONUSERBASE="} {
		if strings.Contains(got, forbidden) {
			t.Errorf("environment still contains %q: %s", forbidden, got)
		}
	}
	for _, required := range []string{"PATH=C:\\Windows", "PathExtra=keep", "TEMP=C:\\Temp"} {
		if !strings.Contains(got, required) {
			t.Errorf("environment lost %q: %s", required, got)
		}
	}
}

func TestGetPythonEnvReplacesInheritedPythonPath(t *testing.T) {
	t.Setenv("PYTHONHOME", "C:\\UnrelatedPython")
	t.Setenv("PYTHONPATH", "C:\\UnrelatedModules")
	t.Setenv("PYTHONSTARTUP", "C:\\startup.py")
	base := t.TempDir()
	pythonHome := filepath.Join(base, "windows-x86_64")
	pythonLib := filepath.Join(base, "python2.7")
	tempDir := filepath.Join(base, "temp", "unren-test")
	r := &Runner{
		PythonExe: filepath.Join(pythonHome, "python.exe"),
		PythonLib: pythonLib,
		TempDir:   tempDir,
	}
	got := strings.Join(r.getPythonEnv(), "\n")
	if strings.Contains(got, "C:\\UnrelatedPython") || strings.Contains(got, "C:\\UnrelatedModules") || strings.Contains(got, "startup.py") {
		t.Fatalf("inherited Python environment leaked into child environment:\n%s", got)
	}
	for _, want := range []string{
		"PYTHONHOME=" + pythonHome,
		pythonLib,
		tempDir,
		"PYTHONNOUSERSITE=1",
		"PYTHONIOENCODING=utf-8",
	} {
		if !strings.Contains(got, want) {
			t.Errorf("expected environment to contain %q:\n%s", want, got)
		}
	}
}

func TestNewRunnerCanUsePortableDecoderWithoutGamePython(t *testing.T) {
	dir := t.TempDir()
	decoder := filepath.Join(dir, "rpycdec.exe")
	if err := os.WriteFile(decoder, []byte("test"), 0755); err != nil {
		t.Fatal(err)
	}
	t.Setenv("UNREN_RPYCDEC", decoder)

	gameRoot := t.TempDir()
	r, err := NewRunner(&detector.GameInfo{
		RootDir: gameRoot,
		GameDir: filepath.Join(gameRoot, "game"),
		HasLib:  false,
	})
	if err != nil {
		t.Fatalf("NewRunner should accept the standalone RPYC decoder: %v", err)
	}
	if r.PythonExe != "" {
		t.Fatalf("expected no game Python runtime, got %q", r.PythonExe)
	}
	if r.IsPython3 {
		t.Fatal("portable rpycdec must not be reported as the game's Python 3 runtime")
	}
	if r.HasGamePython() {
		t.Fatal("HasGamePython must be false when only the portable decoder is available")
	}
	if !r.HasPortableRPYCDecoder() {
		t.Fatal("HasPortableRPYCDecoder should report the configured sidecar")
	}
}

func TestFindPythonPrefersPython2ForRenPy7(t *testing.T) {
	libDir := t.TempDir()
	prefix := "linux"
	if runtime.GOOS == "windows" {
		prefix = "windows"
	} else if runtime.GOOS == "darwin" {
		prefix = "mac"
	}
	bitness := pythonBitness(runtime.GOOS, runtime.GOARCH)
	py2Dir := filepath.Join(libDir, "py2-"+prefix+"-"+bitness)
	py3Dir := filepath.Join(libDir, "py3-"+prefix+"-"+bitness)
	for _, dir := range []string{py2Dir, py3Dir} {
		if err := os.MkdirAll(dir, 0755); err != nil {
			t.Fatal(err)
		}
		name := "python"
		if runtime.GOOS == "windows" {
			name = "python.exe"
		}
		if err := os.WriteFile(filepath.Join(dir, name), []byte("test"), 0755); err != nil {
			t.Fatal(err)
		}
	}
	r := &Runner{GameInfo: &detector.GameInfo{RootDir: t.TempDir(), LibDir: libDir, HasLib: true, RenPyVersion: 7}}
	got, _, isPy3, err := r.findPython()
	if err != nil {
		t.Fatal(err)
	}
	if isPy3 || filepath.Dir(got) != py2Dir {
		t.Fatalf("Ren'Py 7 selected wrong runtime: path=%q isPython3=%v", got, isPy3)
	}
}

func TestFindPythonDoesNotUsePython3ForRenPy7WhenPython2IsMissing(t *testing.T) {
	libDir := t.TempDir()
	prefix := "linux"
	if runtime.GOOS == "windows" {
		prefix = "windows"
	} else if runtime.GOOS == "darwin" {
		prefix = "mac"
	}
	dir := filepath.Join(libDir, "py3-"+prefix+"-"+pythonBitness(runtime.GOOS, runtime.GOARCH))
	if err := os.MkdirAll(dir, 0755); err != nil {
		t.Fatal(err)
	}
	exeName := "python"
	if runtime.GOOS == "windows" {
		exeName = "python.exe"
	}
	if err := os.WriteFile(filepath.Join(dir, exeName), []byte("test"), 0755); err != nil {
		t.Fatal(err)
	}
	r := &Runner{GameInfo: &detector.GameInfo{RootDir: t.TempDir(), LibDir: libDir, HasLib: true, RenPyVersion: 7}}
	if _, _, _, err := r.findPython(); err == nil {
		t.Fatal("Ren'Py 7 must not silently select Python 3 when Python 2 is missing")
	}
}

func TestFindPythonDoesNotUsePython2ForRenPy8WhenPython3IsMissing(t *testing.T) {
	libDir := t.TempDir()
	prefix := "linux"
	if runtime.GOOS == "windows" {
		prefix = "windows"
	} else if runtime.GOOS == "darwin" {
		prefix = "mac"
	}
	dir := filepath.Join(libDir, "py2-"+prefix+"-"+pythonBitness(runtime.GOOS, runtime.GOARCH))
	if err := os.MkdirAll(dir, 0755); err != nil {
		t.Fatal(err)
	}
	exeName := "python"
	if runtime.GOOS == "windows" {
		exeName = "python.exe"
	}
	if err := os.WriteFile(filepath.Join(dir, exeName), []byte("test"), 0755); err != nil {
		t.Fatal(err)
	}
	r := &Runner{GameInfo: &detector.GameInfo{RootDir: t.TempDir(), LibDir: libDir, HasLib: true, RenPyVersion: 8}}
	if _, _, _, err := r.findPython(); err == nil {
		t.Fatal("Ren'Py 8 must not silently select Python 2 when Python 3 is missing")
	}
}

func TestFindPythonRejectsAmbiguousMixedRuntimesWhenVersionUnknown(t *testing.T) {
	libDir := t.TempDir()
	prefix := "linux"
	if runtime.GOOS == "windows" {
		prefix = "windows"
	} else if runtime.GOOS == "darwin" {
		prefix = "mac"
	}
	bitness := pythonBitness(runtime.GOOS, runtime.GOARCH)
	for _, name := range []string{
		"py2-" + prefix + "-" + bitness,
		"py3-" + prefix + "-" + bitness,
	} {
		dir := filepath.Join(libDir, name)
		if err := os.MkdirAll(dir, 0755); err != nil {
			t.Fatal(err)
		}
		exeName := "python"
		if runtime.GOOS == "windows" {
			exeName = "python.exe"
		}
		if err := os.WriteFile(filepath.Join(dir, exeName), []byte("test"), 0755); err != nil {
			t.Fatal(err)
		}
	}
	r := &Runner{GameInfo: &detector.GameInfo{RootDir: t.TempDir(), LibDir: libDir, HasLib: true, RenPyVersion: 0}}
	if _, _, _, err := r.findPython(); err == nil || !strings.Contains(err.Error(), "無法確認 Ren'Py 版本") {
		t.Fatalf("expected ambiguous runtime error, got %v", err)
	}
}

func writePortableTestEngine(t *testing.T, body string) string {
	t.Helper()
	if runtime.GOOS == "windows" {
		t.Skip("shell-based fake decoder is used only on Unix CI")
	}
	path := filepath.Join(t.TempDir(), "fake-rpycdec")
	if err := os.WriteFile(path, []byte("#!/bin/sh\nset -eu\n[ \"${2:-}\" = \"-c\" ] && exit 0\n"+body+"\n"), 0755); err != nil {
		t.Fatal(err)
	}
	return path
}

func TestPortableDecoderSuccessCreatesOutputWithoutGamePython(t *testing.T) {
	engine := writePortableTestEngine(t, `input="$3"
outdir="$5"
name=$(basename "${input%.rpyc}")
output="$outdir/$name.rpy"
printf 'label portable_test:\n    pass\n' > "$output"
exit 0`)
	t.Setenv("UNREN_RPYCDEC", engine)
	root := t.TempDir()
	gameDir := filepath.Join(root, "game")
	if err := os.MkdirAll(gameDir, 0755); err != nil {
		t.Fatal(err)
	}
	rpyc := filepath.Join(gameDir, "script.rpyc")
	if err := os.WriteFile(rpyc, []byte("compiled"), 0644); err != nil {
		t.Fatal(err)
	}

	r := &Runner{GameInfo: &detector.GameInfo{RootDir: root, GameDir: gameDir}}
	success, skipped, failed, succeeded, err := r.DecompileAllRPYCWithFiles()
	if err != nil {
		t.Fatal(err)
	}
	if success != 1 || skipped != 0 || failed != 0 || len(succeeded) != 1 || succeeded[0] != rpyc {
		t.Fatalf("unexpected result: success=%d skipped=%d failed=%d succeeded=%v", success, skipped, failed, succeeded)
	}
	output, err := os.ReadFile(filepath.Join(gameDir, "script.rpy"))
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(output), "portable_test") {
		t.Fatalf("unexpected portable output: %q", output)
	}
	if _, err := os.Stat(rpyc); err != nil {
		t.Fatalf("original RPYC was not retained: %v", err)
	}
}

func TestPortableDecoderFailureRemovesOnlyPartialOutput(t *testing.T) {
	engine := writePortableTestEngine(t, `input="$3"
outdir="$5"
name=$(basename "${input%.rpyc}")
output="$outdir/$name.rpy"
printf 'partial' > "$output"
exit 7`)
	t.Setenv("UNREN_RPYCDEC", engine)
	root := t.TempDir()
	gameDir := filepath.Join(root, "game")
	if err := os.MkdirAll(gameDir, 0755); err != nil {
		t.Fatal(err)
	}
	rpyc := filepath.Join(gameDir, "script.rpyc")
	if err := os.WriteFile(rpyc, []byte("compiled"), 0644); err != nil {
		t.Fatal(err)
	}

	r := &Runner{GameInfo: &detector.GameInfo{RootDir: root, GameDir: gameDir}}
	success, skipped, failed, succeeded, err := r.DecompileAllRPYCWithFiles()
	if err != nil {
		t.Fatal(err)
	}
	if success != 0 || skipped != 0 || failed != 1 || len(succeeded) != 0 {
		t.Fatalf("unexpected result: success=%d skipped=%d failed=%d succeeded=%v", success, skipped, failed, succeeded)
	}
	if _, err := os.Stat(filepath.Join(gameDir, "script.rpy")); !os.IsNotExist(err) {
		t.Fatalf("partial output should be removed, stat error=%v", err)
	}
	if _, err := os.Stat(rpyc); err != nil {
		t.Fatalf("original RPYC was not retained: %v", err)
	}
}

func TestPortableDecoderDoesNotOverwriteExistingRPY(t *testing.T) {
	marker := filepath.Join(t.TempDir(), "invoked.txt")
	engine := writePortableTestEngine(t, `printf 'invoked' > "$UNREN_RPYCDEC_MARKER"
exit 0`)
	t.Setenv("UNREN_RPYCDEC", engine)
	t.Setenv("UNREN_RPYCDEC_MARKER", marker)
	root := t.TempDir()
	gameDir := filepath.Join(root, "game")
	if err := os.MkdirAll(gameDir, 0755); err != nil {
		t.Fatal(err)
	}
	rpyc := filepath.Join(gameDir, "script.rpyc")
	rpy := filepath.Join(gameDir, "script.rpy")
	if err := os.WriteFile(rpyc, []byte("compiled"), 0644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(rpy, []byte("keep"), 0644); err != nil {
		t.Fatal(err)
	}

	r := &Runner{GameInfo: &detector.GameInfo{RootDir: root, GameDir: gameDir}}
	success, skipped, failed, succeeded, err := r.DecompileAllRPYCWithFiles()
	if err != nil {
		t.Fatal(err)
	}
	if success != 0 || skipped != 1 || failed != 0 || len(succeeded) != 0 {
		t.Fatalf("unexpected result: success=%d skipped=%d failed=%d succeeded=%v", success, skipped, failed, succeeded)
	}
	data, err := os.ReadFile(rpy)
	if err != nil || string(data) != "keep" {
		t.Fatalf("existing RPY was changed: data=%q err=%v", data, err)
	}
	if _, err := os.Stat(marker); !os.IsNotExist(err) {
		t.Fatalf("portable decoder should not be invoked for existing output; stat error=%v", err)
	}
}

func TestFindPythonPrefersPython3ForRenPy8(t *testing.T) {
	libDir := t.TempDir()
	prefix := "linux"
	if runtime.GOOS == "windows" {
		prefix = "windows"
	} else if runtime.GOOS == "darwin" {
		prefix = "mac"
	}
	bitness := pythonBitness(runtime.GOOS, runtime.GOARCH)
	py2Dir := filepath.Join(libDir, "py2-"+prefix+"-"+bitness)
	py3Dir := filepath.Join(libDir, "py3-"+prefix+"-"+bitness)
	for _, dir := range []string{py2Dir, py3Dir} {
		if err := os.MkdirAll(dir, 0755); err != nil {
			t.Fatal(err)
		}
		name := "python"
		if runtime.GOOS == "windows" {
			name = "python.exe"
		}
		if err := os.WriteFile(filepath.Join(dir, name), []byte("test"), 0755); err != nil {
			t.Fatal(err)
		}
	}
	r := &Runner{GameInfo: &detector.GameInfo{RootDir: t.TempDir(), LibDir: libDir, HasLib: true, RenPyVersion: 8}}
	got, _, isPy3, err := r.findPython()
	if err != nil {
		t.Fatal(err)
	}
	if !isPy3 || filepath.Dir(got) != py3Dir {
		t.Fatalf("Ren'Py 8 selected wrong runtime: path=%q isPython3=%v", got, isPy3)
	}
}

func TestPortableDecoderCannotOverwriteOutputCreatedDuringDecode(t *testing.T) {
	engine := writePortableTestEngine(t, `input="$3"
outdir="$5"
name=$(basename "${input%.rpyc}")
output="$outdir/$name.rpy"
printf 'decoder output' > "$output"
printf 'concurrent user output' > "${input%.rpyc}.rpy"
exit 0`)
	t.Setenv("UNREN_RPYCDEC", engine)
	root := t.TempDir()
	gameDir := filepath.Join(root, "game")
	if err := os.MkdirAll(gameDir, 0755); err != nil {
		t.Fatal(err)
	}
	rpyc := filepath.Join(gameDir, "race.rpyc")
	if err := os.WriteFile(rpyc, []byte("compiled"), 0644); err != nil {
		t.Fatal(err)
	}

	r := &Runner{GameInfo: &detector.GameInfo{RootDir: root, GameDir: gameDir}}
	success, skipped, failed, _, err := r.DecompileAllRPYCWithFiles()
	if err != nil {
		t.Fatal(err)
	}
	if success != 0 || skipped != 0 || failed != 1 {
		t.Fatalf("unexpected result: success=%d skipped=%d failed=%d", success, skipped, failed)
	}
	content, err := os.ReadFile(filepath.Join(gameDir, "race.rpy"))
	if err != nil || string(content) != "concurrent user output" {
		t.Fatalf("concurrent output was overwritten: content=%q err=%v", content, err)
	}
}

func TestPortableDecoderMapsRPYMCToRPYM(t *testing.T) {
	engine := writePortableTestEngine(t, `input="$3"
outdir="$5"
name=$(basename "${input%.*}")
printf 'init -1 python:\n    pass\n' > "$outdir/$name.rpy"
exit 0`)
	t.Setenv("UNREN_RPYCDEC", engine)
	root := t.TempDir()
	gameDir := filepath.Join(root, "game")
	if err := os.MkdirAll(gameDir, 0755); err != nil {
		t.Fatal(err)
	}
	source := filepath.Join(gameDir, "module.rpymc")
	if err := os.WriteFile(source, []byte("compiled module"), 0644); err != nil {
		t.Fatal(err)
	}

	r := &Runner{GameInfo: &detector.GameInfo{RootDir: root, GameDir: gameDir}}
	success, skipped, failed, succeeded, err := r.DecompileAllRPYCWithFiles()
	if err != nil {
		t.Fatal(err)
	}
	if success != 1 || skipped != 0 || failed != 0 || len(succeeded) != 1 || succeeded[0] != source {
		t.Fatalf("unexpected result: success=%d skipped=%d failed=%d succeeded=%#v", success, skipped, failed, succeeded)
	}
	output, err := os.ReadFile(filepath.Join(gameDir, "module.rpym"))
	if err != nil {
		t.Fatalf("expected .rpym output: %v", err)
	}
	if len(output) == 0 {
		t.Fatal(".rpym output should not be empty")
	}
	if _, err := os.Stat(filepath.Join(gameDir, "module.rpy")); !os.IsNotExist(err) {
		t.Fatalf("unexpected .rpy output for .rpymc input: %v", err)
	}
}

func TestPortableDecoderRejectsEmptyOutput(t *testing.T) {
	engine := writePortableTestEngine(t, `input="$3"
outdir="$5"
name=$(basename "${input%.rpyc}")
: > "$outdir/$name.rpy"
exit 0`)
	t.Setenv("UNREN_RPYCDEC", engine)
	root := t.TempDir()
	gameDir := filepath.Join(root, "game")
	if err := os.MkdirAll(gameDir, 0755); err != nil {
		t.Fatal(err)
	}
	source := filepath.Join(gameDir, "empty.rpyc")
	if err := os.WriteFile(source, []byte("compiled"), 0644); err != nil {
		t.Fatal(err)
	}

	r := &Runner{GameInfo: &detector.GameInfo{RootDir: root, GameDir: gameDir}}
	success, skipped, failed, succeeded, err := r.DecompileAllRPYCWithFiles()
	if err != nil {
		t.Fatal(err)
	}
	if success != 0 || skipped != 0 || failed != 1 || len(succeeded) != 0 {
		t.Fatalf("empty decoder result must fail: success=%d skipped=%d failed=%d succeeded=%#v", success, skipped, failed, succeeded)
	}
	if _, err := os.Lstat(filepath.Join(gameDir, "empty.rpy")); !os.IsNotExist(err) {
		t.Fatalf("empty output must not be installed: %v", err)
	}
	if _, err := os.Stat(source); err != nil {
		t.Fatalf("original RPYC must be preserved: %v", err)
	}
}
