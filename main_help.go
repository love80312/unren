package main

import (
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"

	"github.com/unren/unren-go/detector"
)

const helpLineWidth = 78

// writeDetailedHelp is shared by -h/--help and the recovery menu's option 2.
// Paragraphs use Chinese first-line indentation and wrap by terminal display
// columns instead of being split at arbitrary source-code line boundaries.
func writeDetailedHelp(w io.Writer) {
	program := filepath.Base(os.Args[0])
	if program == "" || program == "." {
		program = "unren-go"
	}

	fmt.Fprintf(w, "UnRen-Go v%s\n", version)
	fmt.Fprintf(w, "用法：%s [選項] [遊戲目錄]\n\n", program)

	writeHeading(w, "目前目錄與復原選項")
	writeParagraph(w, "未指定遊戲目錄時，程式會先檢查目前所在目錄。若該目錄不是有效的 Ren'Py 遊戲，便會顯示下列復原選項：")
	writeNumberedItem(w, "1)", "瀏覽並選擇遊戲目錄")
	writeNumberedItem(w, "2)", "顯示完整說明")
	writeNumberedItem(w, "3)", "離開程式")
	fmt.Fprintln(w)
	writeParagraph(w, "你也可以直接貼上遊戲資料夾路徑，或在啟動程式時將遊戲路徑作為參數傳入。")

	writeHeading(w, "互動選單")
	writeNumberedItem(w, "1)", "解包 game/ 資料夾內的 RPA 壓縮檔。")
	writeNumberedItem(w, "2)", "反編譯 game/ 資料夾內的 .rpyc／.rpymc，並輸出為 .rpy／.rpym 原始碼。")
	writeNumberedItem(w, "3)", "依序執行選項 1 與 2，也就是先解包，再反編譯。")
	writeNumberedItem(w, "4)", "執行選項 1、2，再套用選項 6 至 9 的便利功能。")
	writeNumberedItem(w, "5)", "套用全部便利功能，也就是選項 6 至 9。")
	writeNumberedItem(w, "6)", "啟用開發者主控台（SHIFT+O）與開發者選單（SHIFT+D）。")
	writeNumberedItem(w, "7)", "啟用快速存檔（F5）與快速讀檔（F9）。")
	writeNumberedItem(w, "8)", "強制啟用略過未讀內容。")
	writeNumberedItem(w, "9)", "延伸回滾功能，並啟用滑鼠滾輪對話操作。")
	writeNumberedItem(w, "10)", "TL 語言切換器。僅適用於已確認為 Ren'Py 7.x／8.x 的遊戲；切換器只在主選單顯示，按 F6 開啟。")
	writeNumberedItem(w, "11)", "將桌面存檔與 persistent 資料改用 game/saves。既有的 AppData 存檔不會自動搬移或刪除，而且遊戲資料夾必須具有寫入權限。")
	fmt.Fprintln(w)
	writeParagraph(w, "注意：選項 10 與 11 只能從互動選單執行，不包含在選項 4、5 或 --all。")

	writeHeading(w, "反編譯引擎與 Python 需求")
	writeParagraph(w, "反編譯 RPYC／RPYMC 時，程式會優先使用與 unren-go 放在同一資料夾的便攜式 rpycdec。它內含獨立執行環境，不需要另外安裝系統 Python，也不需要遊戲內建 Python。")
	writeParagraph(w, "如需指定其他解碼器位置，可使用 UNREN_RPYCDEC 環境變數。若 rpycdec 不可用或反編譯失敗，程式才會逐檔嘗試 bundled unrpyc 備援。")
	writeParagraph(w, "unrpyc 備援需要遊戲內建且版本相容的 Python：Ren'Py 7 通常使用 Python 2.7；Ren'Py 8 則使用 Python 3.9 或更新版本。")
	writeParagraph(w, "若同時找到 Python 2 與 Python 3，卻沒有可確認的 Ren'Py 版本資訊，程式不會任意挑選直譯器。RPA 解包仍需要遊戲內建 Python；rpycdec 只處理 RPYC／RPYMC，不負責 RPA 解包。")

	writeHeading(w, "便攜式 ZIP 平台")
	writeParagraph(w, "目前提供 Windows x64／ARM64、Linux x64／ARM64、macOS Intel x64，以及 macOS Apple Silicon ARM64。每個平台的 ZIP 都包含相互配對的 unren-go 與 rpycdec。")
	writeParagraph(w, "兩個執行檔必須放在同一資料夾，不可混用不同平台或不同 ZIP 的執行檔。Linux／macOS 若無法執行，請對兩個檔案設定執行權限（chmod +x）；預編譯套件不需要安裝 Go。")

	writeHeading(w, "命令列選項")
	writeOptionItem(w, "-h, --help", "顯示本說明。")
	writeOptionItem(w, "-v, --version", "顯示應用程式版本。")
	writeOptionItem(w, "-e, --extract", "解包 RPA；需要遊戲內建 Python。")
	writeOptionItem(w, "-d, --decompile", "反編譯 RPYC／RPYMC，並優先使用便攜式 rpycdec。")
	writeOptionItem(w, "-a, --all", "解包、反編譯，再套用選項 6 至 9。")
	writeOptionItem(w, "-j, --jobs N", "同時反編譯的檔案數，1～8，預設 2；遇到資源不足時改用 1。")
	writeOptionItem(w, "--console", "啟用開發者主控台與選單。")
	writeOptionItem(w, "--quicksave", "啟用 F5／F9 快速存檔與讀檔。")
	writeOptionItem(w, "--skip", "強制啟用略過未讀內容。")
	writeOptionItem(w, "--rollback", "啟用延伸回滾與滑鼠滾輪對話操作。")
	writeOptionItem(w, "--clean", "作業成功後，刪除符合條件的原始檔案。")
	writeOptionItem(w, "-c", "--clean 的簡短寫法。")
	fmt.Fprintln(w)

	writeHeading(w, "命令列範例")
	writeCodeLine(w, program+" -e /path/to/game")
	writeCodeLine(w, program+" -d /path/to/game")
	writeCodeLine(w, program+" -e -d /path/to/game")
	writeCodeLine(w, program+" --all /path/to/game")
	writeCodeLine(w, program+" --all --clean /path/to/game")
	fmt.Fprintln(w)

	writeHeading(w, "檔案保護")
	writeParagraph(w, "若 .rpy／.rpym 輸出檔已經存在，程式不會覆寫；原始 .rpyc／.rpymc 預設也會保留。")
	writeParagraph(w, "--clean 必須搭配 --extract、--decompile 或 --all 使用。只有符合清理條件，而且已成功處理的來源檔才會刪除。若同名散檔的內容與封包內不同，該 RPA 會保留。作業失敗時，畫面訊息會存到遊戲目錄的 unren.log。")
	writeParagraph(w, "未指定 --clean 時，程式不會刪除原始 RPA、RPYC 或 RPYMC 檔案。")
}

