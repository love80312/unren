package files

import (
	"os"
	"path/filepath"
	"testing"
)

func TestExtractUnrpycContainsImportablePackage(t *testing.T) {
	for _, python3 := range []bool{false, true} {
		name := "Python 2"
		if python3 {
			name = "Python 3"
		}
		t.Run(name, func(t *testing.T) {
			dest := t.TempDir()
			if err := ExtractUnrpyc(dest, python3); err != nil {
				t.Fatalf("ExtractUnrpyc failed: %v", err)
			}

			required := []string{
				filepath.Join(dest, "unrpyc.py"),
				filepath.Join(dest, "unrpyc_core.py"),
				filepath.Join(dest, "deobfuscate.py"),
				filepath.Join(dest, "deobfuscate_core.py"),
				filepath.Join(dest, "decompiler", "__init__.py"),
				filepath.Join(dest, "decompiler", "renpycompat.py"),
			}
			for _, path := range required {
				info, err := os.Stat(path)
				if err != nil {
					t.Errorf("required file missing: %s: %v", path, err)
					continue
				}
				if !info.Mode().IsRegular() || info.Size() == 0 {
					t.Errorf("required file is not a non-empty regular file: %s", path)
				}
			}
		})
	}
}

func TestExtractUnrpycRejectsEmptyDestination(t *testing.T) {
	if err := ExtractUnrpyc("", false); err == nil {
		t.Fatal("expected an error for an empty destination")
	}
}
