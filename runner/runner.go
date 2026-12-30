// Package runner provides functionality to execute embedded Python scripts
// using the game's bundled Python interpreter, with a portable RPYC backend
// preferred when it is available beside UnRen-Go.
package runner

import (
	"bytes"
	"errors"
	"fmt"
	"github.com/unren/unren-go/utils"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"sync"

	"github.com/unren/unren-go/detector"
	"github.com/unren/unren-go/files"
)

// Runner manages extraction and execution of embedded Python scripts.
type Runner struct {
	GameInfo  *detector.GameInfo
	TempDir   string
	PythonExe string
	PythonLib string
	IsPython3 bool

	// ownsTempDir is true only when this Runner created TempDir itself.
	// Cleanup must never remove a caller-supplied or game-owned directory.
	ownsTempDir bool
	releaseTemp func()

	// Jobs is the number of scripts decompiled at once; values below 2 mean one.
	Jobs int

	pythonChecked bool
	pythonErr     error
}

// NewRunner creates a runner. For RPYC-only tasks a standalone decoder can
// replace the game's Python runtime; RPA extraction still requires game Python.
func NewRunner(gameInfo *detector.GameInfo) (*Runner, error) {
	if gameInfo == nil {
		return nil, fmt.Errorf("尚未設定遊戲資訊")
	}

	r := &Runner{GameInfo: gameInfo}
	pythonExe, pythonLib, isPy3, err := r.findPython()
	if err != nil {
		if findPortableRPYCDecoder() == "" {
			return nil, err
		}
		// The standalone rpycdec engine is self-contained. Do not represent it
		// as a game Python runtime: RPA extraction and unrpyc fallback still
		// require the actual interpreter bundled with the game.
		return r, nil
	}
	r.PythonExe = pythonExe
	r.PythonLib = pythonLib
	r.IsPython3 = isPy3

	if runtime.GOOS != "windows" && r.PythonExe != "" {
		if info, err := os.Stat(r.PythonExe); err == nil && info.Mode()&0111 == 0 {
			if err := os.Chmod(r.PythonExe, info.Mode()|0111); err != nil {
				return nil, fmt.Errorf("無法設定 Python 執行權限：%w", err)
			}
		}
	}
	return r, nil
}

// HasGamePython reports whether a compatible game-bundled Python interpreter
// was found. It is required for RPA extraction and the unrpyc fallback.
func (r *Runner) HasGamePython() bool {
	return r != nil && r.PythonExe != ""
}

// HasPortableRPYCDecoder reports whether the standalone RPYC backend is
// available to this process.
func (r *Runner) HasPortableRPYCDecoder() bool {
	return r != nil && findPortableRPYCDecoder() != ""
}

// findPython locates the game's bundled Python interpreter. Ren'Py 7 is
// Python 2-based and Ren'Py 8 is Python 3-based, so the detected major version
// determines the preferred runtime instead of always preferring Python 3.
func (r *Runner) findPython() (string, string, bool, error) {
	if r.GameInfo.RootDir == "" {
		return "", "", false, fmt.Errorf("尚未設定遊戲根目錄")
	}
	if !r.GameInfo.HasLib || r.GameInfo.LibDir == "" {
		return "", "", false, fmt.Errorf("找不到 lib 目錄")
	}
	libDir := r.GameInfo.LibDir

	var osPrefix string
	switch runtime.GOOS {
	case "windows":
		osPrefix = "windows"
	case "linux":
		osPrefix = "linux"
	case "darwin":
		osPrefix = "mac"
	default:
		osPrefix = "linux"
	}
	bitness := pythonBitness(runtime.GOOS, runtime.GOARCH)

	if runtime.GOOS == "darwin" {
		macExePath := filepath.Join(filepath.Dir(filepath.Dir(libDir)), "MacOS", "python")
		if _, err := os.Stat(macExePath); err == nil {
			isPy3 := r.GameInfo.RenPyVersion >= 8
			return macExePath, r.findPythonLib(libDir, isPy3), isPy3, nil
		}
	}

	py3Patterns := []string{
		filepath.Join(libDir, fmt.Sprintf("py3-%s-%s", osPrefix, bitness)),
		filepath.Join(libDir, fmt.Sprintf("python3-%s-%s", osPrefix, bitness)),
	}
	py2Patterns := []string{
		filepath.Join(libDir, fmt.Sprintf("py2-%s-%s", osPrefix, bitness)),
		filepath.Join(libDir, fmt.Sprintf("python2-%s-%s", osPrefix, bitness)),
		filepath.Join(libDir, fmt.Sprintf("%s-%s", osPrefix, bitness)), // Legacy
	}

	// If version metadata is unavailable and both runtime families are
	// present, choosing one by directory order can execute the wrong Python
	// major version. Refuse that ambiguous fallback instead of risking a
	// misleading or corrupt decompilation.
	if r.GameInfo.RenPyVersion == 0 {
		py3Available := false
		py2Available := false
		for _, pyDir := range py3Patterns {
			if r.getPythonExe(pyDir) != "" {
				py3Available = true
				break
			}
		}
		for _, pyDir := range py2Patterns {
			if r.getPythonExe(pyDir) != "" {
				py2Available = true
				break
			}
		}
		if py2Available && py3Available {
			return "", "", false, fmt.Errorf("同時找到 Python 2 與 Python 3，但無法確認 Ren'Py 版本；為避免使用錯誤直譯器，已停止自動選擇")
		}
	}

	ordered := [][]string{py3Patterns, py2Patterns}
	if r.GameInfo.RenPyVersion > 0 && r.GameInfo.RenPyVersion < 8 {
		// Ren'Py 7 requires Python 2; never fall through to a Python 3
		// runtime if the matching interpreter is missing.
		ordered = [][]string{py2Patterns}
	} else if r.GameInfo.RenPyVersion >= 8 {
		// Ren'Py 8 requires Python 3; never select the legacy Python 2 path.
		ordered = [][]string{py3Patterns}
	}
	for _, group := range ordered {
		for _, pyDir := range group {
			pythonExe := r.getPythonExe(pyDir)
			if pythonExe != "" {
				isPy3 := strings.Contains(filepath.Base(pyDir), "py3") || strings.Contains(filepath.Base(pyDir), "python3")
				return pythonExe, r.findPythonLib(pyDir, isPy3), isPy3, nil
			}
		}
	}

	pythonExe, pythonLib, isPy3 := r.searchForPython(libDir)
	if pythonExe != "" {
		return pythonExe, pythonLib, isPy3, nil
	}
	return "", "", false, fmt.Errorf("在以下目錄中找不到 Python 執行檔：%s", libDir)
}

