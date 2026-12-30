// UnRen-Go: Cross-platform Ren'Py game utility
// Ported from the original UnRen Windows batch script
package main

import (
	"bufio"
	"errors"
	"flag"
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"strings"

	"github.com/unren/unren-go/detector"
	"github.com/unren/unren-go/patcher"
	"github.com/unren/unren-go/runner"
	"github.com/unren/unren-go/utils"
)

// version is replaced at build time with -ldflags "-X main.version=0.0.N".
var version = "0.0.6"

// jobs is the number of scripts decompiled in parallel.
var jobs = 2

var (
	stdinReader = bufio.NewReader(os.Stdin)
	stdinEOF    bool
)

func main() {
	var (
		showVersion bool
		gameDir     string
		extract     bool
		decompile   bool
		console     bool
		quicksave   bool
		skip        bool
		rollback    bool
		all         bool
		clean       bool
	)

	// Keep command-line help and recovery-menu option 2 identical.
	flag.Usage = func() {
		writeDetailedHelp(os.Stderr)
	}

	flag.BoolVar(&showVersion, "version", false, "顯示版本")
	flag.BoolVar(&showVersion, "v", false, "顯示版本（簡短）")
	flag.BoolVar(&extract, "extract", false, "解包 RPA")
	flag.BoolVar(&extract, "e", false, "解包 RPA（簡短）")
	flag.BoolVar(&decompile, "decompile", false, "反編譯 RPYC／RPYMC")
	flag.BoolVar(&decompile, "d", false, "反編譯 RPYC／RPYMC（簡短）")
	flag.BoolVar(&all, "all", false, "執行全部作業")
	flag.BoolVar(&all, "a", false, "執行全部作業（簡短）")
	flag.BoolVar(&console, "console", false, "啟用開發者模式")
	flag.BoolVar(&quicksave, "quicksave", false, "啟用快速存檔")
	flag.BoolVar(&skip, "skip", false, "啟用略過")
	flag.BoolVar(&rollback, "rollback", false, "啟用回滾")
	flag.BoolVar(&clean, "clean", false, "成功後刪除原始檔案")
	flag.BoolVar(&clean, "c", false, "成功後刪除原始檔案（簡短）")
	flag.IntVar(&jobs, "jobs", jobs, "同時反編譯的檔案數（1～8）")
	flag.IntVar(&jobs, "j", jobs, "同時反編譯的檔案數（簡短）")
	flag.Parse()
	if jobs < 1 || jobs > 8 {
		fmt.Fprintln(os.Stderr, "錯誤：--jobs／-j 必須介於 1 到 8")
		os.Exit(2)
	}
	utils.HandleInterrupts()

	if showVersion {
		fmt.Printf("UnRen-Go v%s\n", version)
		return
	}
	if err := validateCleanOptions(clean, extract, decompile, all); err != nil {
		fmt.Fprintln(os.Stderr, "錯誤：", err)
		flag.Usage()
		os.Exit(2)
	}

	if flag.NArg() > 0 {
		gameDir = strings.Trim(flag.Arg(0), "\"'")
	} else {
		gameDir = "."
	}

	automationMode := extract || decompile || console || quicksave || skip || rollback || all
	var game *detector.GameInfo
	for {
		var err error
		game, err = detector.DetectGame(gameDir)
		if err == nil {
			break
		}
		if automationMode {
			fmt.Println()
			writeDetectionError(os.Stdout, err)
			utils.Exit(1)
		}

		utils.ClearTerminal()
		fmt.Println()
		writeDetectionError(os.Stdout, err)
		writeHeading(os.Stdout, "復原選項")
		writeNumberedItem(os.Stdout, "1)", "瀏覽並選擇遊戲目錄")
		writeNumberedItem(os.Stdout, "2)", "顯示完整說明")
		writeNumberedItem(os.Stdout, "3)", "離開程式")
		fmt.Fprintln(os.Stdout)

		option := readInput("請輸入 1～3（或貼上遊戲資料夾路徑）：")
		fmt.Println()
		if stdinEOF && option == "" {
			return
		}

		cleanedPath := strings.Trim(option, "\"'")
		if cleanedPath != "" && utils.DirExists(cleanedPath) {
			gameDir = cleanedPath
			continue
		}
		switch option {
		case "1":
			newDir := browseDirectory(gameDir)
			if newDir != "" {
				gameDir = newDir
				continue
			}
			return
		case "2":
			flag.Usage()
			waitForKey()
			return
		case "3":
			return
		default:
			writeParagraph(os.Stdout, "無效選項："+option)
			writeParagraph(os.Stdout, "請輸入 1、2、3，或貼上有效的遊戲資料夾路徑。")
			if stdinEOF {
				return
			}
		}
	}

	printGameInfo(game)
	if automationMode {
		if all {
			if !handleAllOptions(game, clean) {
				utils.Exit(1)
			}
			return
		}
		ok := true
		if extract {
			if !handleExtractRPA(game, clean) {
				ok = false
			}
			fmt.Println()
		}
		if decompile {
			if !handleDecompileRPYC(game, clean) {
				ok = false
			}
			fmt.Println()
		}
		if console && !handleEnableConsole(game) {
			ok = false
		}
		if quicksave && !handleEnableQuickSave(game) {
			ok = false
		}
		if skip && !handleEnableSkip(game) {
			ok = false
		}
		if rollback && !handleEnableRollback(game) {
			ok = false
		}
		if !ok {
			utils.Exit(1)
		}
		return
	}

	for {
		utils.ClearTerminal()
		printBanner()
		printGameInfo(game)
		printMenu()
		option := readInput("請輸入 1-11（或其他任意鍵離開）：")
		if stdinEOF && option == "" {
			return
		}
		fmt.Println()
		printSeparator()
		fmt.Println()

		operationOK := false
		switch option {
		case "1":
			operationOK = handleExtractRPA(game, false)
		case "2":
			operationOK = handleDecompileRPYC(game, false)
		case "3":
			operationOK = handleExtractAndDecompile(game)
		case "4":
			operationOK = handleAllOptions(game, false)
		case "5":
			operationOK = handleOptionsGroup1(game)
		case "6":
			operationOK = handleEnableConsole(game)
		case "7":
			operationOK = handleEnableQuickSave(game)
		case "8":
			operationOK = handleEnableSkip(game)
		case "9":
			operationOK = handleEnableRollback(game)
		case "10":
			operationOK = handleEnableLanguageSelector(game)
		case "11":
			operationOK = handleEnableGameLocalSaves(game)
		default:
			return
		}

		fmt.Println()
		printSeparator()
		fmt.Println()
		if operationOK {
			fmt.Println("  完成！")
		} else {
			fmt.Println("  ! 部分作業失敗，請檢查上方錯誤訊息。")
		}
		fmt.Println()

		again := readInput("輸入「1」返回選單，或任意鍵離開：")
		if stdinEOF || again != "1" {
			return
		}
		fmt.Println()
	}
}

