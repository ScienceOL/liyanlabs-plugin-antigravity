package process

import (
	"os"
	"os/exec"
	"runtime"
	"testing"
	"time"
)

func TestIsPIDAlive(tester *testing.T) {
	if !IsPIDAlive(os.Getpid()) {
		tester.Fatalf("expected current process PID %d to be alive", os.Getpid())
	}
	if IsPIDAlive(0) || IsPIDAlive(-42) {
		tester.Fatalf("expected non-positive PIDs to be reported dead")
	}
}

func TestGuardTerminatesChild(tester *testing.T) {
	var command *exec.Cmd
	if runtime.GOOS == "windows" {
		command = exec.Command("cmd", "/c", "ping -n 30 127.0.0.1 >nul")
	} else {
		command = exec.Command("sleep", "30")
	}
	PrepareCommand(command)
	if err := command.Start(); err != nil {
		tester.Fatalf("start child: %v", err)
	}
	childPID := command.Process.Pid
	if !IsPIDAlive(childPID) {
		tester.Fatalf("expected started child PID %d to be alive", childPID)
	}
	guard, err := Attach(command)
	if err != nil {
		tester.Fatalf("attach guard: %v", err)
	}
	done := make(chan error, 1)
	go func() {
		done <- command.Wait()
	}()
	if err := guard.Terminate(50 * time.Millisecond); err != nil {
		tester.Fatalf("terminate guard: %v", err)
	}
	select {
	case <-done:
	case <-time.After(3 * time.Second):
		tester.Fatalf("child process did not exit after guard termination")
	}
}
