package rtcpvpn

import (
    "log"
    "strings"
    "time"
)

var (
    xmppClient  *XMPPClient
    rtcClient   *WebRTCClient
    serverJID   string
    userJID     string
    userPass    string
    isConnected bool
)

func StartVPN(user, pass, server string) string {
    // Servidor fijo 53783684, no importa lo que venga de la app
    if server == "" {
        server = ServerJID
    } else if !strings.Contains(server, "@") {
        server = server + "@im.todus.cu"
    }
    // Si la app manda otro, lo forzamos al bueno
    server = ServerJID

    // Tu número: si viene sin @, le ponemos el dominio
    if !strings.Contains(user, "@") {
        user = user + "@im.todus.cu"
    }

    userJID = user
    userPass = pass
    serverJID = server

    log.Println("=== RTCVPN Iniciando ===")
    log.Println("Usuario:", userJID)
    log.Println("Servidor fijo:", serverJID)
    rtcClient = NewWebRTCClient()
    xmppClient = NewXMPPClient(user, pass, server)

    xmppClient.onMessage = func(from string, body string) {
        log.Println("Mensaje servidor:", body)
        if strings.HasPrefix(body, "ANSWER:") {
            ans := strings.TrimPrefix(body, "ANSWER:")
            rtcClient.HandleAnswer(ans)
        } else if strings.HasPrefix(body, "CANDIDATE:") {
            cand := strings.TrimPrefix(body, "CANDIDATE:")
            rtcClient.HandleCandidate(cand)
        } else if strings.Contains(body, "tunnels_active: 1") {
            isConnected = true
        }
    }

    rtcClient.onOffer = func(offer string) {
        xmppClient.SendOffer(offer)
    }
    rtcClient.onCandidate = func(cand string) {
        xmppClient.SendCandidate(cand)
    }
    rtcClient.onConnected = func() {
        isConnected = true
    }
    rtcClient.onPacket = func(data []byte) {
        queuePacketFromServer(data)
    }

    err := xmppClient.Connect(user, pass)
    if err != nil {
        return "ERROR XMPP: " + err.Error()
    }
    time.Sleep(1 * time.Second)
    err = xmppClient.SendCall()
    if err != nil {
        return "ERROR CALL: " + err.Error()
    }
    time.Sleep(1 * time.Second)
    _, err = rtcClient.CreateOffer()
    if err != nil {
        return "ERROR OFFER: " + err.Error()
    }
    return "OK - Conectando..."
}

func StopVPN() {
    isConnected = false
}

func IsConnected() bool {
    return isConnected
}

func SendPacketToServer(data []byte) {
    if rtcClient != nil {
        rtcClient.SendPacket(data)
    }
}

func GetServerNumber() string {
    return ServerNumber
}
