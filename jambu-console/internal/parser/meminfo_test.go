package parser

import (
	"runtime"
	"testing"
)

func TestReadSystemMeminfo(t *testing.T) {
	used, total, pct, swapUsed, swapTotal := readSystemMeminfo()
	if runtime.GOOS == "windows" || runtime.GOOS == "linux" {
		if total <= 0 {
			t.Fatalf("esperava RAM total > 0, obteve total=%v used=%v pct=%v", total, used, pct)
		}
		if used < 0 || used > total*1.1 {
			t.Fatalf("RAM usada fora da faixa esperada: used=%v total=%v", used, total)
		}
		if pct < 0 || pct > 100 {
			t.Fatalf("percentual de RAM inválido: %d", pct)
		}
		if swapUsed < 0 || swapTotal < 0 {
			t.Fatalf("swap negativo: used=%v total=%v", swapUsed, swapTotal)
		}
	}
}
