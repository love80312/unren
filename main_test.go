package main

import (
	"bufio"
	"strings"
	"testing"
)

func TestValidateCleanOptionsRequiresAProcessingAction(t *testing.T) {
	if err := validateCleanOptions(true, false, false, false); err == nil {
		t.Fatal("--clean without an extraction or decompilation action must be rejected")
	}
}

func TestValidateCleanOptionsAcceptsProcessingActions(t *testing.T) {
	cases := []struct {
		name      string
		extract   bool
		decompile bool
		all       bool
	}{
		{name: "extract", extract: true},
		{name: "decompile", decompile: true},
		{name: "all", all: true},
		{name: "extract and decompile", extract: true, decompile: true},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if err := validateCleanOptions(true, tc.extract, tc.decompile, tc.all); err != nil {
				t.Fatalf("valid clean combination rejected: %v", err)
			}
		})
	}
}

func TestValidateCleanOptionsDoesNotRestrictNormalOperations(t *testing.T) {
	if err := validateCleanOptions(false, false, false, false); err != nil {
		t.Fatalf("normal interactive mode should remain valid: %v", err)
	}
	if err := validateCleanOptions(false, false, true, false); err != nil {
		t.Fatalf("decompile without cleanup should remain valid: %v", err)
	}
}

func TestReadInputLineHandlesEOFWithoutNewline(t *testing.T) {
	reader := bufio.NewReader(strings.NewReader("3"))
	value, eof := readInputLine(reader)
	if value != "3" || !eof {
		t.Fatalf("readInputLine() = (%q, %v), want (3, true)", value, eof)
	}
}

func TestReadInputLineHandlesEmptyEOF(t *testing.T) {
	reader := bufio.NewReader(strings.NewReader(""))
	value, eof := readInputLine(reader)
	if value != "" || !eof {
		t.Fatalf("readInputLine() = (%q, %v), want (empty, true)", value, eof)
	}
}

func TestWriteDetailedHelpIncludesRecoveryMenuAndCurrentFeatures(t *testing.T) {
	var output strings.Builder
	writeDetailedHelp(&output)
	got := output.String()

	for _, required := range []string{
		"復原選項",
		"2) 顯示本完整說明",
		"10) TL 語言切換器",
		"11) 將桌面存檔與 persistent 資料改用 game/saves",
		"便攜式 rpycdec",
		"RPA 解包仍需要遊戲內建 Python",
		"Windows x64",
		"macOS Apple Silicon ARM64",
		"UNREN_RPYCDEC",
		"--clean 必須搭配",
	} {
		if !strings.Contains(got, required) {
			t.Errorf("detailed help is missing %q", required)
		}
	}
}
