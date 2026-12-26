package main

import (
    "fmt"
    "log"
)

func main() {
    fmt.Println("RTCVPN 1.1 arrancando...")
    fmt.Println("Servidor:", ServerPhone)

    // 1. Conectar XMPP a toDus
    log.Println("Conectando XMPP a", XmppHost)

    // 2. Enviar CALL al servidor
    callMsg := "CALL:" + "TU_NUMERO_AQUI"
    log.Println("Enviando:", callMsg, "a", ServerJID)

    // 3. Esperar ACCEPT del servidor
    // 4. Crear WebRTC OFFER y enviarlo
    // 5. Abrir DataChannel y pasar el tunel

    fmt.Println("Listo para conectar")
}
