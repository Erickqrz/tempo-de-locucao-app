# Tempo de Locução

Calculadora do tempo de leitura de uma fala.

**Use direto no navegador (e instale como app): https://tempo-de-locucao.netlify.app**

Ou baixe a versão offline para Windows 10 e 11:

## Como usar
1. **[Baixar TempoDeLocucao.exe](https://github.com/Erickqrz/tempo-de-locucao-app/raw/main/TempoDeLocucao.exe)** (2,5 MB).
2. Dê dois cliques. Não precisa instalar.
3. Cole a fala. O programa detecta o idioma e mostra o tempo em três ritmos: **lento, normal e rápido**.
4. Se o idioma vier errado, escolha na lista: Português, Espanhol, Inglês, Francês, Italiano ou Alemão.

Marcações como `(Pausa)`, `[Respira]` e `(Off)` não entram na conta. Vírgulas e pontos somam pausas curtas.

## No Mac (ou em qualquer computador)
**[Baixar TempoDeLocucao-Mac.zip](https://github.com/Erickqrz/tempo-de-locucao-app/raw/main/TempoDeLocucao-Mac.zip)** — o Mac descompacta sozinho; dê dois cliques em **TempoDeLocucao.html**. Abre no navegador (Safari, Chrome…) e funciona offline, igual à versão de Windows.

## Aviso do Windows
Na primeira vez, o Windows pode mostrar "O Windows protegeu o computador", porque o programa não tem assinatura digital paga. Clique em **Mais informações → Executar assim mesmo**.

## Requisito
Usa o Microsoft Edge WebView2, que já vem no Windows 10 e 11.

## Compilar (opcional)
```
go install github.com/tc-hib/go-winres@latest
go-winres make --arch amd64
GOOS=windows GOARCH=amd64 CGO_ENABLED=0 go build -ldflags "-H windowsgui -s -w" -o TempoDeLocucao.exe .
```
