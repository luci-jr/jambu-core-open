//go:build !windows

package main

// acquireSingleInstanceLock é no-op fora do Windows.
func acquireSingleInstanceLock(_ string) (func(), error) {
	return func() {}, nil
}
