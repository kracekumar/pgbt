package daemon

import (
	"os"
	"os/exec"
	"syscall"
)

const daemonEnv = "PGBT_DAEMON"

// IsDaemonized reports whether the current process is already daemonized.
func IsDaemonized() bool {
	return os.Getenv(daemonEnv) == "1"
}

// Spawn starts a detached child process with the same arguments.
func Spawn(args []string, logPath string) error {
	cmd := exec.Command(args[0], args[1:]...)
	cmd.Env = append(os.Environ(), daemonEnv+"=1")
	cmd.SysProcAttr = &syscall.SysProcAttr{Setsid: true}

	stdin, err := os.OpenFile("/dev/null", os.O_RDONLY, 0)
	if err != nil {
		return err
	}
	defer stdin.Close()
	cmd.Stdin = stdin

	stdout, stderr, err := redirectOutputs(logPath)
	if err != nil {
		return err
	}
	if stdout != nil {
		defer stdout.Close()
		cmd.Stdout = stdout
	}
	if stderr != nil {
		defer stderr.Close()
		cmd.Stderr = stderr
	}

	return cmd.Start()
}

func redirectOutputs(logPath string) (*os.File, *os.File, error) {
	if logPath == "" || logPath == "-" {
		return nil, nil, nil
	}

	file, err := os.OpenFile(logPath, os.O_CREATE|os.O_APPEND|os.O_WRONLY, 0644)
	if err != nil {
		return nil, nil, err
	}

	return file, file, nil
}
