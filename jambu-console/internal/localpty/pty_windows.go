//go:build windows

package localpty

import (
	"fmt"
	"os"
	"os/exec"
	"strings"
	"sync"
	"syscall"
	"unsafe"
)

// Session representa um terminal PTY multiplataforma.
type Session interface {
	Read(p []byte) (int, error)
	Write(p []byte) (int, error)
	Resize(cols, rows uint16) error
	Close() error
}

var (
	kernel32                           = syscall.NewLazyDLL("kernel32.dll")
	procCreatePseudoConsole            = kernel32.NewProc("CreatePseudoConsole")
	procResizePseudoConsole            = kernel32.NewProc("ResizePseudoConsole")
	procClosePseudoConsole             = kernel32.NewProc("ClosePseudoConsole")
	procInitializeProcThreadAttrList   = kernel32.NewProc("InitializeProcThreadAttributeList")
	procUpdateProcThreadAttribute      = kernel32.NewProc("UpdateProcThreadAttribute")
	procDeleteProcThreadAttributeList  = kernel32.NewProc("DeleteProcThreadAttributeList")
	procCreateProcessW                 = kernel32.NewProc("CreateProcessW")
)

const (
	procThreadAttributePseudoconsole = 0x00020016
	extendedStartupinfoPresent       = 0x00080000
	createUnicodeEnvironment         = 0x00000400
)

type startupInfoEx struct {
	StartupInfo   syscall.StartupInfo
	AttributeList unsafe.Pointer
}

type windowsSession struct {
	hPC      syscall.Handle
	inWrite  *os.File
	outRead  *os.File
	proc     syscall.Handle
	thread   syscall.Handle
	closeMu  sync.Mutex
	closed   bool
}

func packCoord(cols, rows uint16) uintptr {
	return uintptr((uint32(rows) << 16) | uint32(cols))
}

func buildCommandLine(shell string, args []string) string {
	parts := make([]string, 0, 1+len(args))
	parts = append(parts, syscall.EscapeArg(shell))
	for _, a := range args {
		parts = append(parts, syscall.EscapeArg(a))
	}
	return strings.Join(parts, " ")
}

func buildEnvBlock(env []string) (*uint16, error) {
	if len(env) == 0 {
		return nil, nil
	}
	var block []uint16
	for _, kv := range env {
		u16, err := syscall.UTF16FromString(kv)
		if err != nil {
			return nil, err
		}
		block = append(block, u16...)
	}
	block = append(block, 0)
	return &block[0], nil
}

