package main

import (
	_ "embed"
	"syscall"
	"unsafe"

	webview2 "github.com/jchv/go-webview2"
)

//go:embed ui.html
var page string

func alert(msg string) {
	user32 := syscall.NewLazyDLL("user32.dll")
	box := user32.NewProc("MessageBoxW")
	t, _ := syscall.UTF16PtrFromString("Tempo de Locução")
	m, _ := syscall.UTF16PtrFromString(msg)
	box.Call(0, uintptr(unsafe.Pointer(m)), uintptr(unsafe.Pointer(t)), 0x40)
}

func main() {
	w := webview2.NewWithOptions(webview2.WebViewOptions{
		Debug:     false,
		AutoFocus: true,
		DataPath:  "",
		WindowOptions: webview2.WindowOptions{
			Title:  "Tempo de Locução",
			Width:  560,
			Height: 720,
			IconId: 1,
			Center: true,
		},
	})
	if w == nil {
		alert("Não foi possível abrir a janela.\n\nEste programa precisa do Microsoft Edge WebView2, que já vem no Windows 10 e 11. Se estiver faltando, instale em:\nhttps://developer.microsoft.com/microsoft-edge/webview2/")
		return
	}
	defer w.Destroy()
	w.SetSize(560, 720, webview2.HintNone)
	w.SetHtml(page)
	w.Run()
}
