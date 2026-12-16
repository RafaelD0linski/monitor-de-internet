//go:build !windows

package main

import (
	"os"
	"strconv"
	"strings"
)

// Só para testes fora do Windows: lê /proc/net/dev.
func bytesRede() (uint64, uint64, []string) {
	d, _ := os.ReadFile("/proc/net/dev")
	var rec, env uint64
	var nomes []string
	for _, l := range strings.Split(string(d), "\n")[2:] {
		p := strings.Fields(strings.ReplaceAll(l, ":", " "))
		if len(p) < 10 || p[0] == "lo" {
			continue
		}
		r, _ := strconv.ParseUint(p[1], 10, 64)
		e, _ := strconv.ParseUint(p[9], 10, 64)
		rec += r
		env += e
		nomes = append(nomes, p[0])
	}
	return rec, env, nomes
}
