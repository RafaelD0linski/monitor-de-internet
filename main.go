// Monitor de Internet — aplicativo para Windows.
// Mede o tráfego real das placas de rede a cada segundo, detecta quedas,
// grava tudo em CSV e mostra um painel numa janela própria.
package main

import (
	_ "embed"
	"encoding/csv"
	"encoding/json"
	"fmt"
	"net"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"sync"
	"time"
)

//go:embed painel.html
var painelHTML []byte

const (
	porta           = 47811
	falhasParaQueda = 3
	timeoutTeste    = 1500 * time.Millisecond
	historicoMaximo = 24 * 3600
	fmtData         = "2006-01-02 15:04:05"
)

var alvos = []string{"1.1.1.1:443", "8.8.8.8:443", "1.1.1.1:53", "208.67.222.222:443"}

type Ponto struct {
	T      int64    `json:"t"`
	Down   float64  `json:"down"`
	Up     float64  `json:"up"`
	Online bool     `json:"online"`
	Lat    *float64 `json:"lat"`
}

type Queda struct {
	Inicio  int64   `json:"inicio"`
	Fim     *int64  `json:"fim"`
	Duracao float64 `json:"duracao"`
}

var (
	mu             sync.Mutex
	historico      []Ponto
	quedas         []Queda
	online         = true
	iniciado       = false
	latencia       *float64
	falhasSeguidas int
	primeiraFalha  time.Time
	quedaInicio    *time.Time
	inicioMonitor  = time.Now()
	segOnline      float64
	segTotal       float64
	interfaces     []string
	ultimoContato  = time.Now()

	pastaDados string
	arqQuedas  string
)

// ---------------- Teste de conexão ----------------

func testarConexao() (bool, *float64) {
	for _, a := range alvos {
		ini := time.Now()
		c, err := net.DialTimeout("tcp", a, timeoutTeste)
		if err == nil {
			c.Close()
			ms := float64(time.Since(ini).Microseconds()) / 1000
			return true, &ms
		}
	}
	return false, nil
}

// ---------------- Arquivos ----------------

func carregarQuedas() {
	f, err := os.Open(arqQuedas)
	if err != nil {
		f, err = os.Create(arqQuedas)
		if err == nil {
			f.WriteString("\uFEFFinicio;fim;duracao_segundos\r\n")
			f.Close()
		}
		return
	}
	defer f.Close()
	rd := csv.NewReader(f)
	rd.Comma = ';'
	rd.FieldsPerRecord = -1
	linhas, _ := rd.ReadAll()
	for i, l := range linhas {
		if i == 0 || len(l) < 3 {
			continue
		}
		ini, e1 := time.ParseInLocation(fmtData, l[0], time.Local)
		fim, e2 := time.ParseInLocation(fmtData, l[1], time.Local)
		dur, e3 := strconv.ParseFloat(l[2], 64)
		if e1 == nil && e2 == nil && e3 == nil {
			fm := fim.UnixMilli()
			quedas = append(quedas, Queda{ini.UnixMilli(), &fm, dur})
		}
	}
}

func anexar(caminho, cabecalho, linha string) {
	_, err := os.Stat(caminho)
	novo := os.IsNotExist(err)
	f, err := os.OpenFile(caminho, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0644)
	if err != nil {
		return
	}
	defer f.Close()
	if novo {
		f.WriteString("\uFEFF" + cabecalho + "\r\n")
	}
	f.WriteString(linha + "\r\n")
}

func num(v float64) string { return strconv.FormatFloat(v, 'f', 3, 64) }

// ---------------- Laços de medição ----------------

