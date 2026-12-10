// Package files provides embedded file access for UnRen templates and scripts.
// Files are embedded at compile time using the Go embed directive.
package files

import (
	"bytes"
	"embed"
	"fmt"
	"os"
	"path/filepath"
	"text/template"
)

//go:embed rpy/*.rpy rpy/*.tmpl
var rpyFiles embed.FS

// rpatool.py is shared by the Python 2 and Python 3 runtime paths.
// The former rpatool_py2.py duplicate was byte-for-byte identical and has been removed.
//
//go:embed python/rpatool.py python/rpa.py python/safe_install.py
var rpaScripts embed.FS

//go:embed python/unrpyc_py3/*
var unrpycPy3 embed.FS

//go:embed python/unrpyc_py2/*
var unrpycPy2 embed.FS

//go:embed python/unrpyc_autodetect/*
var unrpycAutodetect embed.FS

// GetRPYContent returns the content of a static RPY file.
// For templated files, use GetRPYTemplated instead.
func GetRPYContent(filename string) ([]byte, error) {
	return rpyFiles.ReadFile("rpy/" + filename)
}

// QuickSaveConfig holds configuration for the quick save/load template.
type QuickSaveConfig struct {
	QuickSaveKey string
	QuickLoadKey string
}

// GetRPYTemplated returns the content of a templated RPY file
// after applying the provided data.
func GetRPYTemplated(filename string, data interface{}) ([]byte, error) {
	content, err := rpyFiles.ReadFile("rpy/" + filename)
	if err != nil {
		return nil, err
	}

	tmpl, err := template.New(filename).Parse(string(content))
	if err != nil {
		return nil, err
	}

	var buf bytes.Buffer
	if err := tmpl.Execute(&buf, data); err != nil {
		return nil, err
	}

	return buf.Bytes(), nil
}

// RPYFiles contains the standard RPY file names used by UnRen.
var RPYFiles = struct {
	Dev      string
	Quick    string
	Skip     string
	Rollback string
}{
	Dev:      "unren-dev.rpy",
	Quick:    "unren-quick.rpy.tmpl",
	Skip:     "unren-skip.rpy",
	Rollback: "unren-rollback.rpy",
}

// GetRPATool returns the shared rpatool Python script content with the
// no-overwrite output policy used by the embedded runtime.
// The python3 argument is retained for API compatibility. The Python 2 and
// Python 3 copies were byte-for-byte identical, so both runtime paths use python/rpatool.py.
func GetRPATool(_ bool) ([]byte, error) {
	source, err := rpaScripts.ReadFile("python/rpatool.py")
	if err != nil {
		return nil, err
	}
	return prepareRPAExtractor(source, "extract_archive")
}

// GetRPAFallback returns the RPA-3.0 fallback extractor with the same
// no-overwrite output policy as the primary extractor.
func GetRPAFallback() ([]byte, error) {
	source, err := rpaScripts.ReadFile("python/rpa.py")
	if err != nil {
		return nil, err
	}
	return prepareRPAExtractor(source, "extract")
}

