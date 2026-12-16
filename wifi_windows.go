package main

import (
	"os/exec"
	"syscall"
)

func lerWifi() Rede {
	cmd := exec.Command("cmd", "/c", "chcp 65001 >nul & netsh wlan show interfaces")
	cmd.SysProcAttr = &syscall.SysProcAttr{HideWindow: true, CreationFlags: 0x08000000}
	out, err := cmd.Output()
	if err != nil && len(out) == 0 {
		return Rede{}
	}
	return interpretarNetsh(string(out))
}