func lacoConexao() {
	for {
		ini := time.Now()
		ok, lat := testarConexao()
		agora := time.Now()
		mu.Lock()
		iniciado = true
		if ok {
			if quedaInicio != nil {
				fim := agora.UnixMilli()
				q := Queda{quedaInicio.UnixMilli(), &fim, agora.Sub(*quedaInicio).Seconds()}
				quedas = append(quedas, q)
				anexar(arqQuedas, "inicio;fim;duracao_segundos",
					fmt.Sprintf("%s;%s;%.0f", quedaInicio.Format(fmtData), agora.Format(fmtData), q.Duracao))
			}
			quedaInicio = nil
			falhasSeguidas = 0
			online = true
			latencia = lat
		} else {
			falhasSeguidas++
			latencia = nil
			if falhasSeguidas == 1 {
				primeiraFalha = ini
			}
			if falhasSeguidas >= falhasParaQueda && quedaInicio == nil {
				t := primeiraFalha
				quedaInicio = &t
			}
			if quedaInicio != nil {
				online = false
			}
		}
		mu.Unlock()
		if d := time.Second - time.Since(ini); d > 0 {
			time.Sleep(d)
		}
	}
}

func lacoTrafego() {
	recAnt, envAnt, _ := bytesRede()
	tAnt := time.Now()
	for {
		time.Sleep(time.Second)
		rec, env, nomes := bytesRede()
		t := time.Now()
		dt := t.Sub(tAnt).Seconds()
		var down, up float64
		if rec >= recAnt {
			down = float64(rec-recAnt) * 8 / dt / 1e6
		}
		if env >= envAnt {
			up = float64(env-envAnt) * 8 / dt / 1e6
		}
		recAnt, envAnt, tAnt = rec, env, t

		mu.Lock()
		p := Ponto{t.UnixMilli(), round3(down), round3(up), online, latencia}
		historico = append(historico, p)
		if len(historico) > historicoMaximo {
			historico = historico[len(historico)-historicoMaximo:]
		}
		interfaces = nomes
		segTotal += dt
		if online {
			segOnline += dt
		}
		mu.Unlock()

		latTxt := ""
		if p.Lat != nil {
			latTxt = strconv.FormatFloat(*p.Lat, 'f', 1, 64)
		}
		onTxt := "sim"
		if !p.Online {
			onTxt = "nao"
		}
		anexar(filepath.Join(pastaDados, "medicoes_"+t.Format("2006-01-02")+".csv"),
			"horario;download_mbps;upload_mbps;online;latencia_ms",
			fmt.Sprintf("%s;%s;%s;%s;%s", t.Format(fmtData), num(p.Down), num(p.Up), onTxt, latTxt))
	}
}

func round3(v float64) float64 { return float64(int64(v*1000+0.5)) / 1000 }

// ---------------- Servidor do painel ----------------

func apiEstado(w http.ResponseWriter, r *http.Request) {
	desde, _ := strconv.ParseInt(r.URL.Query().Get("desde"), 10, 64)
	mu.Lock()
	ultimoContato = time.Now()
	var pts []Ponto
	for i := len(historico) - 1; i >= 0 && historico[i].T > desde; i-- {
		pts = append(pts, historico[i])
	}
	for i, j := 0, len(pts)-1; i < j; i, j = i+1, j-1 {
		pts[i], pts[j] = pts[j], pts[i]
	}
	lista := append([]Queda{}, quedas...)
	if quedaInicio != nil {
		lista = append(lista, Queda{quedaInicio.UnixMilli(), nil, time.Since(*quedaInicio).Seconds()})
	}
	if len(lista) > 500 {
		lista = lista[len(lista)-500:]
	}
	disp := 100.0
	if segTotal > 0 {
		disp = segOnline / segTotal * 100
	}
	resp := map[string]any{
		"agora":           time.Now().UnixMilli(),
		"iniciado":        iniciado,
		"online":          online,
		"instavel":        falhasSeguidas > 0 && quedaInicio == nil,
		"latencia":        latencia,
		"inicioMonitor":   inicioMonitor.UnixMilli(),
		"disponibilidade": disp,
		"pontos":          pts,
		"quedas":          lista,
		"interfaces":      interfaces,
		"pastaDados":      pastaDados,
		"rede":            redeEmUso(),
	}
	mu.Unlock()
	w.Header().Set("Content-Type", "application/json")
	w.Header().Set("Cache-Control", "no-store")
	json.NewEncoder(w).Encode(resp)
}

