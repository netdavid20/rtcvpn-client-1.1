package com.rtcvpn.client

import android.app.Activity
import android.content.Intent
import android.net.VpnService
import android.os.Bundle
import android.widget.Button
import android.widget.LinearLayout
import android.widget.TextView
import androidx.appcompat.app.AppCompatActivity

class MainActivity : AppCompatActivity() {

    private lateinit var statusText: TextView

    override fun onCreate(savedInstanceState: Bundle?) {
        super.onCreate(savedInstanceState)

        val layout = LinearLayout(this)
        layout.orientation = LinearLayout.VERTICAL
        layout.setPadding(60, 100, 60, 60)

        statusText = TextView(this)
        statusText.text = "RTCVPN 1.1\nDesconectado"
        statusText.textSize = 22f
        layout.addView(statusText)

        val btn = Button(this)
        btn.text = "CONECTAR"
        btn.setOnClickListener {
            val prepare = VpnService.prepare(this)
            if (prepare != null) {
                startActivityForResult(prepare, 100)
            } else {
                startVpn()
            }
        }
        layout.addView(btn)
        setContentView(layout)
    }

    override fun onActivityResult(requestCode: Int, resultCode: Int, data: Intent?) {
        super.onActivityResult(requestCode, resultCode, data)
        if (requestCode == 100 && resultCode == Activity.RESULT_OK) {
            startVpn()
        }
    }

    private fun startVpn() {
        statusText.text = "RTCVPN 1.1\nConectando a 53783684..."
        val intent = Intent(this, VpnService::class.java)
        startService(intent)
        statusText.text = "RTCVPN 1.1\nConectado - Tunel activo"
    }
}
