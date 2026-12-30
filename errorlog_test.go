package main

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestErrorLogIsWrittenOnlyOnFailure(t *testing.T) {
	root := t.TempDir()
	path := filepath.Join(root, errorLogName)
	errorLogStarted = false
	say := func(text string, ok bool) {
		logged(root, "test", func() bool {
			fmt.Println(text)
			fmt.Fprintln(os.Stderr, text+"-stderr")
			return ok
		})
	}
	say("success", true)
	if _, err := os.Stat(path); !os.IsNotExist(err) {
		t.Fatal("log written for a successful operation")
	}
	if err := os.WriteFile(path, []byte("previous run"), 0o644); err != nil {
		t.Fatal(err)
	}
	say("first", false)
	say("second", false)
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{"first", "first-stderr", "second"} {
		if !strings.Contains(string(data), want) {
			t.Fatalf("log misses %q: %s", want, data)
		}
	}
	if strings.Contains(string(data), "previous run") || strings.Contains(string(data), "success") {
		t.Fatalf("stale content in log: %s", data)
	}
}
