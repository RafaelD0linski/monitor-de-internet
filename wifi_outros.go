//go:build !windows

package main

import "os"

// Fora do Windows (só para testes): lê um arquivo de exemplo, se existir.
func lerWifi() Rede {
	b, err := os.ReadFile(os.Getenv("MONITOR_NETSH_TESTE"))
	if err != nil {
		return Rede{}
	}
	return interpretarNetsh(string(b))
}
