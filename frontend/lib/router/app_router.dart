import 'package:flutter/material.dart';
import 'package:flutter_riverpod/flutter_riverpod.dart';
import 'package:go_router/go_router.dart';

import 'package:circular_board/features/auth/providers/auth_provider.dart';
import 'package:circular_board/features/auth/screens/login_screen.dart';

final appRouterProvider = Provider<GoRouter>((ref) {
  final authState = ref.watch(authProvider);

  return GoRouter(
    initialLocation: '/login',
    redirect: (context, state) {
      final auth = authState.valueOrNull;
      if (auth == null || auth.status == AuthStatus.loading) return null;

      final onLogin = state.matchedLocation == '/login';
      if (auth.status == AuthStatus.unauthenticated && !onLogin) return '/login';
      if (auth.status == AuthStatus.authenticated && onLogin) return '/home';
      return null;
    },
    routes: [
      GoRoute(
        path: '/login',
        builder: (_, __) => const LoginScreen(),
      ),
      GoRoute(
        path: '/home',
        builder: (_, __) => const _HomeScreen(),
      ),
    ],
  );
});

/// ホーム画面（他モジュール実装まで仮置き）
class _HomeScreen extends ConsumerWidget {
  const _HomeScreen();

  @override
  Widget build(BuildContext context, WidgetRef ref) {
    final user = ref.watch(authProvider).valueOrNull?.user;
    return Scaffold(
      appBar: AppBar(
        title: const Text('ホーム'),
        actions: [
          IconButton(
            tooltip: 'ログアウト',
            icon: const Icon(Icons.logout),
            onPressed: () => ref.read(authProvider.notifier).logout(),
          ),
        ],
      ),
      body: Center(
        child: Column(
          mainAxisSize: MainAxisSize.min,
          children: [
            const Icon(Icons.home, size: 64),
            const SizedBox(height: 16),
            Text(
              'ようこそ、${user?.username ?? ''}さん',
              style: Theme.of(context).textTheme.titleLarge,
            ),
            if (user?.isAdmin == true) ...[
              const SizedBox(height: 8),
              Chip(
                label: const Text('管理者'),
                backgroundColor:
                    Theme.of(context).colorScheme.primaryContainer,
              ),
            ],
          ],
        ),
      ),
    );
  }
}