// writeDetectionError prints the cause and inspected path as separate Chinese
// paragraphs. In particular, a long Windows path is never attached to the
// sentence that describes the detection failure.
func writeDetectionError(w io.Writer, err error) {
	writeHeading(w, "錯誤")
	var notFound *detector.GameNotFoundError
	if errors.As(err, &notFound) {
		writeParagraph(w, "指定的目錄中找不到 Ren'Py 遊戲。")
		writeWrappedText(w, "檢查目錄：", "　　", "　　")
		writeWrappedText(w, notFound.Dir, "　　　　", "　　　　")
		fmt.Fprintln(w)
		return
	}
	writeParagraph(w, "遊戲偵測或檔案掃描失敗。")
	writeParagraph(w, "原因："+err.Error())
}

func writeHeading(w io.Writer, heading string) {
	fmt.Fprintf(w, "【%s】\n\n", heading)
}

func writeParagraph(w io.Writer, paragraph string) {
	writeWrappedText(w, paragraph, "　　", "　　")
	fmt.Fprintln(w)
}

func writeNumberedItem(w io.Writer, number, content string) {
	prefix := "　　" + number + " "
	continuation := strings.Repeat(" ", displayWidth(prefix))
	writeWrappedText(w, content, prefix, continuation)
}

func writeOptionItem(w io.Writer, option, description string) {
	prefix := fmt.Sprintf("  %-17s  ", option)
	continuation := strings.Repeat(" ", displayWidth(prefix))
	writeWrappedText(w, description, prefix, continuation)
}

