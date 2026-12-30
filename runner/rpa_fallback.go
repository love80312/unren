package runner

import (
	"bytes"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"runtime"
	"strconv"
	"strings"

	"github.com/unren/unren-go/utils"
)

// rpycdec exits successfully after skipping an unsafe member or writing one with
// an unexpected prefix, and does not notice truncated data. It therefore only
// ever writes to a staging directory, and nothing is installed unless every
// listed member is verified.

type rpaMember struct {
	name string
	size int64
}

var rpaListLine = regexp.MustCompile(`^ *([0-9]+)  (.+)$`)

func runRPYCDec(decoder, dir string, args ...string) (string, error) {
	var stdout, stderr bytes.Buffer
	cmd := utils.Command(decoder, args...)
	cmd.Dir = dir
	cmd.Env = cleanPythonEnvironment(os.Environ())
	cmd.Stdout = &stdout
	cmd.Stderr = &stderr
	err := utils.Run(cmd)
	lines := strings.Split(strings.TrimSpace(stderr.String()), "\n")
	if err != nil {
		return "", fmt.Errorf("rpycdec 執行失敗（%w）：%s", err, strings.TrimSpace(lines[len(lines)-1]))
	}
	for _, line := range lines {
		if strings.HasPrefix(line, "WARNING:") || strings.HasPrefix(line, "ERROR:") {
			return "", fmt.Errorf("rpycdec 回報問題：%s", strings.TrimSpace(line))
		}
	}
	return stdout.String(), nil
}

func parseRPAList(output string) ([]rpaMember, error) {
	var members []rpaMember
	seen := map[string]bool{}
	foldCase := runtime.GOOS == "windows" || runtime.GOOS == "darwin"
	for _, line := range strings.Split(output, "\n") {
		line = strings.TrimSuffix(line, "\r")
		if line == "" {
			continue
		}
		match := rpaListLine.FindStringSubmatch(line)
		if match == nil {
			return nil, fmt.Errorf("無法解讀封包清單：%q", line)
		}
		size, err := strconv.ParseInt(match[1], 10, 64)
		if err != nil {
			return nil, fmt.Errorf("封包清單的大小無效：%q", line)
		}
		name := filepath.FromSlash(match[2])
		unsafe := !filepath.IsLocal(name) || filepath.Clean(name) != name || name == "."
		if runtime.GOOS == "windows" {
			// Windows treats these as streams or silently renames the file.
			for _, part := range strings.Split(name, `\`) {
				if strings.Contains(part, ":") || strings.HasSuffix(part, ".") || strings.HasSuffix(part, " ") {
					unsafe = true
				}
			}
		}
		if unsafe {
			return nil, fmt.Errorf("封包含有不安全的路徑：%q", match[2])
		}
		key := name
		if foldCase {
			key = strings.ToLower(key)
		}
		if seen[key] {
			return nil, fmt.Errorf("封包含有重複的路徑：%q", match[2])
		}
		seen[key] = true
		members = append(members, rpaMember{name, size})
	}
	return members, nil
}

func extractRPAWithRPYCDec(decoder, rpaPath string) error {
	rpaPath, err := filepath.Abs(rpaPath)
	if err != nil {
		return err
	}
	outputDir := filepath.Dir(rpaPath)
	listing, err := runRPYCDec(decoder, outputDir, "rpa", "list", rpaPath)
	if err != nil {
		return err
	}
	members, err := parseRPAList(listing)
	if err != nil {
		return err
	}
	staging, err := os.MkdirTemp(outputDir, ".unren-rpa-")
	if err != nil {
		return fmt.Errorf("無法建立解包暫存目錄：%w", err)
	}
	defer utils.TrackTemp(staging)()
	if _, err := runRPYCDec(decoder, outputDir, "rpa", "unpack", rpaPath, "-o", staging); err != nil {
		return err
	}
	for _, member := range members {
		info, err := os.Lstat(filepath.Join(staging, member.name))
		if err != nil || !info.Mode().IsRegular() || info.Size() != member.size {
			return fmt.Errorf("解包結果與清單不符，未安裝任何檔案：%s", member.name)
		}
	}

	differing := 0
	for i, member := range members {
		if utils.Interrupted() {
			return fmt.Errorf("作業已中斷")
		}
		different, err := installMember(filepath.Join(staging, member.name), outputDir, member.name)
		if err != nil {
			return fmt.Errorf("安裝 %s 失敗：%w", member.name, err)
		}
		if different {
			differing++
			fmt.Printf("略過既有檔案（未覆寫）：%s\n", filepath.Join(outputDir, member.name))
		}
		if done := i + 1; done == len(members) || done%500 == 0 {
			fmt.Printf("      進度：%d／%d 個檔案\n", done, len(members))
		}
	}
	if differing > 0 {
		return ErrSkippedExisting
	}
	return nil
}

// installMember places source at root/name without overwriting anything. It
// reports whether an existing file with different content was left in place.
func installMember(source, root, name string) (bool, error) {
	dir := root
	parts := strings.Split(name, string(filepath.Separator))
	for _, part := range parts[:len(parts)-1] {
		dir = filepath.Join(dir, part)
		if err := os.Mkdir(dir, 0o755); err != nil && !errors.Is(err, fs.ErrExist) {
			return false, err
		}
		info, err := os.Lstat(dir)
		if err != nil {
			return false, err
		}
		if !info.IsDir() { // includes symbolic links that could leave root
			return false, fmt.Errorf("上層路徑不是一般目錄：%s", dir)
		}
	}
	destination := filepath.Join(root, name)
	info, err := os.Lstat(destination)
	if err == nil {
		if !info.Mode().IsRegular() {
			return true, nil
		}
		same, err := sameContent(source, destination)
		return !same, err
	}
	if !errors.Is(err, fs.ErrNotExist) {
		return false, err
	}
	if os.Link(source, destination) == nil {
		return false, nil
	}
	return false, copyExclusive(source, destination) // no hard links, e.g. exFAT
}

func copyExclusive(source, destination string) error {
	in, err := os.Open(source)
	if err != nil {
		return err
	}
	defer in.Close()
	out, err := os.OpenFile(destination, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0o644)
	if err != nil {
		return err
	}
	_, err = io.Copy(out, in)
	if closeErr := out.Close(); err == nil {
		err = closeErr
	}
	if err != nil {
		_ = os.Remove(destination)
	}
	return err
}

func sameContent(a, b string) (bool, error) {
	first, err := os.Open(a)
	if err != nil {
		return false, err
	}
	defer first.Close()
	second, err := os.Open(b)
	if err != nil {
		return false, err
	}
	defer second.Close()
	left, right := make([]byte, 64<<10), make([]byte, 64<<10)
	for {
		n, errA := io.ReadFull(first, left)
		m, errB := io.ReadFull(second, right)
		if !bytes.Equal(left[:n], right[:m]) {
			return false, nil
		}
		for _, err := range []error{errA, errB} {
			if err != nil && err != io.EOF && err != io.ErrUnexpectedEOF {
				return false, err
			}
		}
		if errA != nil || errB != nil {
			return errA != nil && errB != nil, nil
		}
	}
}
