package utils

import (
	"context"
	"fmt"
	"os"
	"os/exec"
	"os/signal"
	"runtime"
	"sync"
	"syscall"
	"time"
)

var (
	interruptCtx, interruptCancel = context.WithCancel(context.Background())
	interruptMu                   sync.Mutex
	trackedTemps                  = map[string]bool{}
	activeProcesses               int
)

// Interrupted reports whether Ctrl+C or a termination request was received.
func Interrupted() bool { return interruptCtx.Err() != nil }

// TrackTemp registers a temporary directory for removal on interruption. The
// returned function removes it and drops the registration.
func TrackTemp(path string) func() {
	interruptMu.Lock()
	trackedTemps[path] = true
	interruptMu.Unlock()
	return func() {
		_ = os.RemoveAll(path)
		interruptMu.Lock()
		delete(trackedTemps, path)
		interruptMu.Unlock()
	}
}

// Command builds a child process that is stopped when the program is
// interrupted. The child first gets a chance to run its own cleanup.
func Command(name string, args ...string) *exec.Cmd {
	cmd := exec.CommandContext(interruptCtx, name, args...)
	cmd.Cancel = func() error {
		if runtime.GOOS == "windows" {
			return nil // the console already delivered Ctrl+C; WaitDelay kills stragglers
		}
		return cmd.Process.Signal(os.Interrupt)
	}
	cmd.WaitDelay = 5 * time.Second
	return cmd
}

// Run runs cmd while counting it, so that cleanup waits for it to exit.
func Run(cmd *exec.Cmd) error {
	interruptMu.Lock()
	activeProcesses++
	interruptMu.Unlock()
	defer func() {
		interruptMu.Lock()
		activeProcesses--
		interruptMu.Unlock()
	}()
	return cmd.Run()
}

// Exit ends the program, reporting status 130 if it was interrupted.
func Exit(code int) {
	if Interrupted() {
		for _, remove := range tracked() {
			_ = os.RemoveAll(remove)
		}
		code = 130
	}
	os.Exit(code)
}

func tracked() []string {
	interruptMu.Lock()
	defer interruptMu.Unlock()
	paths := make([]string, 0, len(trackedTemps))
	for path := range trackedTemps {
		paths = append(paths, path)
	}
	return paths
}

// HandleInterrupts stops child processes and removes temporary directories on
// Ctrl+C or termination, then exits with status 130.
func HandleInterrupts() {
	signals := make(chan os.Signal, 1)
	signal.Notify(signals, os.Interrupt, syscall.SIGTERM)
	go func() {
		<-signals
		interruptCancel()
		fmt.Fprintln(os.Stderr, "\n  ! 已中斷，正在清理暫存檔…")
		deadline := time.Now().Add(10 * time.Second)
		for time.Now().Before(deadline) {
			interruptMu.Lock()
			running := activeProcesses
			interruptMu.Unlock()
			if running == 0 {
				break
			}
			time.Sleep(100 * time.Millisecond)
		}
		// Give the callers' deferred cleanup a moment before sweeping.
		time.Sleep(300 * time.Millisecond)
		interruptMu.Lock()
		for path := range trackedTemps {
			if err := os.RemoveAll(path); err != nil {
				fmt.Fprintf(os.Stderr, "  ! 無法刪除暫存目錄 %s：%v\n", path, err)
			}
		}
		interruptMu.Unlock()
		os.Exit(130)
	}()
}
