import 'package:flutter/material.dart';

/// アプリテーマ
///
/// シニアモードでは通常より文字を大きく (+5px)、
/// ボタン高さを 60px、アイコンを 32px に変更する。
class AppTheme {
  AppTheme._();

  static const double _baseBody = 14.0;
  static const double _seniorDelta = 5.0;

  static const double _normalButtonHeight = 48.0;
  static const double _seniorButtonHeight = 60.0;

  static const double _normalIconSize = 24.0;
  static const double _seniorIconSize = 32.0;

  static const Color _primarySeed = Color(0xFF2E7D32); // 緑系

  static ThemeData light({bool seniorMode = false}) {
    final base = seniorMode ? _baseBody + _seniorDelta : _baseBody;
    final iconSize = seniorMode ? _seniorIconSize : _normalIconSize;
    final buttonHeight = seniorMode ? _seniorButtonHeight : _normalButtonHeight;

    final colorScheme = ColorScheme.fromSeed(
      seedColor: _primarySeed,
      brightness: Brightness.light,
    );

    return ThemeData(
      useMaterial3: true,
      colorScheme: colorScheme,
      textTheme: _buildTextTheme(base),
      elevatedButtonTheme: ElevatedButtonThemeData(
        style: ElevatedButton.styleFrom(
          minimumSize: Size.fromHeight(buttonHeight),
          textStyle: TextStyle(fontSize: base + 2, fontWeight: FontWeight.w600),
        ),
      ),
      outlinedButtonTheme: OutlinedButtonThemeData(
        style: OutlinedButton.styleFrom(
          minimumSize: Size.fromHeight(buttonHeight),
          textStyle: TextStyle(fontSize: base + 2),
        ),
      ),
      iconTheme: IconThemeData(size: iconSize),
      inputDecorationTheme: InputDecorationTheme(
        border: const OutlineInputBorder(),
        contentPadding: EdgeInsets.symmetric(
          horizontal: 16,
          vertical: seniorMode ? 18 : 14,
        ),
        labelStyle: TextStyle(fontSize: base),
        hintStyle: TextStyle(fontSize: base),
      ),
      appBarTheme: AppBarTheme(
        backgroundColor: colorScheme.primary,
        foregroundColor: colorScheme.onPrimary,
        centerTitle: true,
        titleTextStyle: TextStyle(
          fontSize: base + 4,
          fontWeight: FontWeight.bold,
          color: colorScheme.onPrimary,
        ),
        iconTheme: IconThemeData(size: iconSize, color: colorScheme.onPrimary),
      ),
    );
  }

  static TextTheme _buildTextTheme(double base) => TextTheme(
        displayLarge:  TextStyle(fontSize: base + 22),
        displayMedium: TextStyle(fontSize: base + 16),
        displaySmall:  TextStyle(fontSize: base + 10),
        headlineLarge: TextStyle(fontSize: base + 8),
        headlineMedium: TextStyle(fontSize: base + 6),
        headlineSmall: TextStyle(fontSize: base + 4),
        titleLarge:    TextStyle(fontSize: base + 4, fontWeight: FontWeight.w600),
        titleMedium:   TextStyle(fontSize: base + 2),
        titleSmall:    TextStyle(fontSize: base),
        bodyLarge:     TextStyle(fontSize: base + 2),
        bodyMedium:    TextStyle(fontSize: base),
        bodySmall:     TextStyle(fontSize: base - 2),
        labelLarge:    TextStyle(fontSize: base + 2),
        labelMedium:   TextStyle(fontSize: base),
        labelSmall:    TextStyle(fontSize: base - 2),
      );
}
