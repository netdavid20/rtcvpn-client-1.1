package main

import (
    "sync"
)

// Cola donde guardamos los paquetes que vienen del servidor
// para que Android los recoja
var (
    packetQueue [][]byte
    queueMutex  sync.Mutex
    maxQueue    = 500
)

func queuePacketFromServer(data []byte) {
    queueMutex.Lock()
    defer queueMutex.Unlock()

    if len(packetQueue) >= maxQueue {
        // Si se llena, botamos el más viejo
        packetQueue = packetQueue[1:]
    }
    // Copiamos el paquete
    cp := make([]byte, len(data))
    copy(cp, data)
    packetQueue = append(packetQueue, cp)
}

// Android llama a esto todo el tiempo para recoger paquetes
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

func QueueSize() int {
    queueMutex.Lock()
    defer queueMutex.Unlock()
    return len(packetQueue)
}
