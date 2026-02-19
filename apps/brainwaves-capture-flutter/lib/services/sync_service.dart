import 'dart:convert';

import 'package:dio/dio.dart';
import 'package:flutter_secure_storage/flutter_secure_storage.dart';
import 'package:uuid/uuid.dart';

class SyncService {
  final Dio _dio = Dio(BaseOptions(baseUrl: const String.fromEnvironment('API_BASE_URL', defaultValue: 'http://10.0.2.2:8080')));
  final FlutterSecureStorage _storage = const FlutterSecureStorage();
  final Uuid _uuid = const Uuid();

  Future<void> enqueue(Map<String, dynamic> sample) async {
    final pending = await _storage.read(key: 'pending_samples');
    final list = pending == null ? <dynamic>[] : List<dynamic>.from(_decode(pending));
    list.add(sample);
    await _storage.write(key: 'pending_samples', value: _encode(list));
  }

  Future<void> flush() async {
    final pending = await _storage.read(key: 'pending_samples');
    if (pending == null) return;
    final list = List<dynamic>.from(_decode(pending));
    for (final item in list) {
      final payload = {
        'schema_version': '1.0',
        'event_id': _uuid.v4(),
        'correlation_id': _uuid.v4(),
        'occurred_at': DateTime.now().toUtc().toIso8601String(),
        'source': 'flutter',
        'device_id': (item['device_id'] ?? 'unknown-device').toString(),
        'session_id': (item['session_id'] ?? 'unknown-session').toString(),
        'sequence_no': (item['sequence_no'] ?? 0),
        'payload': item,
        'meta': {'client': 'flutter-capture'}
      };
      await _dio.post('/v1/events/raw', data: payload, options: Options(headers: {'Authorization': 'Bearer brainwaves-local-token'}));
    }
    await _storage.delete(key: 'pending_samples');
  }

  String _encode(List<dynamic> input) => jsonEncode(input);

  List<dynamic> _decode(String input) => List<dynamic>.from(jsonDecode(input) as List);
}
