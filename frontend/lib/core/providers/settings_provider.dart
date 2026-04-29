import 'package:flutter_riverpod/flutter_riverpod.dart';
import 'package:shared_preferences/shared_preferences.dart';

const _kSeniorMode = 'senior_mode';

class SettingsState {
  final bool seniorMode;
  const SettingsState({this.seniorMode = false});
  SettingsState copyWith({bool? seniorMode}) =>
      SettingsState(seniorMode: seniorMode ?? this.seniorMode);
}

class SettingsNotifier extends AsyncNotifier<SettingsState> {
  @override
  Future<SettingsState> build() async {
    final prefs = await SharedPreferences.getInstance();
    return SettingsState(seniorMode: prefs.getBool(_kSeniorMode) ?? false);
  }

  Future<void> toggleSeniorMode() async {
    final current = state.valueOrNull ?? const SettingsState();
    final next = !current.seniorMode;
    final prefs = await SharedPreferences.getInstance();
    await prefs.setBool(_kSeniorMode, next);
    state = AsyncData(current.copyWith(seniorMode: next));
  }
}

final settingsProvider =
    AsyncNotifierProvider<SettingsNotifier, SettingsState>(SettingsNotifier.new);
