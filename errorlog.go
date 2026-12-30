package main

import (
	"bytes"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"sync"
	"time"
)

const (
	errorLogName  = "unren.log"
	errorLogLimit = 4 << 20 // keep the end of very long output
)

// The first failure of a run replaces the previous log; later ones append.
var errorLogStarted bool

type tailBuffer struct {
	mu   sync.Mutex
	data bytes.Buffer
}

func (b *tailBuffer) Write(p []byte) (int, error) {
	b.mu.Lock()
	defer b.mu.Unlock()
	b.data.Write(p)
	if extra := b.data.Len() - errorLogLimit; extra > 0 {
		b.data.Next(extra)
	}
	return len(p), nil
}

// logged runs an operation while copying its console output, and saves that
// output to <game>/unren.log if the operation fails.
func logged(root, title string, operation func() bool) bool {
	captured := &tailBuffer{}
	var wg sync.WaitGroup
	var restore []func()
	for _, stream := range []**os.File{&os.Stdout, &os.Stderr} {
		reader, writer, err := os.Pipe()
		if err != nil {
			continue // logging is optional; the operation must still run
		}
		original := *stream
		*stream = writer
		wg.Add(1)
		go func() {
			defer wg.Done()
			defer reader.Close()
			_, _ = io.Copy(io.MultiWriter(captured, original), reader)
		}()
		restore = append(restore, func() {
			*stream = original
			_ = writer.Close()
		})
	}
	finish := sync.OnceFunc(func() {
		for _, undo := range restore {
			undo()
		}
		wg.Wait()
	})
	defer finish()

	ok := operation()
	finish()
	if !ok {
		saveErrorLog(filepath.Join(root, errorLogName), title, captured.data.Bytes())
	}
	return ok
}

func saveErrorLog(path, title string, output []byte) {
	flags := os.O_WRONLY | os.O_CREATE | os.O_TRUNC
	if errorLogStarted {
		flags = os.O_WRONLY | os.O_CREATE | os.O_APPEND
	}
	file, err := os.OpenFile(path, flags, 0o644)
	if err == nil {
		_, err = fmt.Fprintf(file, "==== UnRen-Go v%s｜%s｜%s ====\n%s\n", version,
			time.Now().Format("2006-01-02 15:04:05"), title, output)
		if closeErr := file.Close(); err == nil {
			err = closeErr
		}
	}
	if err != nil {
		fmt.Fprintf(os.Stderr, "  ! 無法寫入錯誤記錄：%v\n", err)
		return
	}
	errorLogStarted = true
	fmt.Printf("  錯誤記錄已存到：%s\n", path)
}
