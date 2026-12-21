//go:build !windows

package parser

func readSystemMeminfo() (ramUsedGB, ramTotalGB float64, ramPct int, swapUsedGB, swapTotalGB float64) {
	return readProcMeminfo()
}
