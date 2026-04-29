import 'package:flutter/material.dart';
import 'package:flutter_localizations/flutter_localizations.dart';
import 'package:flutter_riverpod/flutter_riverpod.dart';

import 'package:circular_board/core/providers/settings_provider.dart';
import 'package:circular_board/core/theme/app_theme.dart';
import 'package:circular_board/router/app_router.dart';

void main() {
  runApp(const ProviderScope(child: App()));
}

class App extends ConsumerWidget {
  const App({super.key});

  @override
  Widget build(BuildContext context, WidgetRef ref) {
    final settings = ref.watch(settingsProvider).valueOrNull;
    final router = ref.watch(appRouterProvider);

    return MaterialApp.router(
      title: '回覧板',
      debugShowCheckedModeBanner: false,
      theme: AppTheme.light(seniorMode: settings?.seniorMode ?? false),
      routerConfig: router,
      localizationsDelegates: const [
        GlobalMaterialLocalizations.delegate,
        GlobalWidgetsLocalizations.delegate,
        GlobalCupertinoLocalizations.delegate,
      ],
      supportedLocales: const [Locale('ja', 'JP')],
    );
  }
}
