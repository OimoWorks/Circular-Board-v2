import 'package:dio/dio.dart';
import 'package:flutter_riverpod/flutter_riverpod.dart';
import 'package:flutter_secure_storage/flutter_secure_storage.dart';

import 'package:circular_board/core/config/api_config.dart';

const _kAccessToken = 'access_token';
const _kRefreshToken = 'refresh_token';

/// 認証済みDioインスタンス — アクセストークンを自動付与し、
/// 401 時にリフレッシュを一度だけ試みる
final dioProvider = Provider<Dio>((ref) {
  final dio = Dio(BaseOptions(
    baseUrl: ApiConfig.baseUrl,
    connectTimeout: ApiConfig.connectTimeout,
    receiveTimeout: const Duration(seconds: 60),
    headers: {'Content-Type': 'application/json'},
  ));

  dio.interceptors.add(_AuthInterceptor(dio));
  return dio;
});

class _AuthInterceptor extends Interceptor {
  _AuthInterceptor(this._dio);

  final Dio _dio;
  final _storage = const FlutterSecureStorage();
  bool _refreshing = false;

  @override
  Future<void> onRequest(
    RequestOptions options,
    RequestInterceptorHandler handler,
  ) async {
    final token = await _storage.read(key: _kAccessToken);
    if (token != null) {
      options.headers['Authorization'] = 'Bearer $token';
    }
    handler.next(options);
  }

  @override
  Future<void> onError(
    DioException err,
    ErrorInterceptorHandler handler,
  ) async {
    if (err.response?.statusCode == 401 && !_refreshing) {
      _refreshing = true;
      try {
        final rt = await _storage.read(key: _kRefreshToken);
        if (rt != null) {
          final res = await _dio.post(
            '/api/v1/auth/refresh',
            data: {'refresh_token': rt},
            options: Options(headers: {'Authorization': null}),
          );
          final at = res.data['access_token'] as String;
          final newRt = res.data['refresh_token'] as String;
          await _storage.write(key: _kAccessToken, value: at);
          await _storage.write(key: _kRefreshToken, value: newRt);

          // 元リクエストを新トークンで再試行
          err.requestOptions.headers['Authorization'] = 'Bearer $at';
          final retried = await _dio.fetch(err.requestOptions);
          handler.resolve(retried);
          return;
        }
      } catch (_) {
        await _storage.delete(key: _kAccessToken);
        await _storage.delete(key: _kRefreshToken);
      } finally {
        _refreshing = false;
      }
    }
    handler.next(err);
  }
}
