package files

import (
	"bytes"
	"fmt"
)

// prepareRPAExtractor injects the shared no-clobber installer into both RPA
// extractors. Keeping the policy in one source file prevents the primary and
// fallback paths from drifting apart while preserving Python 2.7 compatibility.
func prepareRPAExtractor(source []byte, extractionFunction string) ([]byte, error) {
	policy, err := rpaScripts.ReadFile("python/safe_install.py")
	if err != nil {
		return nil, fmt.Errorf("讀取 RPA 安全寫入策略失敗：%w", err)
	}

	oldCall := []byte("replace_file(temp_path, destination)")
	if bytes.Count(source, oldCall) != 1 {
		return nil, fmt.Errorf("RPA 解包器的輸出安裝位置數量不符預期")
	}
	newCall := []byte("install_without_overwrite(temp_path, destination)")
	source = bytes.Replace(source, oldCall, newCall, 1)

	marker := []byte("\ndef " + extractionFunction + "(")
	if bytes.Count(source, marker) != 1 {
		return nil, fmt.Errorf("RPA 解包器缺少預期的 %s() 入口", extractionFunction)
	}
	index := bytes.Index(source, marker)
	result := make([]byte, 0, len(source)+len(policy)+1)
	result = append(result, source[:index]...)
	result = append(result, '\n')
	result = append(result, policy...)
	result = append(result, source[index:]...)
	return result, nil
}
