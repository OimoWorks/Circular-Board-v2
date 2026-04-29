import 'package:dio/dio.dart';
import 'package:flutter_riverpod/flutter_riverpod.dart';
import 'package:flutter_secure_storage/flutter_secure_storage.dart';

import 'package:circular_board/core/config/api_config.dart';
import 'package:circular_board/features/auth/data/models/auth_models.dart';

const _kAccessToken = 'access_token';
const _kRefreshToken = 'refresh_token';

class AuthRepository {
  final Dio _dio;
  final FlutterSecureStorage _storage;

  AuthRepository()
      : _dio = Dio(BaseOptions(
          baseUrl: ApiConfig.baseUrl,
          connectTimeout: ApiConfig.connectTimeout,
          receiveTimeout: ApiConfig.receiveTimeout,
          headers: {'Content-Type': 'application/json'},
        )),
        _storage = const FlutterSecureStorage();

  Future<LoginResponse> login(LoginRequest req) async {
    final res = await _dio.post('/api/v1/auth/login', data: req.toJson());
    final response = LoginResponse.fromJson(res.data as Map<String, dynamic>);
    await _saveTokens(response.tokens);
    return response;
  }

  Future<AuthTokens> refresh() async {
    final rt = await _storage.read(key: _kRefreshToken);
    if (rt == null) throw Exception('refresh token not found');

    final res = await _dio.post(
      '/api/v1/auth/refresh',
      data: {'refresh_token': rt},
    );
    final tokens = AuthTokens.fromJson(res.data as Map<String, dynamic>);
    await _saveTokens(tokens);
    return tokens;
  }

  Future<void> logout() async {
    final at = await _storage.read(key: _kAccessToken);
    if (at != null) {
      try {
        await _dio.post(
          '/api/v1/auth/logout',
          options: Options(headers: {'Authorization': 'Bearer $at'}),
        );
      } catch (_) {}
    }
    await _clearTokens();
  }

  /// 保存済みアクセストークンでユーザー情報を取得する
  Future<UserInfo?> getMe() async {
    final at = await _storage.read(key: _kAccessToken);
    if (at == null) return null;
    final res = await _dio.get(
      '/api/v1/auth/me',
      options: Options(headers: {'Authorization': 'Bearer $at'}),
    );
    return UserInfo.fromJson(res.data as Map<String, dynamic>);
  }

  Future<String?> getAccessToken() => _storage.read(key: _kAccessToken);

  Future<void> _saveTokens(AuthTokens t) async {
    await _storage.write(key: _kAccessToken, value: t.accessToken);
    await _storage.write(key: _kRefreshToken, value: t.refreshToken);
  }

  Future<void> _clearTokens() async {
    await _storage.delete(key: _kAccessToken);
    await _storage.delete(key: _kRefreshToken);
  }
}

final authRepositoryProvider = Provider<AuthRepository>((_) => AuthRepository());
