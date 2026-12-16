package main

import (
	"strconv"
	"strings"
	"sync"
	"time"
)

// Rede guarda a rede Wi-Fi em uso (vem do "netsh wlan show interfaces").
type Rede struct {
	Tipo   string `json:"tipo"`  // "wifi", "cabo" ou ""
	Nome   string `json:"nome"`  // SSID
	Banda  string `json:"banda"` // "2,4 GHz", "5 GHz", "6 GHz"
	Canal  string `json:"canal"`
	Sinal  string `json:"sinal"`  // "92%"
	Padrao string `json:"padrao"` // ex.: 802.11ax
	TaxaRx string `json:"taxaRx"` // Mbps negociados com o roteador
	Aviso  string `json:"aviso"`
}

var (
	muRede    sync.Mutex
	redeAtual Rede
)

func valor(linha string) (string, string, bool) {
	i := strings.Index(linha, ":")
	if i < 0 {
		return "", "", false
	}
	return strings.ToLower(strings.TrimSpace(linha[:i])), strings.TrimSpace(linha[i+1:]), true
}

func bandaPorCanal(c string) string {
	n, err := strconv.Atoi(c)
	if err != nil {
		return ""
	}
	if n >= 1 && n <= 14 {
		return "2,4 GHz"
	}
	if n >= 32 && n <= 177 {
		return "5 GHz"
	}
	return ""
}

// interpretarNetsh lê a saída (em inglês ou português) do netsh.
func interpretarNetsh(saida string) Rede {
	var r Rede
	low := strings.ToLower(saida)
	if strings.Contains(low, "location") || strings.Contains(low, "localiza") {
		if !strings.Contains(low, "ssid") {
			r.Aviso = "Ative a Localização do Windows (Configurações › Privacidade › Localização) para ver o nome da rede Wi-Fi"
			return r
		}
	}
	conectado := false
	for _, l := range strings.Split(saida, "\n") {
		k, v, ok := valor(l)
		if !ok || v == "" {
			continue
		}
		switch {
		case k == "ssid":
			r.Nome = v
		case k == "state" || k == "estado":
			lv := strings.ToLower(v)
			conectado = strings.HasPrefix(lv, "connected") || strings.HasPrefix(lv, "conectado")
		case k == "band" || k == "banda":
			r.Banda = strings.Replace(v, "2.4", "2,4", 1)
		case k == "channel" || k == "canal":
			r.Canal = v
		case k == "signal" || k == "sinal":
			r.Sinal = strings.ReplaceAll(v, " ", "")
		case k == "radio type" || strings.HasPrefix(k, "tipo de r"):
			r.Padrao = v
		case strings.HasPrefix(k, "receive rate") || strings.HasPrefix(k, "taxa de recep"):
			r.TaxaRx = v
		}
	}
	if !conectado || r.Nome == "" {
		return Rede{}
	}
	r.Tipo = "wifi"
	if r.Banda == "" {
		r.Banda = bandaPorCanal(r.Canal)
	}
	return r
}

func lacoRede() {
	for {
		r := lerWifi()
		if r.Tipo == "" && r.Aviso == "" {
			mu.Lock()
			temPlaca := len(interfaces) > 0
			mu.Unlock()
			if temPlaca {
				r.Tipo = "cabo"
			}
		}
		muRede.Lock()
		redeAtual = r
		muRede.Unlock()
		time.Sleep(10 * time.Second)
	}
}

func redeEmUso() Rede {
	muRede.Lock()
	defer muRede.Unlock()
	return redeAtual
}