// pythonBitness maps host architectures to Ren'Py platform suffixes.
func pythonBitness(goos, goarch string) string {
	switch goarch {
	case "amd64":
		return "x86_64"
	case "386":
		return "i686"
	}
	switch goos {
	case "linux":
		switch goarch {
		case "arm64":
			return "aarch64"
		case "arm":
			return "armv7l"
		}
	case "darwin":
		if goarch == "arm64" {
			return "arm64"
		}
	case "windows":
		if goarch == "arm64" {
			return "x86_64"
		}
	}
	return goarch
}

func (r *Runner) getPythonExe(pyDir string) string {
	exeName := "python"
	if runtime.GOOS == "windows" {
		exeName = "python.exe"
	}
	pythonPath := filepath.Join(pyDir, exeName)
	if info, err := os.Stat(pythonPath); err == nil && info.Mode().IsRegular() {
		return pythonPath
	}
	return ""
}

func pythonMajorFromCandidate(libDir, candidate string) int {
	relDir, err := filepath.Rel(libDir, filepath.Dir(candidate))
	if err == nil {
		for _, segment := range strings.Split(filepath.ToSlash(relDir), "/") {
			name := strings.ToLower(segment)
			if strings.HasPrefix(name, "py3-") || strings.HasPrefix(name, "python3-") ||
				name == "python3" || strings.HasPrefix(name, "python3.") {
				return 3
			}
			if strings.HasPrefix(name, "py2-") || strings.HasPrefix(name, "python2-") ||
				name == "python2" || strings.HasPrefix(name, "python2.") {
				return 2
			}
		}
	}
	base := strings.ToLower(filepath.Base(candidate))
	if base == "python3" || base == "python3.exe" {
		return 3
	}
	return 0
}

func (r *Runner) searchForPython(libDir string) (string, string, bool) {
	pythonNames := []string{"python", "python.exe", "python3", "python3.exe"}
	var candidates []string
	_ = filepath.Walk(libDir, func(path string, info os.FileInfo, err error) error {
		if err != nil || info == nil || info.IsDir() {
			return nil
		}
		for _, name := range pythonNames {
			if strings.EqualFold(info.Name(), name) {
				candidates = append(candidates, path)
				break
			}
		}
		return nil
	})
	if len(candidates) == 0 {
		return "", "", false
	}

	hasPython2 := false
	hasPython3 := false
	for _, candidate := range candidates {
		switch pythonMajorFromCandidate(libDir, candidate) {
		case 2:
			hasPython2 = true
		case 3:
			hasPython3 = true
		}
	}
	preferredMajor := 0
	if r.GameInfo != nil {
		preferredMajor = r.GameInfo.RenPyVersion
	}
	if preferredMajor == 0 && hasPython2 && hasPython3 {
		return "", "", false
	}

	for _, candidate := range candidates {
		major := pythonMajorFromCandidate(libDir, candidate)
		if preferredMajor >= 8 && major != 3 {
			continue
		}
		if preferredMajor > 0 && preferredMajor < 8 && major == 3 {
			continue
		}
		return candidate, r.findPythonLib(filepath.Dir(candidate), major == 3), major == 3
	}
	return "", "", false
}

// findPythonLib locates the standard library matching the interpreter. Ren'Py 8
// (and most of Ren'Py 7) keeps it beside the platform directory, for example
// lib/python3.9 next to lib/py3-windows-x86_64, not inside it. Legacy builds
// keep it below the interpreter directory.
func (r *Runner) findPythonLib(pythonHome string, isPy3 bool) string {
	major := "2"
	if isPy3 {
		major = "3"
	}
	parent := filepath.Dir(pythonHome)
	patterns := [][2]string{
		{pythonHome, "Lib"},
		{pythonHome, "lib/python" + major + "*"},
		{pythonHome, "python" + major + "*"}, // also matches lib/ on macOS bundles
		{parent, "python" + major + "*"},
	}
	if !isPy3 {
		patterns = append(patterns, [2]string{parent, "pythonlib2*"})
	}
	// Match names with os.ReadDir so that "[" in a game path is not treated as
	// a glob metacharacter.
	for _, pattern := range patterns {
		dir, name := filepath.Split(filepath.Join(pattern[0], filepath.FromSlash(pattern[1])))
		entries, err := os.ReadDir(filepath.Clean(dir))
		if err != nil {
			continue
		}
		for _, entry := range entries {
			matched, _ := filepath.Match(strings.ToLower(name), strings.ToLower(entry.Name()))
			if !matched {
				continue
			}
			candidate := filepath.Join(dir, entry.Name())
			if entry.IsDir() {
				if info, err := os.Stat(filepath.Join(candidate, "encodings")); err == nil && info.IsDir() {
					return candidate
				}
			} else if strings.EqualFold(filepath.Ext(candidate), ".zip") {
				return candidate // zipped standard library
			}
		}
	}
	return ""
}

