package main

import (
    "encoding/base64"
    "encoding/json"
    "log"
    "time"

    "github.com/pion/webrtc/v3"
)

type WebRTCClient struct {
    pc          *webrtc.PeerConnection
    dc          *webrtc.DataChannel
    onPacket    func(data []byte)
    onConnected func()
    onOffer     func(offer string)
    onCandidate func(cand string)
}

func NewWebRTCClient() *WebRTCClient {
    return &WebRTCClient{}
}

func (w *WebRTCClient) CreateOffer() (string, error) {
    config := webrtc.Configuration{
        ICEServers: []webrtc.ICEServer{
            {URLs: []string{"stun:stun.l.google.com:19302"}},
        },
    }
    pc, err := webrtc.NewPeerConnection(config)
    if err != nil { return "", err }
    w.pc = pc

    // DataChannel por donde va a pasar el internet
    dc, err := pc.CreateDataChannel("tunnel", nil)
    if err != nil { return "", err }
    w.dc = dc

    dc.OnOpen(func() {
        log.Println("WebRTC DataChannel ABIERTO - Internet listo")
        if w.onConnected != nil { w.onConnected() }
    })

    dc.OnMessage(func(msg webrtc.DataChannelMessage) {
        if w.onPacket != nil {
            w.onPacket(msg.Data)
        }
    })

    pc.OnICECandidate(func(c *webrtc.ICECandidate) {
        if c == nil { return }
        b, _ := json.Marshal(c.ToJSON())
        if w.onCandidate != nil {
            w.onCandidate(string(b))
        }
    })

    offer, err := pc.CreateOffer(nil)
    if err != nil { return "", err }
    err = pc.SetLocalDescription(offer)
    if err != nil { return "", err }

    // Esperar a que junte los candidatos
    time.Sleep(2 * time.Second)
    local := pc.LocalDescription()
    b, _ := json.Marshal(local)
    encoded := base64.StdEncoding.EncodeToString(b)
    log.Println("WebRTC Offer creado")
    if w.onOffer != nil { w.onOffer(encoded) }
    return encoded, nil
}

func (w *WebRTCClient) HandleAnswer(answerB64 string) error {
    b, err := base64.StdEncoding.DecodeString(answerB64)
    if err != nil { return err }
    var answer webrtc.SessionDescription
    err = json.Unmarshal(b, &answer)
    if err != nil { return err }
    return w.pc.SetRemoteDescription(answer)
}

func (w *WebRTCClient) HandleCandidate(candJSON string) error {
    var cand webrtc.ICECandidateInit
    err := json.Unmarshal([]byte(candJSON), &cand)
    if err != nil { return err }
    return w.pc.AddICECandidate(cand)
}

func (w *WebRTCClient) SendPacket(data []byte) error {
    if w.dc == nil { return nil }
    if w.dc.ReadyState() != webrtc.DataChannelStateOpen {
        return nil
    }
    return w.dc.Send(data)
}

func (w *WebRTCClient) IsConnected() bool {
    if w.pc == nil { return false }
    return w.pc.ConnectionState() == webrtc.PeerConnectionStateConnected
}
