package rtcpvpn

import "sync"

var (
    packetQueue [][]byte
    queueMutex  sync.Mutex
    maxQueue    = 500
)

func queuePacketFromServer(data []byte) {
    queueMutex.Lock()
    defer queueMutex.Unlock()
    if len(packetQueue) >= maxQueue {
        packetQueue = packetQueue[1:]
    }
    cp := make([]byte, len(data))
    copy(cp, data)
    packetQueue = append(packetQueue, cp)
}

func GetPacketFromServer() []byte {
    queueMutex.Lock()
    defer queueMutex.Unlock()
    if len(packetQueue) == 0 {
        return nil
    }
    pkt := packetQueue[0]
    packetQueue = packetQueue[1:]
    return pkt
}