// pythonHomeDir returns the PYTHONHOME value for the located runtime, or "" to
// let the game's launcher find its own home. For Python 3, a standard library
// at <home>/lib/pythonX.Y means <home> is the game root, not the exe directory.
func (r *Runner) pythonHomeDir() string {
	exeDir := filepath.Dir(r.PythonExe)
	if !r.IsPython3 {
		return exeDir
	}
	if r.PythonLib == "" {
		return ""
	}
	if libDir := filepath.Dir(r.PythonLib); strings.EqualFold(filepath.Base(libDir), "lib") {
		return filepath.Dir(libDir)
	}
	return exeDir
}

// SetupTempDir creates a private temporary directory and extracts RPA scripts.
func (r *Runner) SetupTempDir() error {
	if r.TempDir != "" {
		if r.ownsTempDir {
			return nil
		}
		return fmt.Errorf("拒絕寫入未由 UnRen 建立的暫存目錄：%s", r.TempDir)
	}
	if r.GameInfo == nil || r.GameInfo.RootDir == "" {
		return fmt.Errorf("尚未設定遊戲根目錄，無法建立暫存目錄")
	}
	tempDir, err := os.MkdirTemp("", "unren-")
	if err != nil {
		return fmt.Errorf("無法建立 UnRen 暫存目錄：%w", err)
	}
	r.TempDir = tempDir
	r.ownsTempDir = true
	r.releaseTemp = utils.TrackTemp(tempDir)

	rpatool, err := files.GetRPATool(r.IsPython3)
	if err != nil {
		r.Cleanup()
		return fmt.Errorf("無法讀取 rpatool：%w", err)
	}
	if err := os.WriteFile(filepath.Join(r.TempDir, "_rpatool.py"), rpatool, 0600); err != nil {
		r.Cleanup()
		return fmt.Errorf("無法寫入 rpatool：%w", err)
	}
	rpaFallback, err := files.GetRPAFallback()
	if err != nil {
		r.Cleanup()
		return fmt.Errorf("無法讀取 rpa.py：%w", err)
	}
	if err := os.WriteFile(filepath.Join(r.TempDir, "_rpa.py"), rpaFallback, 0600); err != nil {
		r.Cleanup()
		return fmt.Errorf("無法寫入 rpa.py：%w", err)
	}
	return nil
}

func (r *Runner) SetupUnrpyc() error {
	if r.PythonExe == "" {
		return fmt.Errorf("沒有可用的遊戲 Python 執行環境；目前只能使用便攜式 RPYC 引擎")
	}
	if err := r.SetupTempDir(); err != nil {
		return err
	}
	return files.ExtractUnrpyc(r.TempDir, r.IsPython3)
}

func (r *Runner) Cleanup() {
	if r.TempDir == "" || !r.ownsTempDir {
		return
	}
	_ = os.RemoveAll(r.TempDir)
	if r.releaseTemp != nil {
		r.releaseTemp()
		r.releaseTemp = nil
	}
	r.TempDir = ""
	r.ownsTempDir = false
}

// getPythonEnv removes inherited Python overrides before setting a deterministic
// embedded-runtime environment. In particular, stale PYTHONHOME/PYTHONPATH from
// another installation must not shadow Ren'Py's modules or UnRen's temp package.
func (r *Runner) getPythonEnv() []string {
	exeDir := filepath.Dir(r.PythonExe)
	pythonHome := r.pythonHomeDir()
	blocked := map[string]bool{
		"PYTHONHOME": true, "PYTHONPATH": true, "PYTHONEXECUTABLE": true,
		"PYTHONUSERBASE": true, "PYTHONSTARTUP": true, "PYTHONINSPECT": true,
		"PYTHONNOUSERSITE": true, "PYTHONIOENCODING": true,
	}
	env := make([]string, 0, len(os.Environ())+4)
	for _, item := range os.Environ() {
		key, _, ok := strings.Cut(item, "=")
		if ok && blocked[strings.ToUpper(key)] {
			continue
		}
		env = append(env, item)
	}
	if pythonHome != "" {
		env = append(env, "PYTHONHOME="+pythonHome)
	}
	paths := []string{}
	if exeDir != "" {
		paths = append(paths, exeDir)
	}
	if r.PythonLib != "" {
		paths = append(paths, r.PythonLib)
	}
	if !r.IsPython3 && exeDir != "" {
		// Ren'Py 7 splits its standard library: the platform Lib directory is
		// partial and the rest is in lib/pythonlib2.7 or lib/python2.7.
		for _, name := range []string{"pythonlib2.7", "python2.7"} {
			shared := filepath.Join(filepath.Dir(exeDir), name)
			if info, err := os.Stat(shared); err == nil && info.IsDir() && shared != r.PythonLib {
				paths = append(paths, shared)
			}
		}
	}
	if r.TempDir != "" {
		// The parent directory is the import root for decompiler/.
		paths = append(paths, r.TempDir)
	}
	if len(paths) > 0 {
		env = append(env, "PYTHONPATH="+strings.Join(paths, string(os.PathListSeparator)))
	}
	env = append(env, "PYTHONNOUSERSITE=1", "PYTHONIOENCODING=utf-8")
	return env
}