func validateCleanOptions(clean, extract, decompile, all bool) error {
	if clean && !extract && !decompile && !all {
		return fmt.Errorf("--clean／-c 必須搭配 --extract、--decompile 或 --all 使用")
	}
	return nil
}

func supportsLanguageSelectorVersion(major int) bool {
	return major == 7 || major == 8
}

func printBanner() {
	fmt.Println()
	fmt.Println("     __  __      ____               __          __")
	fmt.Println("    / / / /___  / __ \\___  ____    / /_  ____ _/ /_")
	fmt.Println("   / / / / __ \\/ /_/ / _ \\/ __ \\  / __ \\/ __ `/ __/")
	fmt.Println("  / /_/ / / / / _, _/  __/ / / / / / /_/ / /_/ / /_")
	fmt.Println("  \\____/_/ /_/_/ |_|\\___/_/ /_(_)_.___/\\__,_/\\__/ v" + version)
	fmt.Println("   Ported from Sam's script @ f95zone.to/members/sam.7899/")
	fmt.Println()
	printSeparator()
	fmt.Println()
}

func printSeparator() {
	fmt.Println("  ----------------------------------------------------")
}

func printGameInfo(game *detector.GameInfo) {
	fmt.Printf("  遊戲名稱：         %s\n", game.Name)
	if game.RenPyVersion > 0 {
		fmt.Printf("  Ren'Py 版本：      %d.x (", game.RenPyVersion)
		if game.RenPyVersion >= 8 {
			fmt.Print("Python 3")
		} else {
			fmt.Print("Python 2")
		}
		fmt.Println(")")
	}
	fmt.Printf("  RPA 壓縮檔：       %d 個\n", len(game.RPAFiles))
	fmt.Printf("  RPYC 檔案：        %d 個\n", len(game.RPYCFiles))
	fmt.Printf("  RPYMC 模組：      %d 個\n", len(game.RPYMCFiles))
	fmt.Println()
	printSeparator()
	fmt.Println()
}

