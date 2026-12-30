package main

import (
	"bufio"
	"strings"
	"testing"

	"github.com/unren/unren-go/detector"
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
		"2) 顯示完整說明",
		"10) TL 語言切換器",
		"11) 將桌面存檔與 persistent 資料改用 game/saves",
		"便攜式 rpycdec",
		"RPA 解包同樣優先使用遊戲內建 Python",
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

func TestWriteDetailedHelpUsesIndentedParagraphsAndSectionSpacing(t *testing.T) {
	var output strings.Builder
	writeDetailedHelp(&output)
	got := output.String()

	if !strings.Contains(got, "【目前目錄與復原選項】\n\n　　未指定遊戲目錄時") {
		t.Fatal("help should separate section headings from indented Chinese paragraphs")
	}
	if !strings.Contains(got, "便攜式 rpycdec") || !strings.Contains(got, "還原結果較忠實") {
		t.Fatal("help paragraph should preserve the complete information")
	}
	if strings.Contains(got, "程式會先檢查目前所在目錄。若該目錄不是有效的 Ren'Py 遊戲，便會顯示\n") {
		t.Fatal("help should not retain the previous arbitrary hard-coded line break")
	}
	if !strings.Contains(got, "-c                 --clean 的簡短寫法。\n\n【命令列範例】") {
		t.Fatal("command-line options and examples should be separated as distinct sections")
	}
	if !strings.Contains(got, "--all --clean /path/to/game\n\n【檔案保護】") {
		t.Fatal("command examples and file-protection notes should be separated")
	}
}

func TestWriteWrappedTextRespectsChineseDisplayWidth(t *testing.T) {
	var output strings.Builder
	longParagraph := strings.Repeat("這是一段用來測試中文段落自動換行的內容，並確認標點符號會留在前一行。", 4)
	writeWrappedText(&output, longParagraph, "　　", "　　")

	lines := strings.Split(strings.TrimSuffix(output.String(), "\n"), "\n")
	if len(lines) < 3 {
		t.Fatalf("expected long Chinese content to wrap across multiple lines, got %d", len(lines))
	}
	for i, line := range lines {
		if got := displayWidth(line); got > helpLineWidth+2 {
			t.Errorf("line %d is too wide: %d columns (%q)", i+1, got, line)
		}
		trimmed := strings.TrimLeft(line, " 　")
		if trimmed != "" && strings.ContainsRune("，。；：！？、」』）】〉》〕］｝％", []rune(trimmed)[0]) {
			t.Errorf("line %d starts with closing punctuation: %q", i+1, line)
		}
	}
}

func TestWriteDetectionErrorSeparatesMessageAndWindowsPath(t *testing.T) {
	const gamePath = `D:\zooOOOOLD\遊戲\____Renpy______工具\GO版`
	var output strings.Builder
	writeDetectionError(&output, &detector.GameNotFoundError{Dir: gamePath})
	got := output.String()

	if !strings.Contains(got, "指定的目錄中找不到 Ren'Py 遊戲。") {
		t.Fatal("missing clear game-not-found explanation")
	}
	if !strings.Contains(got, "檢查目錄：\n　　　　"+gamePath) {
		t.Fatalf("game path should appear on its own indented line: %q", got)
	}
	if strings.Contains(got, "失敗：在以下目錄中找不到") {
		t.Fatal("old inline error layout should not be present")
	}
}