// findPortableRPYCDecoder locates the self-contained PyInstaller backend. An
// explicit environment override is supported for portable/custom deployments.
func findPortableRPYCDecoder() string {
	candidates := []string{}
	if override := strings.TrimSpace(os.Getenv("UNREN_RPYCDEC")); override != "" {
		candidates = append(candidates, override)
	}
	if exe, err := os.Executable(); err == nil {
		dir := filepath.Dir(exe)
		switch runtime.GOOS + "/" + runtime.GOARCH {
		case "windows/amd64":
			candidates = append(candidates, filepath.Join(dir, "rpycdec-windows-x64.exe"))
		case "windows/386":
			candidates = append(candidates, filepath.Join(dir, "rpycdec-windows-x86.exe"))
		case "linux/amd64":
			candidates = append(candidates, filepath.Join(dir, "rpycdec-linux-x64"))
		case "darwin/amd64":
			candidates = append(candidates, filepath.Join(dir, "rpycdec-macos-x64"))
		case "darwin/arm64":
			candidates = append(candidates, filepath.Join(dir, "rpycdec-macos-arm64"))
		}
		candidates = append(candidates, filepath.Join(dir, "rpycdec.exe"), filepath.Join(dir, "rpycdec"))
	}
	for _, candidate := range candidates {
		info, err := os.Stat(candidate)
		if err == nil && info.Mode().IsRegular() {
			abs, absErr := filepath.Abs(candidate)
			if absErr == nil {
				return abs
			}
			return candidate
		}
	}
	return ""
}

func (r *Runner) runPortableRPYC(path string) ([]byte, error) {
	absPath, absErr := filepath.Abs(path)
	if absErr != nil {
		return nil, fmt.Errorf("無法解析 RPYC 絕對路徑：%w", absErr)
	}
	path = absPath
	decoder := findPortableRPYCDecoder()
	if decoder == "" {
		return nil, fmt.Errorf("找不到便攜式 rpycdec 引擎")
	}
	outDir := filepath.Dir(path)
	stagingDir, err := os.MkdirTemp(outDir, ".unren-rpyc-")
	if err != nil {
		return nil, fmt.Errorf("無法建立 RPYC 暫存輸出目錄：%w", err)
	}
	defer utils.TrackTemp(stagingDir)()

	cmd := utils.Command(decoder, "rpyc", "decompile", path, "-o", stagingDir)
	cmd.Dir = outDir
	cmd.Env = cleanPythonEnvironment(os.Environ())
	output, runErr := combinedOutput(cmd)
	if runErr != nil {
		return output, runErr
	}

	finalExt := ".rpy"
	if strings.EqualFold(filepath.Ext(path), ".rpymc") {
		finalExt = ".rpym"
	}
	base := strings.TrimSuffix(filepath.Base(path), filepath.Ext(path))
	// rpycdec currently writes .rpy for both compiled script extensions.
	stagedOutput := filepath.Join(stagingDir, base+".rpy")
	info, err := os.Lstat(stagedOutput)
	if err != nil {
		return output, fmt.Errorf("rpycdec 未產生預期輸出 %s：%w", filepath.Base(stagedOutput), err)
	}
	if !info.Mode().IsRegular() {
		return output, fmt.Errorf("rpycdec 輸出不是一般檔案：%s", stagedOutput)
	}

	finalOutput := strings.TrimSuffix(path, filepath.Ext(path)) + finalExt
	if err := installStagedRPY(stagedOutput, finalOutput); err != nil {
		return output, err
	}
	return output, nil
}

func cleanPythonEnvironment(source []string) []string {
	blocked := map[string]bool{
		"PYTHONHOME": true, "PYTHONPATH": true, "PYTHONEXECUTABLE": true,
		"PYTHONUSERBASE": true, "PYTHONSTARTUP": true, "PYTHONINSPECT": true,
	}
	result := make([]string, 0, len(source))
	for _, item := range source {
		key, _, ok := strings.Cut(item, "=")
		if ok && blocked[strings.ToUpper(key)] {
			continue
		}
		result = append(result, item)
	}
	return result
}

// installStagedRPY copies a completed staged source file to its final path
// using O_EXCL. A file that appeared during decoding is never overwritten.
func installStagedRPY(stagedPath, finalPath string) error {
	info, err := os.Lstat(stagedPath)
	if err != nil {
		return fmt.Errorf("找不到暫存反編譯輸出：%w", err)
	}
	if !info.Mode().IsRegular() {
		return fmt.Errorf("暫存反編譯輸出不是一般檔案：%s", stagedPath)
	}
	if info.Size() <= 0 {
		return fmt.Errorf("暫存反編譯輸出是空檔：%s", stagedPath)
	}
	source, err := os.Open(stagedPath)
	if err != nil {
		return fmt.Errorf("無法讀取暫存反編譯輸出：%w", err)
	}
	defer source.Close()
	destination, err := os.OpenFile(finalPath, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0644)
	if err != nil {
		return fmt.Errorf("無法建立最終輸出（不覆寫既有檔案）%s：%w", finalPath, err)
	}
	_, copyErr := io.Copy(destination, source)
	closeErr := destination.Close()
	if copyErr != nil || closeErr != nil {
		_ = os.Remove(finalPath) // The destination was created exclusively above.
		if copyErr != nil {
			return fmt.Errorf("寫入 RPYC 反編譯輸出失敗：%w", copyErr)
		}
		return fmt.Errorf("關閉 RPYC 反編譯輸出失敗：%w", closeErr)
	}
	return nil
}

