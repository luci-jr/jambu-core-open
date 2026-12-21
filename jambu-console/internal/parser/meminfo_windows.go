//go:build windows

package parser

import (
	"syscall"
	"unsafe"
)

type memoryStatusEx struct {
	dwLength                uint32
	dwMemoryLoad            uint32
	ullTotalPhys            uint64
	ullAvailPhys            uint64
	ullTotalPageFile        uint64
	ullAvailPageFile        uint64
	ullTotalVirtual         uint64
	ullAvailVirtual         uint64
	ullAvailExtendedVirtual uint64
}

var (
	kernel32DLL              = syscall.NewLazyDLL("kernel32.dll")
	procGlobalMemoryStatusEx = kernel32DLL.NewProc("GlobalMemoryStatusEx")
)

func readSystemMeminfo() (ramUsedGB, ramTotalGB float64, ramPct int, swapUsedGB, swapTotalGB float64) {
	var mem memoryStatusEx
	mem.dwLength = uint32(unsafe.Sizeof(mem))

	r1, _, _ := procGlobalMemoryStatusEx.Call(uintptr(unsafe.Pointer(&mem)))
	if r1 == 0 || mem.ullTotalPhys == 0 {
		return
	}

	const bytesPerGB = 1024.0 * 1024.0 * 1024.0
	ramTotalGB = float64(mem.ullTotalPhys) / bytesPerGB
	usedPhys := uint64(0)
	if mem.ullTotalPhys > mem.ullAvailPhys {
		usedPhys = mem.ullTotalPhys - mem.ullAvailPhys
	}
	ramUsedGB = float64(usedPhys) / bytesPerGB
	ramPct = int(mem.dwMemoryLoad)

	// No Windows, ullTotalPageFile = RAM física + arquivo de paginação (commit limit).
	// Subtraímos ullTotalPhys para obter apenas o Swap/Pagefile real.
	if mem.ullTotalPageFile > mem.ullTotalPhys {
		swapTotalBytes := mem.ullTotalPageFile - mem.ullTotalPhys
		swapAvailBytes := uint64(0)
		if mem.ullAvailPageFile > mem.ullAvailPhys {
			swapAvailBytes = mem.ullAvailPageFile - mem.ullAvailPhys
		}
		if swapAvailBytes > swapTotalBytes {
			swapAvailBytes = swapTotalBytes
		}
		swapTotalGB = float64(swapTotalBytes) / bytesPerGB
		swapUsedGB = float64(swapTotalBytes-swapAvailBytes) / bytesPerGB
	}
	return
}