func printMenu() {
	fmt.Println("  可用選項：")
	fmt.Println("    1) 解包 RPA 檔案          （位於【game】資料夾）")
	fmt.Println("    2) 反編譯 RPYC／RPYMC 檔案（位於【game】資料夾）")
	fmt.Println("    3) 解包 RPA + 反編譯 RPYC／RPYMC（選項 1+2）")
	fmt.Println("    4) 通通做（解包、反編譯、全部便利功能）")
	fmt.Println("    5) 全部便利功能（選項 6-9）")
	fmt.Println()
	fmt.Println("    6) 啟用開發者模式（主控台／開發者選單）")
	fmt.Println("    7) 啟用快速存檔與快速讀檔（F5／F9）")
	fmt.Println("    8) 強制啟用略過未讀內容")
	fmt.Println("    9) 啟用回滾與滾輪操作")
	fmt.Println("   10) TL 語言切換器（主選單限定；Ren'Py 7/8）")
	fmt.Println("   11) 將存檔位置改為 GAME/saves（單一位置）")
	fmt.Println()
}

func handleExtractRPA(game *detector.GameInfo, clean bool) bool {
	return logged(game.RootDir, "解包 RPA", func() bool { return extractRPAFiles(game, clean) })
}

func extractRPAFiles(game *detector.GameInfo, clean bool) bool {
	if !game.HasRPAFiles() {
		fmt.Println("  沒有找到可解包的 .rpa 檔案。")
		return true
	}

	r, err := runner.NewRunner(game)
	if err != nil {
		fmt.Printf("    ! 無法建立執行環境：%v\n", err)
		return false
	}
	defer r.Cleanup()
	if !r.HasGamePython() && !r.HasPortableRPYCDecoder() {
		fmt.Println("    ! 沒有遊戲 Python，也找不到便攜式 rpycdec，無法解包。")
		return false
	}

	fmt.Println("  正從 RPA 壓縮檔　提取中...")
	fmt.Println()
	// Report a broken interpreter once; each archive then uses the fallback.
	if err := r.CheckPython(); err != nil {
		fmt.Printf("    ! %v\n", err)
		if !r.HasPortableRPYCDecoder() {
			return false
		}
	}
	totalErrors := 0
	keep := map[string]bool{} // archives with members that were not extracted
	for _, rpaPath := range game.RPAFiles {
		if utils.Interrupted() {
			return false
		}
		relPath, _ := filepath.Rel(game.GameDir, rpaPath)
		info, statErr := os.Stat(rpaPath)
		if statErr != nil || info == nil {
			if statErr == nil {
				statErr = fmt.Errorf("無法取得檔案資訊")
			}
			fmt.Printf("    ! 無法讀取檔案資訊 %s：%v\n", relPath, statErr)
			totalErrors++
			continue
		}
		fmt.Printf("    + 正在解包 『%s』 - %s\n", relPath, utils.FormatBytes(info.Size()))
		if err := r.ExtractRPA(rpaPath); errors.Is(err, runner.ErrSkippedExisting) {
			keep[rpaPath] = true
			fmt.Printf("    ! %s：%v\n", relPath, err)
		} else if err != nil {
			fmt.Printf("    ! 解包失敗 %s：%v\n", relPath, err)
			totalErrors++
		}
	}

	fmt.Println()
	if totalErrors > 0 {
		fmt.Printf("  提取完成，共 %d 個錯誤；保留所有原始 RPA。\n", totalErrors)
	} else {
		fmt.Println("  提取完成。")
		if clean && !utils.Interrupted() {
			fmt.Println()
			fmt.Println("  清理 RPA 檔案中...")
			cleaned := 0
			for _, rpaPath := range game.RPAFiles {
				if keep[rpaPath] {
					fmt.Printf("    保留 %s（有內容不同的既有檔案）\n", filepath.Base(rpaPath))
					continue
				}
				if err := os.Remove(rpaPath); err == nil {
					cleaned++
				} else {
					fmt.Printf("    ! 刪除失敗 %s：%v\n", filepath.Base(rpaPath), err)
					totalErrors++
				}
			}
			fmt.Printf("    已刪除 %d 個 .rpa 檔案。\n", cleaned)
		}
	}

	// Refresh both compiled-script lists because extracted archives may add either type.
	var scanErr error
	game.RPYCFiles, scanErr = utils.FindFilesWithExtension(game.GameDir, ".rpyc")
	if scanErr != nil {
		fmt.Printf("    ! 重新掃描 RPYC 檔案失敗：%v\n", scanErr)
		totalErrors++
	}
	game.RPYMCFiles, scanErr = utils.FindFilesWithExtension(game.GameDir, ".rpymc")
	if scanErr != nil {
		fmt.Printf("    ! 重新掃描 RPYMC 檔案失敗：%v\n", scanErr)
		totalErrors++
	}
	return totalErrors == 0
}