// runUnrpycFallback mirrors the portable engine's staging behavior: the source
// RPYC is copied into a private sibling directory, unrpyc writes there, and a
// completed result is installed with O_EXCL only after its success marker.
func (r *Runner) runUnrpycFallback(path, unrpycPath string) ([]byte, error) {
	absPath, absErr := filepath.Abs(path)
	if absErr != nil {
		return nil, fmt.Errorf("無法解析 RPYC 絕對路徑：%w", absErr)
	}
	path = absPath
	if r.PythonExe == "" {
		return nil, fmt.Errorf("沒有可用的遊戲 Python 執行環境")
	}
	stagingDir, err := os.MkdirTemp(filepath.Dir(path), ".unren-unrpyc-")
	if err != nil {
		return nil, fmt.Errorf("無法建立 unrpyc 暫存目錄：%w", err)
	}
	defer utils.TrackTemp(stagingDir)()

	stagedInput := filepath.Join(stagingDir, filepath.Base(path))
	source, err := os.Open(path)
	if err != nil {
		return nil, fmt.Errorf("無法讀取原始 RPYC：%w", err)
	}
	destination, err := os.OpenFile(stagedInput, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0600)
	if err != nil {
		_ = source.Close()
		return nil, fmt.Errorf("無法建立 RPYC 暫存副本：%w", err)
	}
	_, copyErr := io.Copy(destination, source)
	sourceCloseErr := source.Close()
	destinationCloseErr := destination.Close()
	if copyErr != nil || sourceCloseErr != nil || destinationCloseErr != nil {
		if copyErr != nil {
			return nil, fmt.Errorf("複製 RPYC 暫存副本失敗：%w", copyErr)
		}
		if sourceCloseErr != nil {
			return nil, fmt.Errorf("關閉 RPYC 原始檔失敗：%w", sourceCloseErr)
		}
		return nil, fmt.Errorf("關閉 RPYC 暫存副本失敗：%w", destinationCloseErr)
	}

	args := []string{"-O", unrpycPath}
	if !r.IsPython3 {
		args = append(args, "--init-offset")
	}
	args = append(args, stagedInput)
	cmd := utils.Command(r.PythonExe, args...)
	cmd.Dir = stagingDir
	cmd.Env = r.getPythonEnv()
	output, runErr := combinedOutput(cmd)
	if runErr != nil {
		return output, runErr
	}
	if !bytes.Contains(output, []byte("> 1 file were successfully decompiled.")) {
		return output, fmt.Errorf("unrpyc 未回報單檔反編譯成功")
	}

	stagedOutputExt := ".rpy"
	finalOutputExt := ".rpy"
	if strings.EqualFold(filepath.Ext(path), ".rpymc") {
		finalOutputExt = ".rpym"
	}
	base := strings.TrimSuffix(filepath.Base(path), filepath.Ext(path))
	stagedOutput := filepath.Join(stagingDir, base+stagedOutputExt)
	finalOutput := strings.TrimSuffix(path, filepath.Ext(path)) + finalOutputExt
	decompiled, err := os.ReadFile(stagedOutput)
	if err != nil {
		return output, fmt.Errorf("無法讀取 unrpyc 輸出：%w", err)
	}
	if bytes.Contains(decompiled, []byte("<<<COULD NOT DECOMPILE")) {
		return output, fmt.Errorf("unrpyc 有無法反編譯的內容")
	}
	if err := installStagedRPY(stagedOutput, finalOutput); err != nil {
		return output, err
	}
	return output, nil
}

// localizeToolOutput translates known user-facing messages emitted by tools.
func localizeToolOutput(output []byte) string {
	s := string(output)
	replacer := strings.NewReplacer(
		"Skipping existing file (not overwritten): ", "略過既有檔案（未覆寫）：",
		"warning: pickle5 module could not be loaded and Python version is < 3.8,", "警告：無法載入 pickle5 模組，且 Python 版本低於 3.8，",
		"newer Ren'Py games may fail to unpack!", "較新的 Ren'Py 遊戲可能無法解包！",
		"if this occurs, fix it by installing pickle5:", "若發生此情況，請安裝 pickle5：",
		"if this occurs, please upgrade to a newer Python (>= 3.5).", "若發生此情況，請升級至較新的 Python（>= 3.5）。",
		"the given file is not a valid Ren'Py archive, or an unsupported version", "指定檔案不是有效的 Ren'Py 封包，或使用不支援的版本",
		"the requested file ", "要求的檔案 ",
		" does not exist in the given Ren'Py archive", " 不存在於指定的 Ren'Py 封包中",
		" does not exist in this archive", " 不存在於此封包中",
		"no target file found for saving archive", "找不到要儲存的封包目標檔案",
		"saving is only supported for version 2 and 3 archives", "僅支援儲存為 RPA 2.0 或 3.0 格式",
		"Could not open archive file ", "無法開啟封包檔案 ",
		" for reading: ", " 以供讀取：",
		"Could not add file ", "無法加入檔案 ",
		" to archive: ", " 至封包：",
		"Could not save archive file:", "無法儲存封包檔案：",
		"Could not delete file ", "無法從封包刪除檔案 ",
		"Could not extract file ", "無法從封包解出檔案 ",
		" from archive: ", "：",
		"No operation given :( ", "未指定要執行的操作。 ",
		"No operation given :(\n", "未指定要執行的操作。\n",
		"Use ", "請使用 ",
		" --help for usage details.", " --help 查看使用方式。",
		"The multiprocessing module is not available or broken!", "無法使用多程序模組！",
		"Proceeding with single threaded decompilation. This will be slow.", "改以單執行緒進行反編譯，處理速度會較慢。",
		"Warning: Encountered an unexpected slot structure. It is possible the \n    file header structure has been changed.", "警告：偵測到非預期的資料區塊結構，檔案標頭結構可能已遭修改。",
		"Unable to find the right slot to load from the rpyc file. The file header structure has been changed. File header:", "無法從 RPYC 檔案找到可載入的資料區塊。檔案標頭結構可能已遭修改。檔案標頭：",
		"Did not find a zlib compressed blob where it was expected. Either the header has been modified or the file structure has been changed. File header:", "在預期位置找不到 zlib 壓縮資料。檔案標頭或檔案結構可能已遭修改。檔案標頭：",
		"Warning: analysis found signs that this .rpyc file was generated by ren'py ", "警告：分析結果顯示，此 .rpyc 檔案可能由 Ren'Py ",
		"Skipping ", "略過 ",
		" already exists.", " 已存在。",
		"Decompiling ", "正在反編譯 ",
		"Input path not found: ", "找不到輸入路徑：",
		"Found no script files to decompile.", "找不到可反編譯的腳本檔案。",
		"Found 1 file to process. Performing decompilation using 1 worker.", "找到 1 個待處理檔案，使用 1 個工作程序進行反編譯。",
		"Processed 1 file.", "已處理 1 個檔案。",
		"> 1 file were successfully decompiled.", "成功反編譯 1 個檔案。",
		"> 1 file failed to decompile due to errors.", "1 個檔案反編譯失敗。",
		"To overwrite existing files instead of skipping them, use the --clobber flag.", "若要覆寫已存在的輸出檔案，而非略過，請使用 --clobber 參數。",
		"To attempt to bypass modifications to the file header, use the --try-harder flag.", "若要嘗試處理遭修改的檔案標頭，請使用 --try-harder 參數。",
		"Errors were encountered during decompilation. Check the log for more information.", "反編譯過程發生錯誤，請查看記錄以取得詳細資訊。",
		"Bad format in custom sl displayable registration:", "自訂 SL displayable 註冊格式錯誤：",
		"Bad child node count in custom sl displayable registration:", "自訂 SL displayable 的子節點數量錯誤：",
		"must be executed with Python 3.9 or later.", "必須使用 Python 3.9 或更新版本執行。",
		"must be executed with Python 2.7.", "必須使用 Python 2.7 執行。",
	)
	return replacer.Replace(s)
}

