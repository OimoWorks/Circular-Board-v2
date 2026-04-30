import 'package:flutter/material.dart';
import 'package:flutter_riverpod/flutter_riverpod.dart';
import 'package:go_router/go_router.dart';

import 'package:circular_board/features/auth/providers/auth_provider.dart';
import 'package:circular_board/features/auth/screens/login_screen.dart';
import 'package:circular_board/features/files/screens/file_list_screen.dart';
import 'package:circular_board/features/files/screens/file_preview_screen.dart';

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
      GoRoute(
        path: '/files',
        builder: (_, __) => const FileListScreen(),
      ),
      GoRoute(
        path: '/files/:id',
        builder: (_, state) =>
            FilePreviewScreen(fileId: state.pathParameters['id']!),
      ),
    ],
  );
});

/// ホーム画面（ファイル管理へのナビゲーション付き）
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
            const SizedBox(height: 32),
            ElevatedButton.icon(
              icon: const Icon(Icons.folder_open),
              label: const Text('ファイル管理'),
              onPressed: () => context.push('/files'),
            ),
          ],
        ),
      ),
    );
  }
}
