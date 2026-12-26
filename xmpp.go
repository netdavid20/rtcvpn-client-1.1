package rtcpvpn

import (
    "context"
    "crypto/tls"
    "log"
    "strings"
    "time"

    "mellium.im/xmlstream"
    "mellium.im/xmpp"
    "mellium.im/xmpp/jid"
    "mellium.im/xmpp/mux"
    "mellium.im/xmpp/stanza"
)

type XMPPClient struct {
    session *xmpp.Session
    myJID   jid.JID
    server  jid.JID
    onMessage func(from string, body string)
}

func NewXMPPClient(user, pass, serverJID string) *XMPPClient {
    me, _ := jid.Parse(user)
    srv, _ := jid.Parse(serverJID)
    return &XMPPClient{myJID: me, server: srv}
}

func (c *XMPPClient) Connect(user, pass string) error {
    ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
    defer cancel()
    session, err := xmpp.Dial(ctx, "tcp", "im.todus.cu:5222", c.myJID, pass,
        xmpp.BindResource(),
        xmpp.StartTLS(&tls.Config{InsecureSkipVerify: true, ServerName: "im.todus.cu"}),
    )
    if err != nil {
        return err
    }
    c.session = session
    log.Println("XMPP Conectado")
    go c.listen()
    return nil
}

func (c *XMPPClient) listen() {
    h := mux.NewHandler(
        mux.MessageFunc(stanza.ChatMessage, xmlstream.Name{Local: "body"}, func(m stanza.Message, t xmlstream.TokenReadEncoder, start *xmlstream.StartElement) error {
            d := struct {
                XMLName xmlstream.Name `xml:"body"`
                Body    string         `xml:",chardata"`
            }{}
            err := xmlstream.DecodeElement(c.session, start, &d)
            if err != nil { return nil }
            body := strings.TrimSpace(d.Body)
            if c.onMessage != nil {
                c.onMessage(m.From.String(), body)
            }
            return nil
        }),
    )
    c.session.Serve(h)
}

func (c *XMPPClient) Send(toJID, body string) error {
    to, _ := jid.Parse(toJID)
    msg := stanza.Message{To: to, Type: stanza.ChatMessage}
    _, err := c.session.SendMessage(context.Background(), msg, body)
    return err
}

func (c *XMPPClient) SendCall() error {
    return c.Send(c.server.String(), "CALL:")
}

func (c *XMPPClient) SendOffer(offer string) error {
    return c.Send(c.server.String(), "OFFER:"+offer)
}

func (c *XMPPClient) SendCandidate(cand string) error {
    return c.Send(c.server.String(), "CANDIDATE:"+cand)
}