func combinedOutput(cmd *exec.Cmd) ([]byte, error) {
	var buffer bytes.Buffer
	cmd.Stdout = &buffer
	cmd.Stderr = &buffer
	err := utils.Run(cmd)
	return buffer.Bytes(), err
}

// lineWriter shows child output as it arrives, one translated line at a time.
type lineWriter struct {
	mu      *sync.Mutex
	out     io.Writer
	pending []byte
}

func (w *lineWriter) Write(data []byte) (int, error) {
	w.pending = append(w.pending, data...)
	for {
		end := bytes.IndexByte(w.pending, '\n')
		if end < 0 {
			return len(data), nil
		}
		w.emit(w.pending[:end+1])
		w.pending = w.pending[end+1:]
	}
}

func (w *lineWriter) emit(line []byte) {
	w.mu.Lock()
	defer w.mu.Unlock()
	var done, total int
	if n, _ := fmt.Sscanf(string(line), "UNREN_PROGRESS %d %d", &done, &total); n == 2 {
		fmt.Fprintf(w.out, "      進度：%d／%d 個檔案\n", done, total)
		return
	}
	fmt.Fprint(w.out, localizeToolOutput(line))
}

func (w *lineWriter) flush() {
	if len(w.pending) > 0 {
		w.emit(w.pending)
		w.pending = nil
	}
}

func runWithLocalizedOutput(cmd *exec.Cmd) error {
	mu := &sync.Mutex{}
	stdout := &lineWriter{mu: mu, out: os.Stdout}
	stderr := &lineWriter{mu: mu, out: os.Stderr}
	cmd.Stdout = stdout
	cmd.Stderr = stderr
	err := utils.Run(cmd)
	stdout.flush()
	stderr.flush()
	return err
}

// CheckPython verifies once that the game's interpreter can start and import
// what the extractors need, so a broken runtime is reported a single time.
func (r *Runner) CheckPython() error {
	if r.PythonExe == "" {
		return fmt.Errorf("沒有可用的遊戲 Python 執行環境")
	}
	if r.pythonChecked {
		return r.pythonErr
	}
	cmd := utils.Command(r.PythonExe, "-O", "-c", "import encodings, zlib, pickle, tempfile")
	cmd.Env = r.getPythonEnv()
	output, err := combinedOutput(cmd)
	if utils.Interrupted() {
		return fmt.Errorf("作業已中斷")
	}
	r.pythonChecked = true
	if err != nil {
		lines := strings.Split(strings.TrimSpace(string(output)), "\n")
		reason := ""
		for _, line := range lines {
			if line = strings.TrimSpace(line); strings.Contains(line, "Error") {
				reason = line
			}
		}
		if reason == "" {
			reason = strings.TrimSpace(lines[len(lines)-1])
		}
		r.pythonErr = fmt.Errorf("遊戲內建 Python 無法啟動（%v）\n      原因：%s\n      直譯器：%s\n      標準函式庫：%q", err, reason, r.PythonExe, r.PythonLib)
	}
	return r.pythonErr
}

// ErrSkippedExisting means the archive was processed, but at least one existing
// loose file differs from the archived one and was left untouched.
var ErrSkippedExisting = errors.New("部分封包內容未解出：同名檔案已存在且內容不同")

const skippedExitCode = 3

func exitCode(err error) int {
	var exitErr *exec.ExitError
	if errors.As(err, &exitErr) {
		return exitErr.ExitCode()
	}
	return -1
}

// ExtractRPA extracts an RPA archive with the game's Python, which reads every
// supported format, and falls back to the portable rpycdec when that fails.
func (r *Runner) ExtractRPA(rpaPath string) error {
	pythonErr := r.extractRPAWithPython(rpaPath)
	if pythonErr == nil || errors.Is(pythonErr, ErrSkippedExisting) || utils.Interrupted() {
		return pythonErr
	}
	decoder := findPortableRPYCDecoder()
	if decoder == "" {
		return pythonErr
	}
	fmt.Println("    改用便攜式 rpycdec 解包...")
	err := extractRPAWithRPYCDec(decoder, rpaPath)
	if err == nil || errors.Is(err, ErrSkippedExisting) {
		return err
	}
	return fmt.Errorf("%w；rpycdec 備援也失敗：%v", pythonErr, err)
}