// ExtractUnrpyc extracts the selected unrpyc implementation to destDir.
// The upstream scripts are retained as *_core.py. A small compatibility
// launcher and slot-aware deobfuscation adapter are installed under the
// original module names so existing Runner commands gain automatic fallback.
func ExtractUnrpyc(destDir string, python3 bool) error {
	if destDir == "" {
		return fmt.Errorf("unrpyc extraction destination is empty")
	}

	var embedded embed.FS
	var prefix string
	if python3 {
		embedded = unrpycPy3
		prefix = "python/unrpyc_py3"
	} else {
		embedded = unrpycPy2
		prefix = "python/unrpyc_py2"
	}

	entries, err := embedded.ReadDir(prefix)
	if err != nil {
		return fmt.Errorf("讀取內嵌 unrpyc 資料夾 %q 失敗：%w", prefix, err)
	}

	if err := os.MkdirAll(destDir, 0755); err != nil {
		return fmt.Errorf("建立 unrpyc 暫存目錄失敗：%w", err)
	}
	decompilerDir := filepath.Join(destDir, "decompiler")
	if err := os.MkdirAll(decompilerDir, 0755); err != nil {
		return fmt.Errorf("建立 decompiler 套件目錄失敗：%w", err)
	}

	// Write the package entry point explicitly. Python 2 requires this file
	// for a directory to be importable as a regular package.
	packageInit, err := embedded.ReadFile(prefix + "/__init__.py")
	if err != nil {
		return fmt.Errorf("內嵌 unrpyc 套件缺少必要檔案 %s/__init__.py：%w", prefix, err)
	}
	if len(packageInit) == 0 {
		return fmt.Errorf("內嵌 unrpyc 套件入口檔 %s/__init__.py 是空檔", prefix)
	}
	if err := os.WriteFile(filepath.Join(decompilerDir, "__init__.py"), packageInit, 0644); err != nil {
		return fmt.Errorf("寫入 decompiler/__init__.py 失敗：%w", err)
	}

	for _, entry := range entries {
		if entry.IsDir() || entry.Name() == "__init__.py" {
			continue
		}

		content, err := embedded.ReadFile(prefix + "/" + entry.Name())
		if err != nil {
			return fmt.Errorf("讀取內嵌 unrpyc 檔案 %s 失敗：%w", entry.Name(), err)
		}
		if len(content) == 0 {
			return fmt.Errorf("內嵌 unrpyc 檔案 %s 是空檔", entry.Name())
		}

		var destination string
		switch entry.Name() {
		case "unrpyc.py":
			// Keep the original upstream script as a subprocess target. The
			// auto launcher is written below at the public entry-point path.
			destination = filepath.Join(destDir, "unrpyc_core.py")
		case "deobfuscate.py":
			// Preserve upstream extractors/decryptors behind the slot adapter.
			destination = filepath.Join(destDir, "deobfuscate_core.py")
		default:
			destination = filepath.Join(decompilerDir, entry.Name())
		}

		if err := os.WriteFile(destination, content, 0644); err != nil {
			return fmt.Errorf("寫入 unrpyc 檔案 %s 失敗：%w", destination, err)
		}
	}

	// Install the Python 2/3-compatible automatic retry launcher and the
	// slot-aware deobfuscation adapter. The standard decoder remains first;
	// --try-harder is attempted only after standard decoding fails.
	launcher, err := unrpycAutodetect.ReadFile("python/unrpyc_autodetect/auto_unrpyc.py")
	if err != nil {
		return fmt.Errorf("讀取自動反編譯啟動器失敗：%w", err)
	}
	adapter, err := unrpycAutodetect.ReadFile("python/unrpyc_autodetect/auto_deobfuscate.py")
	if err != nil {
		return fmt.Errorf("讀取自動備援解碼器失敗：%w", err)
	}
	if len(launcher) == 0 || len(adapter) == 0 {
		return fmt.Errorf("自動備援解碼器的內嵌檔案不完整")
	}
	if err := os.WriteFile(filepath.Join(destDir, "unrpyc.py"), launcher, 0644); err != nil {
		return fmt.Errorf("寫入自動反編譯啟動器失敗：%w", err)
	}
	if err := os.WriteFile(filepath.Join(destDir, "deobfuscate.py"), adapter, 0644); err != nil {
		return fmt.Errorf("寫入自動備援解碼器失敗：%w", err)
	}

	// Validate all entry points used by the launcher and both upstream
	// modules. This catches packaging errors before Python reports a vague
	// ImportError from inside unrpyc.py.
	requiredFiles := []string{
		filepath.Join(destDir, "unrpyc.py"),
		filepath.Join(destDir, "unrpyc_core.py"),
		filepath.Join(destDir, "deobfuscate.py"),
		filepath.Join(destDir, "deobfuscate_core.py"),
		filepath.Join(decompilerDir, "__init__.py"),
		filepath.Join(decompilerDir, "renpycompat.py"),
	}
	for _, path := range requiredFiles {
		info, err := os.Stat(path)
		if err != nil {
			return fmt.Errorf("unrpyc 套件解出不完整，缺少必要檔案 %s：%w", path, err)
		}
		if !info.Mode().IsRegular() || info.Size() == 0 {
			return fmt.Errorf("unrpyc 套件解出不完整，必要檔案不是非空一般檔案：%s", path)
		}
	}

	return nil
}

// GetUnrpycMainScript returns the main unrpyc.py script content.
func GetUnrpycMainScript(python3 bool) ([]byte, error) {
	if python3 {
		return unrpycPy3.ReadFile("python/unrpyc_py3/unrpyc.py")
	}
	return unrpycPy2.ReadFile("python/unrpyc_py2/unrpyc.py")
}
