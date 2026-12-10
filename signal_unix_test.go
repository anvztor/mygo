//go:build unix

package mygo

import (
	"bufio"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"strings"
	"syscall"
	"testing"
	"time"
)

// TestSystemTerm: where the system ends apps, SIGTERM ends the process
// before the system's grace runs out, after the quit listeners and OnQuit
// ran ("ok"), and even when the main thread is stuck ("stuck"), instead of
// quitting and staying until the system kills it.
func TestSystemTerm(t *testing.T) {
	exe, err := os.Executable()
	if err != nil {
		t.Fatal(err)
	}
	for mode, want := range map[string]string{
		"ok":    "ready\nwill true\nquit\n",
		"stuck": "ready\n",
	} {
		t.Run(mode, func(t *testing.T) {
			cmd := exec.Command(exe, "-test.run=^$")
			cmd.Env = append(os.Environ(), "MYGO_TEST_SYSTEM_TERM="+mode)
			stdout, err := cmd.StdoutPipe()
			if err != nil {
				t.Fatal(err)
			}
			if err := cmd.Start(); err != nil {
				t.Fatal(err)
			}
			var out strings.Builder
			lines := bufio.NewScanner(stdout)
			if !lines.Scan() || lines.Text() != "ready" {
				_ = cmd.Process.Kill()
				t.Fatalf("no ready: %q", lines.Text())
			}
			out.WriteString("ready\n")
			start := time.Now()
			if err := cmd.Process.Signal(syscall.SIGTERM); err != nil {
				t.Fatal(err)
			}
			for lines.Scan() {
				out.WriteString(lines.Text() + "\n")
			}
			err = cmd.Wait()
			took := time.Since(start)
			var exit *exec.ExitError
			if !errors.As(err, &exit) {
				t.Fatalf("exit: %v", err)
			}
			if ws, ok := exit.Sys().(syscall.WaitStatus); !ok || !ws.Signaled() || ws.Signal() != syscall.SIGTERM {
				t.Errorf("not ended by SIGTERM: %v", err)
			}
			if took > 2*time.Second {
				t.Errorf("took %v to end", took)
			}
			if out.String() != want {
				t.Errorf("output:\n%s\nwant:\n%s", out.String(), want)
			}
		})
	}
}

// systemTerm is a helper process for TestSystemTerm: an app where the
// system ends apps, whose quit leaves the process running (as a phone's
// does), with a main thread that is free ("ok") or stuck ("stuck").
func systemTerm(mode string) {
	systemEndsProcess = true
	termGrace = 300 * time.Millisecond
	fb.IgnoresQuit = true
	stopGrace = 0
	App.OnWindowAllClosed(func() {})
	App.OnWillQuit(func(e *QuitEvent) { fmt.Println("will", e.SessionEnding) })
	App.OnQuit(func() { fmt.Println("quit") })
	App.WhenReady(func() {
		NewWindow(WindowOptions{})
		fmt.Println("ready")
		if mode == "stuck" {
			postMain(func() { time.Sleep(time.Hour) })
		}
	})
	App.Run()
	fmt.Println("the loop stopped")
	os.Exit(1)
}
