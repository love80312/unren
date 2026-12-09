package runner

import (
	"io"
	"os"
	"path/filepath"
	"runtime"
	"testing"

	"github.com/unren/unren-go/detector"
)

// TestWindowsPortableDecoderIntegration runs the actual Go runner against the
// real PyInstaller decoder and a repository RPYC sample. The Windows Actions
// job supplies UNREN_RPYCDEC so this verifies discovery, process invocation,
// staging, validation, and final output installation together.
func TestWindowsPortableDecoderIntegration(t *testing.T) {
	if runtime.GOOS != "windows" {
		t.Skip("native Windows integration test")
	}
	decoder := os.Getenv("UNREN_RPYCDEC")
	if decoder == "" {
		t.Skip("UNREN_RPYCDEC is not set")
	}
	if info, err := os.Stat(decoder); err != nil || !info.Mode().IsRegular() {
		t.Fatalf("portable decoder is unavailable: %q (%v)", decoder, err)
	}

	sample := filepath.Join("..", "未能解", "script.rpyc")
	source, err := os.Open(sample)
	if err != nil {
		t.Fatalf("open repository RPYC sample: %v", err)
	}
	defer source.Close()

	root := t.TempDir()
	gameDir := filepath.Join(root, "game")
	if err := os.MkdirAll(gameDir, 0755); err != nil {
		t.Fatal(err)
	}
	copySample := func(destinationPath string) {
		destination, err := os.Create(destinationPath)
		if err != nil {
			t.Fatal(err)
		}
		if _, err := source.Seek(0, io.SeekStart); err != nil {
			_ = destination.Close()
			t.Fatal(err)
		}
		if _, err := io.Copy(destination, source); err != nil {
			_ = destination.Close()
			t.Fatal(err)
		}
		if err := destination.Close(); err != nil {
			t.Fatal(err)
		}
	}
	rpycPath := filepath.Join(gameDir, "script.rpyc")
	rpymcPath := filepath.Join(gameDir, "module.rpymc")
	copySample(rpycPath)
	copySample(rpymcPath)

	t.Setenv("UNREN_RPYCDEC", decoder)
	r, err := NewRunner(&detector.GameInfo{RootDir: root, GameDir: gameDir})
	if err != nil {
		t.Fatalf("NewRunner failed without a game Python runtime: %v", err)
	}
	if r.HasGamePython() {
		t.Fatal("test fixture should not contain a game Python runtime")
	}
	if !r.HasPortableRPYCDecoder() {
		t.Fatal("runner did not discover the supplied portable decoder")
	}

	success, skipped, failed, succeeded, err := r.DecompileAllRPYCWithFiles()
	if err != nil {
		t.Fatalf("batch decompilation returned an error: %v", err)
	}
	if success != 2 || skipped != 0 || failed != 0 || len(succeeded) != 2 {
		t.Fatalf("unexpected counts: success=%d skipped=%d failed=%d succeeded=%#v", success, skipped, failed, succeeded)
	}
	for _, outputName := range []string{"script.rpy", "module.rpym"} {
		outputPath := filepath.Join(gameDir, outputName)
		info, err := os.Stat(outputPath)
		if err != nil {
			t.Fatalf("expected decompiled output %s: %v", outputName, err)
		}
		if !info.Mode().IsRegular() || info.Size() <= 0 {
			t.Fatalf("decompiled output %s is not a non-empty regular file: mode=%v size=%d", outputName, info.Mode(), info.Size())
		}
	}
	for _, sourcePath := range []string{rpycPath, rpymcPath} {
		if _, err := os.Stat(sourcePath); err != nil {
			t.Fatalf("original compiled source must be preserved: %s: %v", filepath.Base(sourcePath), err)
		}
	}
}