func handleDecompileRPYC(game *detector.GameInfo, clean bool) bool {
	return logged(game.RootDir, "反編譯 RPYC", func() bool { return decompileRPYCFiles(game, clean) })
}

func decompileRPYCFiles(game *detector.GameInfo, clean bool) bool {
	if !game.HasRPYCFiles() {
		fmt.Println("  沒有找到可反編譯的 .rpyc／.rpymc 檔案。")
		return true
	}

	fmt.Println("  設定反編譯器中...")
	r, err := runner.NewRunner(game)
	if err != nil {
		fmt.Printf("    ! 無法建立反編譯環境：%v\n", err)
		return false
	}
	defer r.Cleanup()
	r.Jobs = jobs
	if n := runtime.NumCPU(); r.Jobs > n {
		r.Jobs = n
	}

	if r.HasPortableRPYCDecoder() {
		fmt.Println("    優先引擎：便攜式 rpycdec")
	}
	if r.HasGamePython() {
		pyVersion := "Python 2"
		if r.IsPython3 {
			pyVersion = "Python 3"
		}
		fmt.Printf("    備援引擎：遊戲內建 %s／unrpyc\n", pyVersion)
	} else {
		fmt.Println("    備援引擎：未提供遊戲 Python（rpycdec 失敗時不會執行 unrpyc）")
	}
	fmt.Println()
	fmt.Println("  搜尋 RPYC／RPYMC 檔案中...")
	fmt.Println()

	success, skipped, failed, succeededFiles, err := r.DecompileAllRPYCWithFiles()
	if err != nil {
		fmt.Printf("    ! 反編譯錯誤：%v\n", err)
	}

	fmt.Println()
	fmt.Print("  摘要：")
	parts := []string{}
	if success > 0 {
		parts = append(parts, fmt.Sprintf("成功反編譯 %d 個檔案", success))
	}
	if failed > 0 {
		parts = append(parts, fmt.Sprintf("%d 個檔案反編譯失敗", failed))
	}
	if skipped > 0 {
		parts = append(parts, fmt.Sprintf("%d 個檔案已存在，略過", skipped))
	}
	if len(parts) == 0 {
		fmt.Println("未處理任何檔案")
	} else {
		for i, part := range parts {
			if i > 0 {
				fmt.Print("，")
			}
			fmt.Print(part)
		}
		fmt.Println()
	}

	cleanupErrors := 0
	if clean && err == nil && failed == 0 {
		fmt.Println()
		fmt.Println("  清理成功反編譯的 RPYC／RPYMC 檔案中...")
		cleaned := 0
		for _, sourcePath := range succeededFiles {
			if err := os.Remove(sourcePath); err == nil {
				cleaned++
			} else {
				fmt.Printf("    ! 刪除失敗 %s：%v\n", filepath.Base(sourcePath), err)
				cleanupErrors++
			}
		}
		fmt.Printf("    已刪除 %d 個編譯腳本檔案。\n", cleaned)
	} else if clean {
		fmt.Println()
		if failed > 0 {
			fmt.Printf("  ! 因有 %d 個檔案反編譯失敗，略過清理步驟。\n", failed)
		} else {
			fmt.Println("  ! 因反編譯流程發生錯誤，略過清理步驟。")
		}
	}
	return err == nil && failed == 0 && cleanupErrors == 0
}