// Start inicia um processo acoplado ao ConPTY nativo do Windows.
func Start(shell string, args []string, dir string, env []string, cols, rows uint16) (Session, error) {
	if cols == 0 {
		cols = 120
	}
	if rows == 0 {
		rows = 30
	}
	if shell == "" {
		if ps, err := exec.LookPath("powershell.exe"); err == nil {
			shell = ps
			if len(args) == 0 {
				args = []string{"-NoLogo"}
			}
		} else {
			shell = "cmd.exe"
		}
	}

	var inRead, inWrite, outRead, outWrite syscall.Handle
	if err := syscall.CreatePipe(&inRead, &inWrite, nil, 0); err != nil {
		return nil, fmt.Errorf("CreatePipe(in): %w", err)
	}
	if err := syscall.CreatePipe(&outRead, &outWrite, nil, 0); err != nil {
		_ = syscall.CloseHandle(inRead)
		_ = syscall.CloseHandle(inWrite)
		return nil, fmt.Errorf("CreatePipe(out): %w", err)
	}

	var hPC syscall.Handle
	r1, _, err := procCreatePseudoConsole.Call(
		packCoord(cols, rows),
		uintptr(inRead),
		uintptr(outWrite),
		0,
		uintptr(unsafe.Pointer(&hPC)),
	)
	_ = syscall.CloseHandle(inRead)
	_ = syscall.CloseHandle(outWrite)
	if r1 != 0 {
		_ = syscall.CloseHandle(inWrite)
		_ = syscall.CloseHandle(outRead)
		return nil, fmt.Errorf("CreatePseudoConsole falhou (HRESULT 0x%x): %w", r1, err)
	}

	var attrSize uintptr
	_, _, _ = procInitializeProcThreadAttrList.Call(0, 1, 0, uintptr(unsafe.Pointer(&attrSize)))
	attrBuf := make([]byte, attrSize)
	attrList := unsafe.Pointer(&attrBuf[0])
	r2, _, err := procInitializeProcThreadAttrList.Call(uintptr(attrList), 1, 0, uintptr(unsafe.Pointer(&attrSize)))
	if r2 == 0 {
		_, _, _ = procClosePseudoConsole.Call(uintptr(hPC))
		_ = syscall.CloseHandle(inWrite)
		_ = syscall.CloseHandle(outRead)
		return nil, fmt.Errorf("InitializeProcThreadAttributeList: %w", err)
	}
	defer procDeleteProcThreadAttributeList.Call(uintptr(attrList))

	r3, _, err := procUpdateProcThreadAttribute.Call(
		uintptr(attrList),
		0,
		uintptr(procThreadAttributePseudoconsole),
		uintptr(hPC),
		unsafe.Sizeof(hPC),
		0,
		0,
	)
	if r3 == 0 {
		_, _, _ = procClosePseudoConsole.Call(uintptr(hPC))
		_ = syscall.CloseHandle(inWrite)
		_ = syscall.CloseHandle(outRead)
		return nil, fmt.Errorf("UpdateProcThreadAttribute: %w", err)
	}

	cmdLineStr := buildCommandLine(shell, args)
	cmdLine, err := syscall.UTF16PtrFromString(cmdLineStr)
	if err != nil {
		_, _, _ = procClosePseudoConsole.Call(uintptr(hPC))
		_ = syscall.CloseHandle(inWrite)
		_ = syscall.CloseHandle(outRead)
		return nil, err
	}

	var dirPtr *uint16
	if dir != "" {
		dirPtr, err = syscall.UTF16PtrFromString(dir)
		if err != nil {
			_, _, _ = procClosePseudoConsole.Call(uintptr(hPC))
			_ = syscall.CloseHandle(inWrite)
			_ = syscall.CloseHandle(outRead)
			return nil, err
		}
	}

	envPtr, err := buildEnvBlock(env)
	if err != nil {
		_, _, _ = procClosePseudoConsole.Call(uintptr(hPC))
		_ = syscall.CloseHandle(inWrite)
		_ = syscall.CloseHandle(outRead)
		return nil, err
	}

	var siEx startupInfoEx
	siEx.StartupInfo.Cb = uint32(unsafe.Sizeof(siEx))
	siEx.AttributeList = attrList

	var pi syscall.ProcessInformation
	flags := uint32(extendedStartupinfoPresent | createUnicodeEnvironment)
	r4, _, err := procCreateProcessW.Call(
		0,
		uintptr(unsafe.Pointer(cmdLine)),
		0,
		0,
		0,
		uintptr(flags),
		uintptr(unsafe.Pointer(envPtr)),
		uintptr(unsafe.Pointer(dirPtr)),
		uintptr(unsafe.Pointer(&siEx)),
		uintptr(unsafe.Pointer(&pi)),
	)
	if r4 == 0 {
		_, _, _ = procClosePseudoConsole.Call(uintptr(hPC))
		_ = syscall.CloseHandle(inWrite)
		_ = syscall.CloseHandle(outRead)
		return nil, fmt.Errorf("CreateProcessW(%s): %w", cmdLineStr, err)
	}

	return &windowsSession{
		hPC:     hPC,
		inWrite: os.NewFile(uintptr(inWrite), "conpty-in"),
		outRead: os.NewFile(uintptr(outRead), "conpty-out"),
		proc:    pi.Process,
		thread:  pi.Thread,
	}, nil
}

func (s *windowsSession) Read(p []byte) (int, error) {
	return s.outRead.Read(p)
}

func (s *windowsSession) Write(p []byte) (int, error) {
	return s.inWrite.Write(p)
}

func (s *windowsSession) Resize(cols, rows uint16) error {
	r1, _, err := procResizePseudoConsole.Call(uintptr(s.hPC), packCoord(cols, rows))
	if r1 != 0 {
		return fmt.Errorf("ResizePseudoConsole (HRESULT 0x%x): %w", r1, err)
	}
	return nil
}

func (s *windowsSession) Close() error {
	s.closeMu.Lock()
	defer s.closeMu.Unlock()
	if s.closed {
		return nil
	}
	s.closed = true

	if s.hPC != 0 {
		_, _, _ = procClosePseudoConsole.Call(uintptr(s.hPC))
	}
	if s.inWrite != nil {
		_ = s.inWrite.Close()
	}
	if s.outRead != nil {
		_ = s.outRead.Close()
	}
	if s.proc != 0 {
		_ = syscall.TerminateProcess(s.proc, 0)
		_ = syscall.CloseHandle(s.proc)
	}
	if s.thread != 0 {
		_ = syscall.CloseHandle(s.thread)
	}
	return nil
}
