import 'dart:convert';
import 'package:shared_preferences/shared_preferences.dart';
import 'package:web_socket_channel/io.dart';
import '../consts/base_url.dart';

typedef OnWsEvent = void Function(Map<String, dynamic> event);

class WsService {
  final OnWsEvent onEvent;
  IOWebSocketChannel? _channel;
  WsService({required this.onEvent});

  // ---------------- CONNECT ----------------
  void connect() async {
    final prefs = await SharedPreferences.getInstance();
    final accessToken = prefs.getString('access_token');
    if (accessToken == null) return;

    _channel = IOWebSocketChannel.connect(
      baseUrlWs,
      headers: {'Authorization': 'Bearer $accessToken', 'platform': 'mobile'},
    );

    _channel!.stream.listen(
      (data) {
        try {
          final event = jsonDecode(data as String) as Map<String, dynamic>;
          onEvent(event);
        } catch (e) {
          rethrow;
        }
      },
      onDone: reconnect,
      onError: (_) => reconnect(),
    );
  }

  // ---------------- RECONNECT ----------------
  void reconnect() {
    _channel?.sink.close();
    Future.delayed(const Duration(seconds: 2), connect);
  }

  // ---------------- SEND EVENT ----------------
  void send(Map<String, dynamic> event) {
    _channel?.sink.add(jsonEncode(event));
  }

  // ---------------- DISCONNECT ----------------
  void disconnect() {
    _channel?.sink.close();
  }
}