// extractRPAWithPython runs the embedded rpatool, then the embedded rpa.py.
func (r *Runner) extractRPAWithPython(rpaPath string) error {
	if r.PythonExe == "" {
		return fmt.Errorf("沒有可用的遊戲 Python 執行環境")
	}
	if err := r.SetupTempDir(); err != nil {
		return err
	}
	if err := r.CheckPython(); err != nil {
		return err
	}
	rpatoolPath := filepath.Join(r.TempDir, "_rpatool.py")
	rpaFallbackPath := filepath.Join(r.TempDir, "_rpa.py")
	outputDir := filepath.Dir(rpaPath)
	env := r.getPythonEnv()

	run := func(args ...string) error {
		cmd := utils.Command(r.PythonExe, args...)
		cmd.Dir = outputDir
		cmd.Env = env
		return runWithLocalizedOutput(cmd)
	}
	err := run("-O", rpatoolPath, "-x", rpaPath, "-o", outputDir)
	if err != nil && exitCode(err) != skippedExitCode && !utils.Interrupted() {
		fmt.Println("    改用備援解包工具重試...")
		err = run(rpaFallbackPath, rpaPath)
	}
	switch {
	case utils.Interrupted():
		return fmt.Errorf("作業已中斷")
	case err == nil:
		return nil
	case exitCode(err) == skippedExitCode:
		return ErrSkippedExisting
	default:
		return fmt.Errorf("RPA 解包失敗：%w", err)
	}
}

// DecompileRPYC tries the portable rpycdec backend first, then the original
// bundled unrpyc implementation when a Ren'Py Python runtime is available.
func (r *Runner) DecompileRPYC(rpycPath string) error {
	outExt := ".rpy"
	if strings.EqualFold(filepath.Ext(rpycPath), ".rpymc") {
		outExt = ".rpym"
	}
	outPath := strings.TrimSuffix(rpycPath, filepath.Ext(rpycPath)) + outExt
	if _, statErr := os.Lstat(outPath); statErr == nil {
		return fmt.Errorf("輸出檔案已存在，為避免覆寫予以略過：%s", outPath)
	} else if !os.IsNotExist(statErr) {
		return fmt.Errorf("無法檢查輸出檔案 %s：%w", outPath, statErr)
	}
	if findPortableRPYCDecoder() != "" {
		output, err := r.runPortableRPYC(rpycPath)
		if err == nil {
			return nil
		}
		if r.PythonExe == "" {
			return fmt.Errorf("rpycdec 反編譯失敗：%w\n%s", err, localizeToolOutput(output))
		}
	}
	if r.PythonExe == "" {
		return fmt.Errorf("找不到可用的 RPYC 解碼引擎或遊戲 Python 執行環境")
	}
	if err := r.SetupUnrpyc(); err != nil {
		return fmt.Errorf("無法設定 unrpyc：%w", err)
	}
	unrpycPath := filepath.Join(r.TempDir, "unrpyc.py")
	output, err := r.runUnrpycFallback(rpycPath, unrpycPath)
	if len(output) > 0 {
		fmt.Print(localizeToolOutput(output))
	}
	return err
}

func (r *Runner) DecompileAllRPYC() (int, int, int, error) {
	success, skipped, failed, _, err := r.DecompileAllRPYCWithFiles()
	return success, skipped, failed, err
}

