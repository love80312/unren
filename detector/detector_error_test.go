package detector

import (
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestGameNotFoundErrorPlacesLongPathOnSeparateIndentedLine(t *testing.T) {
	gamePath := filepath.Join(t.TempDir(), "a-long-game-directory-name")
	err := (&GameNotFoundError{Dir: gamePath}).Error()
	lines := strings.Split(err, "\n")
	if len(lines) != 2 {
		t.Fatalf("GameNotFoundError should contain two lines, got %d: %q", len(lines), err)
	}
	if !strings.Contains(lines[0], "找不到 Ren'Py 遊戲") {
		t.Fatalf("first line is missing the error description: %q", lines[0])
	}
	if !strings.HasPrefix(lines[1], "       ") {
		t.Fatalf("path line should be indented: %q", lines[1])
	}
	if !strings.Contains(lines[1], gamePath) {
		t.Fatalf("path line does not contain the requested path: %q", lines[1])
	}
}

func TestDetectGameDoesNotWriteDiagnosticBeforeReturningError(t *testing.T) {
	missing := filepath.Join(t.TempDir(), "not-a-game")
	originalStdout := os.Stdout
	readPipe, writePipe, err := os.Pipe()
	if err != nil {
		t.Fatal(err)
	}
	os.Stdout = writePipe
	_, detectErr := DetectGame(missing)
	os.Stdout = originalStdout
	if closeErr := writePipe.Close(); closeErr != nil {
		t.Fatalf("closing captured stdout writer: %v", closeErr)
	}
	output, readErr := io.ReadAll(readPipe)
	if closeErr := readPipe.Close(); closeErr != nil {
		t.Fatalf("closing captured stdout reader: %v", closeErr)
	}
	if readErr != nil {
		t.Fatalf("reading captured stdout: %v", readErr)
	}
	if detectErr == nil {
		t.Fatal("DetectGame should reject a directory without a game folder")
	}
	if len(output) != 0 {
		t.Fatalf("DetectGame should return an error without writing directly to stdout; got %q", output)
	}
}
