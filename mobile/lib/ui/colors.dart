import 'package:flutter/material.dart';

/// Parses '#RRGGBB' into a Color; grey on anything malformed.
Color parseHexColor(String hex) {
  final cleaned = hex.replaceFirst('#', '');
  if (cleaned.length != 6) return Colors.grey;
  final value = int.tryParse(cleaned, radix: 16);
  if (value == null) return Colors.grey;
  return Color(0xFF000000 | value);
}

/// Readable text color for a given background.
Color contrastOn(Color c) => c.computeLuminance() > 0.5
    ? const Color(0xFF1F1D1A)
    : const Color(0xFFFAF9F6);
