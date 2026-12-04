import 'package:flutter/material.dart';

import 'api/api_client.dart';
import 'screens/home_shell.dart';

void main() {
  runApp(const WallHueApp());
}

class WallHueApp extends StatelessWidget {
  const WallHueApp({super.key});

  @override
  Widget build(BuildContext context) {
    const bg = Color(0xFFFAF9F6);
    const fg = Color(0xFF1F1D1A);
    return MaterialApp(
      title: 'WallHue',
      debugShowCheckedModeBanner: false,
      theme: ThemeData(
        useMaterial3: true,
        colorScheme: ColorScheme.fromSeed(
          seedColor: const Color(0xFF2E5E52),
        ).copyWith(surface: bg, onSurface: fg),
        scaffoldBackgroundColor: bg,
      ),
      home: HomeShell(api: ApiClient(baseUrl: ApiClient.defaultBaseUrl)),
    );
  }
}
