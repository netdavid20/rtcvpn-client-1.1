package main

import (
    "encoding/binary"
    "log"
)

// Formato igual que el servidor:
// [tipo:1][stream_id:4 BE][len:2 BE][payload]
const (
    TypeOpen   = 1
    TypeOpened = 2
    TypeData   = 3
    TypeClose  = 4
    TypePing   = 5
    TypePong   = 6
)

func MakeFrame(frameType byte, streamID uint32, payload []byte) []byte {
    buf := make([]byte, 1+4+2+len(payload))
    buf[0] = frameType
    binary.BigEndian.PutUint32(buf[1:5], streamID)
    binary.BigEndian.PutUint16(buf[5:7], uint16(len(payload)))
    copy(buf[7:], payload)
    log.Println("Frame creado tipo:", frameType, "len:", len(payload))
    return buf
}
