package com.brainwaves.capture

import android.os.Handler
import android.os.Looper
import io.flutter.plugin.common.BinaryMessenger
import io.flutter.plugin.common.EventChannel
import io.flutter.plugin.common.MethodCall
import io.flutter.plugin.common.MethodChannel
import java.util.UUID
import kotlin.random.Random

object NeuroSkyBridgePlugin : MethodChannel.MethodCallHandler, EventChannel.StreamHandler {
    private lateinit var methodChannel: MethodChannel
    private lateinit var eventChannel: EventChannel
    private var eventSink: EventChannel.EventSink? = null
    private var streaming = false
    private val handler = Handler(Looper.getMainLooper())

    fun register(messenger: BinaryMessenger) {
        methodChannel = MethodChannel(messenger, "brainwaves/neurosky")
        methodChannel.setMethodCallHandler(this)
        eventChannel = EventChannel(messenger, "brainwaves/neurosky_stream")
        eventChannel.setStreamHandler(this)
    }

    override fun onMethodCall(call: MethodCall, result: MethodChannel.Result) {
        when (call.method) {
            "connect" -> {
                streaming = true
                emitLoop()
                result.success(true)
            }
            "disconnect" -> {
                streaming = false
                result.success(true)
            }
            else -> result.notImplemented()
        }
    }

    override fun onListen(arguments: Any?, events: EventChannel.EventSink) {
        eventSink = events
    }

    override fun onCancel(arguments: Any?) {
        eventSink = null
    }

    private fun emitLoop() {
        if (!streaming) return
        val payload = hashMapOf(
            "device_id" to "neurosky-demo-device",
            "session_id" to UUID.randomUUID().toString(),
            "sequence_no" to System.currentTimeMillis(),
            "raw_eeg" to listOf(Random.nextInt(0, 100), Random.nextInt(0, 100), Random.nextInt(0, 100)),
            "attention" to Random.nextInt(0, 100),
            "meditation" to Random.nextInt(0, 100)
        )
        eventSink?.success(payload)
        handler.postDelayed({ emitLoop() }, 200)
    }
}
