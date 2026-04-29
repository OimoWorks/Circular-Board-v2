import 'package:dio/dio.dart';
import 'package:flutter_riverpod/flutter_riverpod.dart';

import 'package:circular_board/features/auth/data/models/auth_models.dart';
import 'package:circular_board/features/auth/data/repositories/auth_repository.dart';

enum AuthStatus { loading, authenticated, unauthenticated }

class AuthState {
  final AuthStatus status;
  final UserInfo? user;
  final String? errorMessage;

  const AuthState({
    required this.status,
    this.user,
    this.errorMessage,
  });

  AuthState copyWith({
    AuthStatus? status,
    UserInfo? user,
    String? errorMessage,
  }) =>
      AuthState(
        status: status ?? this.status,
        user: user ?? this.user,
        errorMessage: errorMessage,
      );
}

class AuthNotifier extends AsyncNotifier<AuthState> {
  late AuthRepository _repo;

  @override
  Future<AuthState> build() async {
    _repo = ref.read(authRepositoryProvider);
    return _restoreSession();
  }

  Future<AuthState> _restoreSession() async {
    try {
      final user = await _repo.getMe();
      if (user != null) {
        return AuthState(status: AuthStatus.authenticated, user: user);
      }
    } on DioException catch (e) {
      // 401 の場合はリフレッシュを試みる
      if (e.response?.statusCode == 401) {
        try {
          await _repo.refresh();
          final user = await _repo.getMe();
          if (user != null) {
            return AuthState(status: AuthStatus.authenticated, user: user);
          }
        } catch (_) {}
      }
    } catch (_) {}

    return const AuthState(status: AuthStatus.unauthenticated);
  }

  Future<void> login(String associationCode, String email, String password) async {
    state = const AsyncData(AuthState(status: AuthStatus.loading));
    try {
      final resp = await _repo.login(LoginRequest(
        associationCode: associationCode,
        email: email,
        password: password,
      ));
      state = AsyncData(AuthState(
        status: AuthStatus.authenticated,
        user: resp.user,
      ));
    } on DioException catch (e) {
      final msg = _parseDioError(e);
      state = AsyncData(AuthState(
        status: AuthStatus.unauthenticated,
        errorMessage: msg,
      ));
    } catch (e) {
      state = AsyncData(AuthState(
        status: AuthStatus.unauthenticated,
        errorMessage: 'ネットワークエラーが発生しました',
      ));
    }
  }

  Future<void> logout() async {
    await _repo.logout();
    state = const AsyncData(AuthState(status: AuthStatus.unauthenticated));
  }

  String _parseDioError(DioException e) {
    final status = e.response?.statusCode;
    if (status == 401) return 'メールアドレスまたはパスワードが正しくありません';
    if (status == 403) return 'アカウントが無効化されています';
    return 'ログインに失敗しました（${status ?? 'network error'}）';
  }
}

final authProvider =
    AsyncNotifierProvider<AuthNotifier, AuthState>(AuthNotifier.new);
