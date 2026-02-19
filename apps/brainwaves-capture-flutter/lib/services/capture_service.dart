import 'dart:async';

import 'package:flutter/services.dart';

class CaptureService {
  static const MethodChannel _channel = MethodChannel('brainwaves/neurosky');
  static const EventChannel _eventChannel = EventChannel('brainwaves/neurosky_stream');

  final StreamController<Map<String, dynamic>> _controller =
      StreamController<Map<String, dynamic>>.broadcast();
  StreamSubscription? _nativeSub;

  Stream<Map<String, dynamic>> get events => _controller.stream;

  Future<void> connect() async {
    await _channel.invokeMethod('connect');
    _nativeSub = _eventChannel.receiveBroadcastStream().listen((event) {
      if (event is Map) {
        _controller.add(event.cast<String, dynamic>());
      }
    });
  }

  Future<void> disconnect() async {
    await _nativeSub?.cancel();
    _nativeSub = null;
    await _channel.invokeMethod('disconnect');
  }
}