func abrirPasta(w http.ResponseWriter, r *http.Request) {
	exec.Command("explorer", pastaDados).Start()
	w.WriteHeader(204)
}

// ---------------- Janela ----------------

func acharNavegador() string {
	cands := []string{
		filepath.Join(os.Getenv("ProgramFiles(x86)"), `Microsoft\Edge\Application\msedge.exe`),
		filepath.Join(os.Getenv("ProgramFiles"), `Microsoft\Edge\Application\msedge.exe`),
		filepath.Join(os.Getenv("ProgramFiles"), `Google\Chrome\Application\chrome.exe`),
		filepath.Join(os.Getenv("ProgramFiles(x86)"), `Google\Chrome\Application\chrome.exe`),
		filepath.Join(os.Getenv("LocalAppData"), `Google\Chrome\Application\chrome.exe`),
	}
	for _, c := range cands {
		if _, err := os.Stat(c); err == nil {
			return c
		}
	}
	return ""
}

// Abre a janela do aplicativo. Retorna true se ela foi aberta como janela própria.
func abrirJanela(url string) *exec.Cmd {
	nav := acharNavegador()
	if nav == "" {
		exec.Command("rundll32", "url.dll,FileProtocolHandler", url).Start()
		return nil
	}
	perfil := filepath.Join(os.Getenv("LocalAppData"), "MonitorDeInternet", "janela")
	os.MkdirAll(perfil, 0755)
	cmd := exec.Command(nav,
		"--app="+url,
		"--user-data-dir="+perfil,
		"--window-size=1280,900",
		"--no-first-run", "--no-default-browser-check",
		"--disable-background-timer-throttling",
		"--disable-renderer-backgrounding",
		"--disable-backgrounding-occluded-windows",
	)
	if cmd.Start() != nil {
		return nil
	}
	return cmd
}

func main() {
	exe, _ := os.Executable()
	pastaDados = filepath.Join(filepath.Dir(exe), "dados")
	os.MkdirAll(pastaDados, 0755)
	arqQuedas = filepath.Join(pastaDados, "quedas.csv")
	url := fmt.Sprintf("http://127.0.0.1:%d/", porta)

	ln, err := net.Listen("tcp", fmt.Sprintf("127.0.0.1:%d", porta))
	if err != nil {
		// Já está rodando: só abre outra janela.
		abrirJanela(url)
		return
	}

	if a := os.Getenv("MONITOR_ALVOS"); a != "" {
		alvos = strings.Split(a, ",")
	}
	carregarQuedas()
	go lacoConexao()
	go lacoTrafego()
	go lacoRede()

	mux := http.NewServeMux()
	mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		w.Write(painelHTML)
	})
	mux.HandleFunc("/api/estado", apiEstado)
	mux.HandleFunc("/api/abrir-pasta", abrirPasta)
	go http.Serve(ln, mux)

	janela := abrirJanela(url)
	janelaFechou := make(chan struct{})
	if janela != nil {
		go func() { janela.Wait(); close(janelaFechou) }()
	}

	// Encerra quando a janela for fechada (o painel para de pedir dados).
	limite := 20 * time.Second
	if janela == nil {
		limite = 3 * time.Minute
	}
	time.Sleep(15 * time.Second)
	for {
		time.Sleep(2 * time.Second)
		mu.Lock()
		semContato := time.Since(ultimoContato)
		mu.Unlock()
		parado := semContato > limite
		select {
		case <-janelaFechou:
			if semContato > 5*time.Second {
				os.Exit(0)
			}
		default:
		}
		if parado {
			os.Exit(0)
		}
	}
}
