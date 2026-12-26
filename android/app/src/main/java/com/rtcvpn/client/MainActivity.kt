package com.rtcvpn.client

import android.app.Activity
import android.content.Intent
import android.net.VpnService
import android.os.Bundle
import android.os.ParcelFileDescriptor
import android.widget.Button
import android.widget.EditText
import android.widget.TextView
import android.widget.Toast
import androidx.appcompat.app.AppCompatActivity
import java.io.FileInputStream
import java.io.FileOutputStream
import java.nio.ByteBuffer
import java.util.concurrent.atomic.AtomicBoolean

class MainActivity : AppCompatActivity() {

    private var vpnInterface: ParcelFileDescriptor? = null
    private var running = AtomicBoolean(false)

    override fun onCreate(savedInstanceState: Bundle?) {
        super.onCreate(savedInstanceState)
        setContentView(R.layout.activity_main)

        val btnConnect = findViewById<Button>(R.id.btnConnect)
        val etUser = findViewById<EditText>(R.id.etUser)
        val etPass = findViewById<EditText>(R.id.etPass)
        val etServer = findViewById<EditText>(R.id.etServer)
        val tvStatus = findViewById<TextView>(R.id.tvStatus)

        btnConnect.setOnClickListener {
            val user = etUser.text.toString().trim()
            val pass = etPass.text.toString().trim()
            val server = etServer.text.toString().trim()

            if (user.isEmpty() || pass.isEmpty()) {
                Toast.makeText(this, "Pon usuario y contraseña toDus", Toast.LENGTH_SHORT).show()
                return@setOnClickListener
            }
            if (server.isEmpty()) {
                Toast.makeText(this, "Pon el JID del servidor", Toast.LENGTH_SHORT).show()
                return@setOnClickListener
            }

            tvStatus.text = "Conectando..."
            val intent = VpnService.prepare(this)
            if (intent != null) {
                startActivityForResult(intent, 100)
            } else {
                onActivityResult(100, Activity.RESULT_OK, null)
            }
            // Guardamos para usar en onActivityResult
            pendingUser = user
            pendingPass = pass
            pendingServer = server
            pendingStatus = tvStatus
        }
    }

    private var pendingUser = ""
    private var pendingPass = ""
    private var pendingServer = ""
    private var pendingStatus: TextView? = null

    override fun onActivityResult(requestCode: Int, resultCode: Int, data: Intent?) {
        super.onActivityResult(requestCode, resultCode, data)
        if (requestCode == 100 && resultCode == Activity.RESULT_OK) {
            startTunnel(pendingUser, pendingPass, pendingServer)
        }
    }

    private fun startTunnel(user: String, pass: String, server: String) {
        val builder = VpnService.Builder(this)
        builder.setSession("RTCVPN 1.1")
            .addAddress("10.8.0.2", 24)
            .addRoute("0.0.0.0", 0)
            .addDnsServer("8.8.8.8")
            .addDnsServer("1.1.1.1")

        try {
            vpnInterface = builder.establish()
        } catch (e: Exception) {
            pendingStatus?.text = "Error VPN: ${e.message}"
            return
        }

        val fd = vpnInterface?.fileDescriptor ?: return
        val input = FileInputStream(fd)
        val output = FileOutputStream(fd)
        running.set(true)

        // 1. Arrancar Go: XMPP + WebRTC
        Thread {
            try {
                val res = StartVPN(user, pass, server)
                runOnUiThread { pendingStatus?.text = res }
            } catch (e: Exception) {
                runOnUiThread { pendingStatus?.text = "Error Go: ${e.message}" }
            }
        }.start()

        // 2. Hilo: TUN -> Internet (Android -> Servidor por DataChannel)
        Thread {
            val buffer = ByteBuffer.allocate(32767)
            while (running.get()) {
                try {
                    buffer.clear()
                    val len = input.read(buffer.array())
                    if (len > 0) {
                        val pkt = ByteArray(len)
                        System.arraycopy(buffer.array(), 0, pkt, 0, len)
                        try { SendPacketToServer(pkt) } catch (e: Exception) {}
                    }
                } catch (e: Exception) { break }
            }
        }.start()

        // 3. Hilo: Internet -> TUN (Servidor -> Android)
        Thread {
            while (running.get()) {
                try {
                    val pkt = GetPacketFromServer()
                    if (pkt != null && pkt.isNotEmpty()) {
                        output.write(pkt)
                        output.flush()
                    } else {
                        Thread.sleep(5)
                    }
                    if (IsConnected()) {
                        runOnUiThread { pendingStatus?.text = "CONECTADO - Navegando" }
                    }
                } catch (e: Exception) { break }
            }
        }.start()

        pendingStatus?.text = "Túnel creado, conectando XMPP..."
        Toast.makeText(this, "VPN iniciada", Toast.LENGTH_SHORT).show()
    }

    override fun onDestroy() {
        super.onDestroy()
        running.set(false)
        try { StopVPN() } catch (e: Exception) {}
        try { vpnInterface?.close() } catch (e: Exception) {}
    }
}

// Estas son las funciones de Go que Android va a llamar
// Las genera gomobile cuando compilemos
external fun StartVPN(user: String, pass: String, server: String): String
external fun StopVPN()
external fun IsConnected(): Boolean
external fun SendPacketToServer(data: ByteArray)
external fun GetPacketFromServer(): ByteArray?