// DecompileAllRPYCWithFiles handles both .rpyc and .rpymc inputs. It uses
// portable rpycdec first when available, then falls back per file to unrpyc.
// Outputs are counted only after a non-empty regular .rpy or .rpym file is
// installed successfully.
func (r *Runner) DecompileAllRPYCWithFiles() (int, int, int, []string, error) {
	if r == nil || r.GameInfo == nil || r.GameInfo.GameDir == "" {
		return 0, 0, 0, nil, fmt.Errorf("尚未設定遊戲目錄")
	}
	portableDecoder := findPortableRPYCDecoder()
	unrpycReady := false
	unrpycPath := ""
	if portableDecoder == "" {
		if r.PythonExe == "" {
			return 0, 0, 0, nil, fmt.Errorf("找不到便攜式 rpycdec，也找不到遊戲 Python 執行環境")
		}
		if err := r.SetupUnrpyc(); err != nil {
			return 0, 0, 0, nil, fmt.Errorf("無法設定 unrpyc：%w", err)
		}
		unrpycReady = true
		unrpycPath = filepath.Join(r.TempDir, "unrpyc.py")
	}

	type scriptJob struct {
		path, header, outputExt string
		size                    int64
		exists                  bool
		log                     bytes.Buffer
		ok                      bool
		done                    chan struct{}
	}
	var jobs []*scriptJob
	lastDir := ""
	walkErr := filepath.Walk(r.GameInfo.GameDir, func(path string, info os.FileInfo, walkErr error) error {
		if walkErr != nil {
			return fmt.Errorf("無法存取路徑 %s：%w", path, walkErr)
		}
		if info == nil {
			return fmt.Errorf("無法取得路徑資訊：%s", path)
		}
		if info.IsDir() {
			// Leftovers of an earlier run that was killed hold copies of scripts.
			if strings.HasPrefix(info.Name(), ".unren-") {
				return filepath.SkipDir
			}
			return nil
		}
		ext := strings.ToLower(filepath.Ext(path))
		if ext != ".rpyc" && ext != ".rpymc" {
			return nil
		}
		name := strings.TrimSuffix(filepath.Base(path), filepath.Ext(path))
		if ext == ".rpyc" && strings.EqualFold(name, "un") {
			return nil
		}
		job := &scriptJob{path: path, size: info.Size(), outputExt: ".rpy", done: make(chan struct{})}
		if ext == ".rpymc" {
			job.outputExt = ".rpym"
		}
		if currentDir := filepath.Dir(path); currentDir != lastDir {
			lastDir = currentDir
			relDir, _ := filepath.Rel(r.GameInfo.RootDir, currentDir)
			if relDir == "" {
				relDir = "."
			}
			job.header = fmt.Sprintf("  目前目錄：'%s'\n", relDir)
		}
		if _, statErr := os.Lstat(strings.TrimSuffix(path, filepath.Ext(path)) + job.outputExt); statErr == nil {
			job.exists = true
		} else if !os.IsNotExist(statErr) {
			return fmt.Errorf("無法檢查輸出檔案（%s）：%w", path, statErr)
		}
		jobs = append(jobs, job)
		return nil
	})

	var setupMu sync.Mutex
	var setupErr error
	// prepareUnrpyc sets up once; first is true for the caller that saw it fail,
	// so a broken interpreter is described a single time.
	prepareUnrpyc := func() (first bool, err error) {
		setupMu.Lock()
		defer setupMu.Unlock()
		if unrpycReady || setupErr != nil {
			return false, setupErr
		}
		if setupErr = r.SetupUnrpyc(); setupErr == nil {
			setupErr = r.CheckPython()
		}
		if setupErr != nil {
			return true, setupErr
		}
		unrpycReady = true
		unrpycPath = filepath.Join(r.TempDir, "unrpyc.py")
		return false, nil
	}

	process := func(job *scriptJob) {
		defer close(job.done)
		baseName := filepath.Base(job.path)
		outputPath := strings.TrimSuffix(job.path, filepath.Ext(job.path)) + job.outputExt
		if job.exists {
			fmt.Fprintf(&job.log, "    \"%s\" 已存在，略過\n", filepath.Base(outputPath))
			return
		}
		if utils.Interrupted() {
			return
		}
		fmt.Fprintf(&job.log, "    + 正在反編譯 \"%s\" - %d bytes\n", baseName, job.size)

		// unrpyc goes first: it has produced the more faithful source. rpycdec
		// covers games without a working interpreter and files unrpyc rejects.
		if r.PythonExe != "" {
			if first, err := prepareUnrpyc(); err != nil {
				if first {
					fmt.Fprintf(&job.log, "    ! 無法啟動 unrpyc，改用 rpycdec：%v\n", err)
				}
			} else {
				output, err := r.runUnrpycFallback(job.path, unrpycPath)
				if err == nil {
					info, statErr := os.Lstat(outputPath)
					switch {
					case statErr != nil:
						err = fmt.Errorf("無法確認反編譯輸出 %s：%w", filepath.Base(outputPath), statErr)
					case !info.Mode().IsRegular():
						err = fmt.Errorf("反編譯輸出不是一般檔案：%s", filepath.Base(outputPath))
					case info.Size() == 0:
						err = fmt.Errorf("反編譯輸出是空檔：%s", filepath.Base(outputPath))
					default:
						job.ok = true
						return
					}
				}
				fmt.Fprintf(&job.log, "    ! unrpyc 未能完成 %s：%v\n", baseName, err)
				if len(output) > 0 {
					fmt.Fprintf(&job.log, "    unrpyc 輸出：\n%s\n", localizeToolOutput(output))
				}
			}
		}
		if utils.Interrupted() {
			return
		}
		if portableDecoder != "" {
			output, err := r.runPortableRPYC(job.path)
			if err == nil {
				job.ok = true
				if r.PythonExe != "" {
					fmt.Fprintf(&job.log, "    ! 已改由 rpycdec 解出，建議檢查：%s\n", filepath.Base(outputPath))
				}
				return
			}
			fmt.Fprintf(&job.log, "    ! 便攜式 rpycdec 未能完成 %s：%v\n", baseName, err)
			if len(output) > 0 {
				fmt.Fprintf(&job.log, "    rpycdec 輸出：\n%s\n", localizeToolOutput(output))
			}
		}
		fmt.Fprintf(&job.log, "    - 反編譯失敗，保留原始檔案：%s\n", baseName)
	}

	workers := r.Jobs
	if workers < 1 {
		workers = 1
	}
	queue := make(chan *scriptJob, len(jobs))
	for _, job := range jobs {
		queue <- job
	}
	close(queue)
	for i := 0; i < workers; i++ {
		go func() {
			for job := range queue {
				process(job)
			}
		}()
	}

	// Report in directory order, whichever worker finishes first.
	success, skipped, failed := 0, 0, 0
	var succeededFiles []string
	for _, job := range jobs {
		<-job.done
		fmt.Print(job.header + job.log.String())
		switch {
		case job.exists:
			skipped++
		case job.ok:
			success++
			succeededFiles = append(succeededFiles, job.path)
		case job.log.Len() > 0 || !utils.Interrupted():
			failed++
		}
	}
	if walkErr == nil && utils.Interrupted() {
		walkErr = fmt.Errorf("作業已中斷")
	}
	return success, skipped, failed, succeededFiles, walkErr
}

func cleanupFailedRPYOutput(rpyPath string) (bool, error) {
	info, err := os.Lstat(rpyPath)
	if os.IsNotExist(err) {
		return false, nil
	}
	if err != nil {
		return false, fmt.Errorf("無法檢查輸出路徑：%w", err)
	}
	mode := info.Mode()
	if !mode.IsRegular() && mode&os.ModeSymlink == 0 {
		return false, fmt.Errorf("輸出路徑不是一般檔案或符號連結（%s），為避免誤刪予以保留", mode)
	}
	if err := os.Remove(rpyPath); err != nil {
		return false, fmt.Errorf("無法移除輸出路徑：%w", err)
	}
	return true, nil
}
