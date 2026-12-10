package files

import (
	"bytes"
	"testing"
)

func TestRPAExtractorsUseNoOverwriteInstallPolicy(t *testing.T) {
	tests := []struct {
		name string
		load func() ([]byte, error)
	}{
		{name: "primary", load: func() ([]byte, error) { return GetRPATool(false) }},
		{name: "fallback", load: GetRPAFallback},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			source, err := test.load()
			if err != nil {
				t.Fatalf("could not load embedded extractor: %v", err)
			}
			for _, required := range [][]byte{
				[]byte("def install_without_overwrite(source, destination):"),
				[]byte("os.O_EXCL"),
				[]byte("os.link(source, destination)"),
				[]byte("COPY_CHUNK_BYTES"),
				[]byte("install_without_overwrite(temp_path, destination)"),
			} {
				if !bytes.Contains(source, required) {
					t.Errorf("embedded extractor is missing required policy fragment %q", required)
				}
			}
			if bytes.Contains(source, []byte("replace_file(temp_path, destination)")) {
				t.Fatal("embedded extractor still replaces an existing destination")
			}
			if count := bytes.Count(source, []byte("install_without_overwrite(temp_path, destination)")); count != 1 {
				t.Fatalf("expected one protected output installation call, got %d", count)
			}
		})
	}
}
