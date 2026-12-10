package main

import (
	"fmt"
	"os"
	"testing"
)

func BenchmarkAudit(b *testing.B) {
	p := b.TempDir() + "/event"
	if err := os.WriteFile(p, []byte(`[{"type":"buy"}]`), 0600); err != nil {
		b.Fatal(err)
	}
	files := make([]string, 100)
	for i := range files {
		files[i] = p
	}
	for _, n := range []int{1, 4, 8} {
		b.Run(fmt.Sprint(n), func(b *testing.B) {
			for b.Loop() {
				process(files, n)
			}
		})
	}
}
