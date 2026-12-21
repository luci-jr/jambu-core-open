//go:build windows

package main

import (
	"errors"
	"fmt"
	"os"
	"testing"
)

func TestAcquireSingleInstanceLock(t *testing.T) {
	lockName := fmt.Sprintf("Local\\JambuCoreAgentTestLock_%d", os.Getpid())

	release, err := acquireSingleInstanceLock(lockName)
	if err != nil {
		t.Fatalf("primeira aquisição falhou: %v", err)
	}

	if _, err2 := acquireSingleInstanceLock(lockName); !errors.Is(err2, errAgentAlreadyRunning) {
		release()
		t.Fatalf("esperava errAgentAlreadyRunning na segunda aquisição, obteve: %v", err2)
	}

	release()

	release2, err3 := acquireSingleInstanceLock(lockName)
	if err3 != nil {
		t.Fatalf("reaquisição após release falhou: %v", err3)
	}
	release2()
}
