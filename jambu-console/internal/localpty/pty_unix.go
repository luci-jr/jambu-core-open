//go:build !windows

package localpty

import (
	"os"
	"os/exec"

	"github.com/creack/pty"
)

// Session representa um terminal PTY multiplataforma.
type Session interface {
	Read(p []byte) (int, error)
	Write(p []byte) (int, error)
	Resize(cols, rows uint16) error
	Close() error
}

type unixSession struct {
	file *os.File
	cmd  *exec.Cmd
}

// Start inicia um processo acoplado a um PTY Unix.
func Start(shell string, args []string, dir string, env []string, cols, rows uint16) (Session, error) {
	if cols == 0 {
		cols = 120
	}
	if rows == 0 {
		rows = 30
	}

	cmd := exec.Command(shell, args...)
	cmd.Dir = dir
	cmd.Env = env

	ptyFile, err := pty.StartWithSize(cmd, &pty.Winsize{
		Rows: rows,
		Cols: cols,
	})
	if err != nil {
		return nil, err
	}

	return &unixSession{file: ptyFile, cmd: cmd}, nil
}

func (s *unixSession) Read(p []byte) (int, error) {
	return s.file.Read(p)
}

func (s *unixSession) Write(p []byte) (int, error) {
	return s.file.Write(p)
}

func (s *unixSession) Resize(cols, rows uint16) error {
	return pty.Setsize(s.file, &pty.Winsize{Rows: rows, Cols: cols})
}

func (s *unixSession) Close() error {
	err := s.file.Close()
	if s.cmd != nil && s.cmd.Process != nil {
		_ = s.cmd.Process.Kill()
	}
	return err
}
