package main

import (
	"syscall"
	"unsafe"
)

// ---------------- Contadores de rede (Windows: iphlpapi.GetIfTable2) ----------------

var (
	iphlpapi        = syscall.NewLazyDLL("iphlpapi.dll")
	procGetIfTable2 = iphlpapi.NewProc("GetIfTable2")
	procFreeMib     = iphlpapi.NewProc("FreeMibTable")
)

const tamLinha = 1352 // sizeof(MIB_IF_ROW2) em x64

func le64(b []byte, o int) uint64 {
	var v uint64
	for i := 7; i >= 0; i-- {
		v = v<<8 | uint64(b[o+i])
	}
	return v
}
func le32(b []byte, o int) uint32 {
	return uint32(b[o]) | uint32(b[o+1])<<8 | uint32(b[o+2])<<16 | uint32(b[o+3])<<24
}
func utf16z(b []byte, o, max int) string {
	r := []rune{}
	for i := 0; i < max; i++ {
		c := uint16(b[o+2*i]) | uint16(b[o+2*i+1])<<8
		if c == 0 {
			break
		}
		r = append(r, rune(c))
	}
	return string(r)
}

// Retorna bytes recebidos, enviados e o nome das placas somadas.
func bytesRede() (uint64, uint64, []string) {
	var tabela uintptr
	r, _, _ := procGetIfTable2.Call(uintptr(unsafe.Pointer(&tabela)))
	if r != 0 || tabela == 0 {
		return 0, 0, nil
	}
	defer procFreeMib.Call(tabela)
	n := int(*(*uint32)(unsafe.Pointer(tabela)))
	b := unsafe.Slice((*byte)(unsafe.Pointer(tabela)), 8+n*tamLinha)

	somar := func(soHardware bool) (uint64, uint64, []string) {
		var rec, env uint64
		var nomes []string
		for i := 0; i < n; i++ {
			o := 8 + i*tamLinha
			tipo := le32(b, o+1128)
			flags := b[o+1152]
			oper := le32(b, o+1156)
			hardware := flags&1 != 0
			filtro := flags&2 != 0
			if tipo == 24 || filtro || oper != 1 { // 24 = loopback; 1 = conectada
				continue
			}
			if soHardware && !hardware {
				continue
			}
			rec += le64(b, o+1208)
			env += le64(b, o+1280)
			nomes = append(nomes, utf16z(b, o+28, 257))
		}
		return rec, env, nomes
	}
	rec, env, nomes := somar(true)
	if len(nomes) == 0 {
		rec, env, nomes = somar(false)
	}
	return rec, env, nomes
}
