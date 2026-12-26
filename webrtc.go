package main

import (
    "log"
)

func StartWebRTC() {
    log.Println("Creando PeerConnection TURN forzado")
    log.Println("TURN:", TurnServer)
    log.Println("Enviando OFFER a", ServerJID)

    // Aqui va:
    // 1. Crear PeerConnection con TURN forzado
    // 2. Crear DataChannel
    // 3. Enviar OFFER:<sdp> por XMPP
    // 4. Esperar ANSWER:<sdp>
    // 5. Cuando abre DataChannel, pasar los paquetes del tunel
}
