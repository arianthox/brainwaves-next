import 'dart:async';

import 'package:brainwaves_capture_flutter/services/capture_service.dart';
import 'package:flutter/material.dart';

import 'services/sync_service.dart';

void main() {
  runApp(const BrainwavesCaptureApp());
}

class BrainwavesCaptureApp extends StatefulWidget {
  const BrainwavesCaptureApp({super.key});

  @override
  State<BrainwavesCaptureApp> createState() => _BrainwavesCaptureAppState();
}

class _BrainwavesCaptureAppState extends State<BrainwavesCaptureApp> {
  final CaptureService _capture = CaptureService();
  final SyncService _sync = SyncService();
  StreamSubscription<Map<String, dynamic>>? _sub;
  bool _connected = false;
  String _status = 'idle';
  int _samples = 0;

  @override
  void initState() {
    super.initState();
    _sub = _capture.events.listen((event) async {
      _samples++;
      await _sync.enqueue(event);
      if (_samples % 25 == 0) {
        await _sync.flush();
      }
      if (mounted) {
        setState(() {
          _status = 'capturing';
        });
      }
    });
  }

  @override
  void dispose() {
    _sub?.cancel();
    _capture.disconnect();
    super.dispose();
  }

  Future<void> _toggle() async {
    if (!_connected) {
      await _capture.connect();
      setState(() {
        _connected = true;
        _status = 'connected';
      });
    } else {
      await _capture.disconnect();
      setState(() {
        _connected = false;
        _status = 'disconnected';
      });
    }
  }

  @override
  Widget build(BuildContext context) {
    return MaterialApp(
      home: Scaffold(
        appBar: AppBar(title: const Text('BrainWaves Capture')),
        body: Padding(
          padding: const EdgeInsets.all(16),
          child: Column(
            crossAxisAlignment: CrossAxisAlignment.start,
            children: [
              Text('status: $_status'),
              const SizedBox(height: 8),
              Text('samples buffered: $_samples'),
              const SizedBox(height: 16),
              ElevatedButton(
                onPressed: _toggle,
                child: Text(_connected ? 'Disconnect' : 'Connect NeuroSky'),
              ),
              const SizedBox(height: 8),
              ElevatedButton(
                onPressed: () async {
                  await _sync.flush();
                  if (mounted) {
                    setState(() => _status = 'synced');
                  }
                },
                child: const Text('Sync now'),
              ),
            ],
          ),
        ),
      ),
    );
  }
}