func handleExtractAndDecompile(game *detector.GameInfo) bool {
	ok := true
	if !handleExtractRPA(game, false) {
		ok = false
	}
	fmt.Println()
	if !handleDecompileRPYC(game, false) {
		ok = false
	}
	return ok
}

func handleEnableConsole(game *detector.GameInfo) bool {
	fmt.Println("  建立開發者模式設定檔...")
	p := patcher.New(game.GameDir, nil)
	if err := p.EnableConsole(); err != nil {
		fmt.Printf("    ! 失敗：%v\n", err)
		return false
	}
	fmt.Println("    + 主控台：SHIFT+O")
	fmt.Println("    + 開發者選單：SHIFT+D")
	return true
}

func handleEnableQuickSave(game *detector.GameInfo) bool {
	fmt.Println("  建立快速存檔／讀檔設定檔...")
	p := patcher.New(game.GameDir, nil)
	if err := p.EnableQuickSave(); err != nil {
		fmt.Printf("    ! 失敗：%v\n", err)
		return false
	}
	fmt.Println("    預設快速鍵：")
	fmt.Println("    + 快速存檔：F5")
	fmt.Println("    + 快速讀檔：F9")
	return true
}

func handleEnableSkip(game *detector.GameInfo) bool {
	fmt.Println("  建立略過設定檔...")
	p := patcher.New(game.GameDir, nil)
	if err := p.EnableSkip(); err != nil {
		fmt.Printf("    ! 失敗：%v\n", err)
		return false
	}
	fmt.Println("    + 現在可使用 TAB 與 CTRL 鍵略過所有文字")
	return true
}

func handleEnableRollback(game *detector.GameInfo) bool {
	fmt.Println("  建立回滾／滾輪設定檔...")
	p := patcher.New(game.GameDir, nil)
	if err := p.EnableRollback(); err != nil {
		fmt.Printf("    ! 失敗：%v\n", err)
		return false
	}
	fmt.Println("    + 滾輪向上：回滾對話")
	fmt.Println("    + 滾輪向下：推進／繼續對話")
	fmt.Println("    + PageUp：回滾對話")
	return true
}

func handleEnableLanguageSelector(game *detector.GameInfo) bool {
	fmt.Println("  建立 TL 語言切換器...")
	languageVersion := detector.ExplicitRenPyVersion(game)
	if !supportsLanguageSelectorVersion(languageVersion) {
		fmt.Println("    ! 無法從版本中繼資料確認 Ren'Py 7.x／8.x；此功能不猜測版本，已略過。")
		return false
	}

	p := patcher.New(game.GameDir, nil)
	if err := p.EnableLanguageSelector(); err != nil {
		fmt.Printf("    ! 失敗：%v\n", err)
		return false
	}
	fmt.Printf("    + 版本中繼資料確認：Ren'Py %d.x\n", languageVersion)
	fmt.Println("    + 語言選擇標籤只在主選單顯示")
	fmt.Println("    + F6 只在主選單開啟語言選單；進入遊戲後停用")
	fmt.Println("    + 自動列出 game/tl/ 內已載入的語言資料夾")
	fmt.Println("    + 不修改原本的 screens.rpy 或 game_menu")
	return true
}

