package main

import (
    "log"
    "strings"
    "time"
)

// Variables globales que usa Android
var (
    xmppClient  *XMPPClient
    rtcClient   *WebRTCClient
    serverJID   string
    userJID     string
    userPass    string
    isConnected bool
)

// Esta la llama Android cuando tocas CONECTAR
func StartVPN(user, pass, server string) string {
    userJID = user
    userPass = pass
    serverJID = server

    log.Println("=== RTCVPN Iniciando ===")
    log.Println("Usuario:", user)
    log.Println("Servidor:", server)

    rtcClient = NewWebRTCClient()
    xmppClient = NewXMPPClient(user, pass, server)

    // Cuando llega un mensaje del servidor
    xmppClient.onMessage = func(from string, body string) {
        log.Println("Mensaje servidor:", body)
        if strings.HasPrefix(body, "ANSWER:") {
            ans := strings.TrimPrefix(body, "ANSWER:")
            rtcClient.HandleAnswer(ans)
        } else if strings.HasPrefix(body, "CANDIDATE:") {
            cand := strings.TrimPrefix(body, "CANDIDATE:")
            rtcClient.HandleCandidate(cand)
        } else if strings.Contains(body, "tunnels_active: 1") {
            log.Println("SERVIDOR CONFIRMO TUNEL ACTIVO!")
            isConnected = true
        }
    }

    // Cuando WebRTC crea el Offer, lo manda por XMPP
    rtcClient.onOffer = func(offer string) {
        xmppClient.SendOffer(offer)
    }

    // Cuando hay candidato ICE, lo manda por XMPP
    rtcClient.onCandidate = func(cand string) {
        xmppClient.SendCandidate(cand)
    }

    rtcClient.onConnected = func() {
        isConnected = true
        log.Println("TUNEL CONECTADO - Ya puedes navegar")
    }

    // Cuando llega un paquete de internet del servidor, lo pasa a Android
    rtcClient.onPacket = func(data []byte) {
        // Android lo lee con GetPacketFromServer()
        queuePacketFromServer(data)
    }

    // 1. Conectar XMPP
    err := xmppClient.Connect(user, pass)
    if err != nil {
        return "ERROR XMPP: " + err.Error()
    }

    time.Sleep(1 * time.Second)

    // 2. Mandar CALL:
    err = xmppClient.SendCall()
    if err != nil {
        return "ERROR CALL: " + err.Error()
    }
    log.Println("CALL: enviado, esperando servidor...")

    time.Sleep(1 * time.Second)

    // 3. Crear OFFER WebRTC
    _, err = rtcClient.CreateOffer()
    if err != nil {
        return "ERROR OFFER: " + err.Error()
    }

    return "OK - Conectando..."
}

func StopVPN() {
    isConnected = false
    log.Println("VPN Detenida")
}

func IsConnected() bool {
    return isConnected
}

// Android llama esto cuando el tun le da un paquete para mandar a internet
func SendPacketToServer(data []byte) {
    if rtcClient != nil {
        rtcClient.SendPacket(data)
    }
}
