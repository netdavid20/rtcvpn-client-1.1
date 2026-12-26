package main

import (
    "log"
)

func ConnectXMPP(myPhone string, jwt string) {
    log.Println("XMPP conectando como:", myPhone)
    log.Println("Host:", XmppHost)
    log.Println("Servidor destino:", ServerJID)

    // Aqui va la conexion real a im.todus.cu:1756
    // con tu JWT de toDus
    // Despues de conectar, manda CALL: + myPhone
}