func handleEnableGameLocalSaves(game *detector.GameInfo) bool {
	fmt.Println("  設定單一遊戲內存檔位置...")
	p := patcher.New(game.GameDir, nil)
	if err := p.EnableGameLocalSaves(); err != nil {
		fmt.Printf("    ! 失敗：%v\n", err)
		return false
	}
	fmt.Println("    + 唯一存檔位置：game/saves")
	fmt.Println("    + Ren'Py Sync 與其他額外存檔位置已停用。")
	fmt.Println("    ! 原本 C 槽／AppData 的存檔不會自動搬移或刪除。")
	fmt.Println("    ! 舊版 game/save（單數）資料夾也會保留，不會自動搬移或刪除。")
	fmt.Println("    ! 遊戲目錄必須有寫入權限；唯讀安裝位置可能無法存檔。")
	return true
}

func handleOptionsGroup1(game *detector.GameInfo) bool {
	ok := true
	if !handleEnableConsole(game) {
		ok = false
	}
	fmt.Println()
	if !handleEnableQuickSave(game) {
		ok = false
	}
	fmt.Println()
	if !handleEnableSkip(game) {
		ok = false
	}
	fmt.Println()
	if !handleEnableRollback(game) {
		ok = false
	}
	return ok
}

func handleAllOptions(game *detector.GameInfo, clean bool) bool {
	ok := true
	if !handleExtractRPA(game, clean) {
		ok = false
	}
	fmt.Println()
	if !handleDecompileRPYC(game, clean) {
		ok = false
	}
	fmt.Println()
	if !handleOptionsGroup1(game) {
		ok = false
	}
	return ok
}

func readInputLine(reader *bufio.Reader) (string, bool) {
	input, err := reader.ReadString('\n')
	return strings.TrimSpace(input), err != nil
}

func readInput(prompt string) string {
	fmt.Print("  " + prompt)
	input, reachedEOF := readInputLine(stdinReader)
	if reachedEOF {
		stdinEOF = true
	}
	return input
}

func waitForKey() {
	fmt.Print("            按 Enter 鍵離開...")
	_, reachedEOF := readInputLine(stdinReader)
	if reachedEOF {
		stdinEOF = true
	}
}

// browseDirectory provides an interactive directory picker.
func browseDirectory(startPath string) string {
	currentPath, err := filepath.Abs(startPath)
	if err != nil {
		currentPath, _ = os.Getwd()
	}
	for {
		fmt.Println("  ----------------------------------------------------")
		fmt.Printf("  瀏覽中：%s\n", currentPath)
		fmt.Println("  ----------------------------------------------------")
		dirs, err := listSubdirectories(currentPath)
		if err != nil {
			fmt.Printf("  列出目錄時發生錯誤：%v\n", err)
			waitForKey()
			return ""
		}
		fmt.Println("  [..]  上一層")
		fmt.Println("  [.]   選擇目前目錄")
		fmt.Println()
		for i, dir := range dirs {
			fmt.Printf("  [%d]   %s\n", i+1, dir)
		}
		fmt.Println()
		fmt.Println("  輸入數字瀏覽，'u' 上一層，'s' 選擇，'q' 離開")
		input := readInput("請選擇：")
		if stdinEOF && input == "" {
			return ""
		}
		switch strings.ToLower(input) {
		case "u", "..":
			currentPath = filepath.Dir(currentPath)
		case "s", ".":
			return currentPath
		case "q":
			return ""
		default:
			var selection int
			if _, err := fmt.Sscanf(input, "%d", &selection); err == nil && selection > 0 && selection <= len(dirs) {
				currentPath = filepath.Join(currentPath, dirs[selection-1])
				continue
			}
			fmt.Println("  無效的選擇。")
			if stdinEOF {
				return ""
			}
		}
	}
}

func listSubdirectories(path string) ([]string, error) {
	entries, err := os.ReadDir(path)
	if err != nil {
		return nil, err
	}
	var dirs []string
	for _, entry := range entries {
		if entry.IsDir() {
			dirs = append(dirs, entry.Name())
		}
	}
	return dirs, nil
}