func writeCodeLine(w io.Writer, code string) {
	writeWrappedText(w, code, "    ", "    ")
}

// writeWrappedText wraps at punctuation, separators, and whitespace where
// possible. Chinese and full-width characters count as two terminal columns;
// ASCII characters count as one. A small allowance keeps closing punctuation
// attached to the preceding line instead of starting a new line by itself.
func writeWrappedText(w io.Writer, text, firstPrefix, continuationPrefix string) {
	remaining := []rune(strings.TrimSpace(text))
	prefix := firstPrefix
	if len(remaining) == 0 {
		fmt.Fprintln(w, prefix)
		return
	}

	for len(remaining) > 0 {
		for len(remaining) > 0 && remaining[0] == ' ' {
			remaining = remaining[1:]
		}
		if len(remaining) == 0 {
			break
		}

		available := helpLineWidth - displayWidth(prefix)
		if available < 1 {
			available = 1
		}

		used := 0
		end := 0
		lastPreferredBreak := 0
		for end < len(remaining) {
			width := runeDisplayWidth(remaining[end])
			if used+width > available {
				break
			}
			used += width
			end++
			if preferredBreakAfter(remaining[end-1]) {
				lastPreferredBreak = end
			}
		}

		if end == len(remaining) {
			fmt.Fprintln(w, prefix+strings.TrimRight(string(remaining), " "))
			break
		}
		if lastPreferredBreak > 0 && displayWidth(string(remaining[:lastPreferredBreak])) >= available*2/3 {
			end = lastPreferredBreak
		}
		if end == 0 {
			end = 1
		}

		// Do not leave a closing punctuation mark at the beginning of the
		// next line merely because it exceeds the nominal width by two cells.
		if end < len(remaining) && isClosingPunctuation(remaining[end]) {
			lineWidth := displayWidth(string(remaining[:end]))
			if lineWidth+runeDisplayWidth(remaining[end]) <= available+2 {
				end++
			}
		}

		fmt.Fprintln(w, prefix+strings.TrimRight(string(remaining[:end]), " "))
		remaining = remaining[end:]
		prefix = continuationPrefix
	}
}

func displayWidth(value string) int {
	width := 0
	for _, r := range value {
		width += runeDisplayWidth(r)
	}
	return width
}

func runeDisplayWidth(r rune) int {
	if r == 0 || r == '\n' || r == '\r' || r == '\u200d' || r == '\ufe0f' {
		return 0
	}
	if r >= 0x1100 && r <= 0x115f ||
		r == 0x3000 || r == 0x2329 || r == 0x232a ||
		r >= 0x2e80 && r <= 0xa4cf ||
		r >= 0xac00 && r <= 0xd7a3 ||
		r >= 0xf900 && r <= 0xfaff ||
		r >= 0xfe10 && r <= 0xfe6f ||
		r >= 0xff01 && r <= 0xff60 ||
		r >= 0xffe0 && r <= 0xffe6 ||
		r >= 0x1f300 && r <= 0x1faff ||
		r >= 0x20000 && r <= 0x3fffd {
		return 2
	}
	return 1
}

func preferredBreakAfter(r rune) bool {
	switch r {
	case ' ', '\t', ',', '.', ';', ':', '/', '\\', '，', '。', '；', '：', '！', '？', '、':
		return true
	default:
		return false
	}
}

func isClosingPunctuation(r rune) bool {
	switch r {
	case '，', '。', '；', '：', '！', '？', '、', '」', '』', '）', '】', '〉', '》', '〕', '］', '｝', '％', ',', '.', ';', ':', '!', '?', ')', ']':
		return true
	default:
		return false
	}
}
