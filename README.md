# Monitor de Internet

Aplicativo para Windows que monitora a sua conexão em tempo real e registra toda vez que a internet cai.

## O que ele faz

- Abre numa janela própria, sem abas nem barra de endereço
- Mostra um **gráfico ao vivo do recebimento (download) e do envio (upload)**, lidos direto da placa de rede, sem baixar arquivos de teste e sem gastar dados
- Testa a conexão **a cada segundo** (Cloudflare, Google e OpenDNS). Se ficar **3 segundos sem resposta**, conta como queda
- Marca as quedas em vermelho no gráfico e lista cada uma com início, fim e duração
- Mostra latência, quedas do dia, tempo fora do ar e disponibilidade (%)
- Grava tudo em CSV (abre no Excel), na pasta `dados` ao lado do programa:
  - `quedas.csv` — cada queda
  - `medicoes_AAAA-MM-DD.csv` — download, upload, status e latência segundo a segundo
- Mostra a **qualidade da conexão** no último minuto: Excelente, Ótima, Boa, Mais ou menos, Baixa ou Muito baixa (pela pior medida entre latência, variação e perda de pacotes)
- Mostra **em qual rede** está monitorando: nome do Wi-Fi, banda (**2,4 GHz ou 5 GHz**), canal e sinal — ou "Cabo (Ethernet)"
- Opção de apitar quando a internet cair

## Como usar

1. Baixe o [`Monitor de Internet.exe`](download/Monitor%20de%20Internet.exe) (na página do arquivo, clique em **Download raw file**)
2. Dê dois cliques. Na primeira vez o Windows pode avisar que o programa não é assinado: clique em **Mais informações › Executar assim mesmo**
3. A janela do painel abre sozinha. Fechar a janela encerra o monitor; para continuar monitorando, minimize

É um único arquivo, sem instalação. Para usar em outro computador, basta copiar o `.exe`.

## Observação

No Windows 11 recente, o nome da rede Wi-Fi só aparece com a **Localização** ativada (Configurações › Privacidade e segurança › Localização). Sem ela, o resto funciona normalmente.

## Como funciona

- Escrito em Go, só com a biblioteca padrão
- O tráfego vem da API do Windows `GetIfTable2` (iphlpapi.dll), somando as placas de rede físicas conectadas
- O painel (`painel.html`) fica embutido no executável e é aberto no Microsoft Edge (ou Chrome) em modo aplicativo (`--app`), servido localmente em `127.0.0.1:47811`

## Compilar

```sh
GOOS=windows GOARCH=amd64 go build -trimpath -ldflags "-s -w -H windowsgui" -o "Monitor de Internet.exe" .
```

Fora do Windows, `go build .` gera uma versão de teste que lê `/proc/net/dev` (Linux) e serve o painel em http://127.0.0.1:47811.
