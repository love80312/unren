package main

import (
	"fmt"
	"io"
	"os"
	"path/filepath"
)

// writeDetailedHelp is shared by -h/--help and the recovery menu's option 2.
// Keep this overview synchronized with printMenu and the paired platform builds.
func writeDetailedHelp(w io.Writer) {
	program := filepath.Base(os.Args[0])
	if program == "" || program == "." {
		program = "unren-go"
	}

	fmt.Fprintf(w, "UnRen-Go v%s\n", version)
	fmt.Fprintf(w, "用法：%s [選項] [遊戲目錄]\n\n", program)

	fmt.Fprintln(w, "【目前目錄與復原選項】")
	fmt.Fprintln(w, "  未指定遊戲目錄時，程式會先檢查目前目錄。若不是有效的 Ren'Py 遊戲：")
	fmt.Fprintln(w, "    1) 瀏覽資料夾並選擇遊戲目錄")
	fmt.Fprintln(w, "    2) 顯示本完整說明")
	fmt.Fprintln(w, "    3) 離開程式")
	fmt.Fprintln(w, "  也可以直接貼上遊戲資料夾路徑，或啟動時將路徑當作參數傳入。")
	fmt.Fprintln(w, "")

	fmt.Fprintln(w, "【互動選單】")
	fmt.Fprintln(w, "  1) 解包 game/ 內的 RPA 壓縮檔")
	fmt.Fprintln(w, "  2) 反編譯 game/ 內的 .rpyc／.rpymc，輸出 .rpy／.rpym")
	fmt.Fprintln(w, "  3) 執行選項 1 + 2（解包後再反編譯）")
	fmt.Fprintln(w, "  4) 執行選項 1 + 2，再套用選項 6-9 的便利功能")
	fmt.Fprintln(w, "  5) 套用全部便利功能（選項 6-9）")
	fmt.Fprintln(w, "  6) 啟用開發者主控台（SHIFT+O）與開發者選單（SHIFT+D）")
	fmt.Fprintln(w, "  7) 啟用快速存檔（F5）與快速讀檔（F9）")
	fmt.Fprintln(w, "  8) 強制啟用略過未讀內容")
	fmt.Fprintln(w, "  9) 延伸回滾並啟用滑鼠滾輪對話操作")
	fmt.Fprintln(w, " 10) TL 語言切換器：需要可確認的 Ren'Py 7.x／8.x 版本中繼資料；只在主選單顯示，F6 開啟")
	fmt.Fprintln(w, " 11) 將桌面存檔與 persistent 資料改用 game/saves 單一位置")
	fmt.Fprintln(w, "     舊有 AppData 存檔不會自動搬移或刪除；遊戲資料夾必須可寫入。")
	fmt.Fprintln(w, "")
	fmt.Fprintln(w, "  注意：選項 10、11 僅能從互動選單執行，不包含在選項 4、5 或 --all。")
	fmt.Fprintln(w, "")

	fmt.Fprintln(w, "【反編譯引擎與 Python 需求】")
	fmt.Fprintln(w, "  RPYC／RPYMC 優先使用與 unren-go 放在同一資料夾的便攜式 rpycdec。")
	fmt.Fprintln(w, "  rpycdec 內含自己的執行環境；使用此引擎不需要另外安裝系統 Python，")
	fmt.Fprintln(w, "  也不需要遊戲內建 Python。可透過 UNREN_RPYCDEC 環境變數指定解碼器路徑。")
	fmt.Fprintln(w, "  若 rpycdec 不可用或反編譯失敗，程式才會逐檔嘗試 bundled unrpyc；")
	fmt.Fprintln(w, "  此備援需要遊戲內建且版本相容的 Python。Ren'Py 7 通常使用 Python 2.7，")
	fmt.Fprintln(w, "  Ren'Py 8 使用 Python 3.9 或更新版本。若同時找到 Python 2 與 Python 3，")
	fmt.Fprintln(w, "  但缺少可確認的 Ren'Py 版本資訊，程式不會任意挑選直譯器。")
	fmt.Fprintln(w, "  RPA 解包仍需要遊戲內建 Python；獨立 rpycdec 只負責 RPYC／RPYMC。")
	fmt.Fprintln(w, "")

	fmt.Fprintln(w, "【便攜式 ZIP 平台】")
	fmt.Fprintln(w, "  Windows x64、Windows ARM64、Linux x64、Linux ARM64、macOS Intel x64、macOS Apple Silicon ARM64。")
	fmt.Fprintln(w, "  每個平台 ZIP 都包含配對的 unren-go 與 rpycdec，兩個執行檔必須放在同一資料夾；")
	fmt.Fprintln(w, "  不要混用不同平台或不同 ZIP 的執行檔。Linux／macOS 若無法執行，請對兩個檔案")
	fmt.Fprintln(w, "  設定執行權限（chmod +x）。這些預編譯套件不需要安裝 Go。")
	fmt.Fprintln(w, "")

	fmt.Fprintln(w, "【命令列選項】")
	fmt.Fprintln(w, "  -h, --help       顯示本說明")
	fmt.Fprintln(w, "  -v, --version    顯示版本")
	fmt.Fprintln(w, "  -e, --extract    解包 RPA 壓縮檔（需要遊戲內建 Python）")
	fmt.Fprintln(w, "  -d, --decompile  反編譯 RPYC／RPYMC（優先使用便攜式 rpycdec）")
	fmt.Fprintln(w, "  -a, --all        解包、反編譯，再套用選項 6-9 的便利功能")
	fmt.Fprintln(w, "      --console    啟用開發者主控台／選單")
	fmt.Fprintln(w, "      --quicksave  啟用 F5／F9 快速存檔／讀檔")
	fmt.Fprintln(w, "      --skip       強制啟用略過未讀內容")
	fmt.Fprintln(w, "      --rollback   啟用延伸回滾與滾輪對話操作")
	fmt.Fprintln(w, "      --clean      相應作業成功後，刪除本次成功處理的原始檔案")
	fmt.Fprintln(w, "      -c           --clean 的簡短寫法")
	fmt.Fprintln(w, "")

	fmt.Fprintln(w, "【命令列範例】")
	fmt.Fprintf(w, "  %s -e /path/to/game\n", program)
	fmt.Fprintf(w, "  %s -d /path/to/game\n", program)
	fmt.Fprintf(w, "  %s -e -d /path/to/game\n", program)
	fmt.Fprintf(w, "  %s --all /path/to/game\n", program)
	fmt.Fprintf(w, "  %s --all --clean /path/to/game\n", program)
	fmt.Fprintln(w, "")

	fmt.Fprintln(w, "【檔案保護】")
	fmt.Fprintln(w, "  已存在的 .rpy／.rpym 輸出不會被覆寫；原始 .rpyc／.rpymc 預設保留。")
	fmt.Fprintln(w, "  --clean 必須搭配 --extract、--decompile 或 --all；只有符合清理條件且成功處理的")
	fmt.Fprintln(w, "  來源檔才會刪除。未指定 --clean 時不會刪除原始 RPA／RPYC／RPYMC。")
}
