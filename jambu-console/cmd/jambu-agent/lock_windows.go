//go:build windows

package main

import (
	"errors"
	"fmt"
	"syscall"
	"unsafe"
)

const errorAlreadyExists = syscall.Errno(183)

var (
	kernel32Mutex     = syscall.NewLazyDLL("kernel32.dll")
	procCreateMutexW  = kernel32Mutex.NewProc("CreateMutexW")
)

var errAgentAlreadyRunning = errors.New("outra instância do jambu-agent já está em execução")

// acquireSingleInstanceLock garante apenas uma instância local via Named Mutex do Windows.
func acquireSingleInstanceLock(name string) (func(), error) {
	namePtr, err := syscall.UTF16PtrFromString(name)
	if err != nil {
		return nil, fmt.Errorf("nome de mutex inválido: %w", err)
	}

	handle, _, callErr := procCreateMutexW.Call(
		0,
		0,
		uintptr(unsafe.Pointer(namePtr)),
	)
	if handle == 0 {
		return nil, fmt.Errorf("falha ao criar mutex: %w", callErr)
	}

	if errors.Is(callErr, errorAlreadyExists) {
		_ = syscall.CloseHandle(syscall.Handle(handle))
		return nil, errAgentAlreadyRunning
	}

	return func() {
		_ = syscall.CloseHandle(syscall.Handle(handle))
	}, nil
}
