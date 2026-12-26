package com.rtcvpn.client

import android.content.Intent
import android.net.VpnService
import android.os.ParcelFileDescriptor
import android.util.Log
import java.io.FileInputStream

class VpnService : VpnService() {
    private var tun: ParcelFileDescriptor? = null
    private var running = false

    override fun onStartCommand(intent: Intent?, flags: Int, startId: Int): Int {
        if (running) return START_STICKY
        running = true
        Thread {
            try {
                val builder = Builder()
                builder.setSession("RTCVPN 1.1")
                    .addAddress("10.8.0.2", 24)
                    .addDnsServer("8.8.8.8")
                    .addRoute("0.0.0.0", 0)
                tun = builder.establish()
                Log.d("RTCVPN", "Tunel creado!")
                val input = FileInputStream(tun!!.fileDescriptor)
                val buffer = ByteArray(32767)
                while (running) {
                    val len = input.read(buffer)
                    if (len > 0) {
                        Log.d("RTCVPN", "Paquete: $len bytes -> enviar por DataChannel")
                    }
                }
            } catch (e: Exception) {
                Log.e("RTCVPN", "Error: ${e.message}")
            }
        }.start()
        return START_STICKY
    }

    override fun onDestroy() {
        running = false
        try { tun?.close() } catch (e: Exception) {}
        super.onDestroy()
    }
}
