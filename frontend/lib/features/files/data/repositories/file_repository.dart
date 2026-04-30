import 'package:dio/dio.dart';
import 'package:flutter_riverpod/flutter_riverpod.dart';

import 'package:circular_board/core/providers/dio_provider.dart';
import 'package:circular_board/features/files/data/models/file_models.dart';

class FileRepository {
  FileRepository(this._dio);

  final Dio _dio;

  Future<List<FileItem>> listFiles({int? year, int? month}) async {
    final params = <String, dynamic>{};
    if (year != null) params['year'] = year;
    if (month != null) params['month'] = month;

    final res = await _dio.get('/api/v1/files', queryParameters: params);
    final list = res.data as List<dynamic>;
    return list
        .map((e) => FileItem.fromJson(e as Map<String, dynamic>))
        .toList();
  }

  Future<FileItem> uploadFile({
    required int year,
    required int month,
    required MultipartFile file,
  }) async {
    final form = FormData.fromMap({
      'file': file,
      'year': year.toString(),
      'month': month.toString(),
    });
    final res = await _dio.post(
      '/api/v1/files',
      data: form,
      options: Options(contentType: 'multipart/form-data'),
    );
    return FileItem.fromJson(res.data as Map<String, dynamic>);
  }

  Future<void> deleteFile(String id) async {
    await _dio.delete('/api/v1/files/$id');
  }

  /// ファイルをバイト列として取得する（プレビュー・ダウンロード用）
  Future<List<int>> downloadBytes(String id) async {
    final res = await _dio.get<List<int>>(
      '/api/v1/files/$id',
      options: Options(responseType: ResponseType.bytes),
    );
    return res.data ?? [];
  }

  /// ダウンロード用URL（Content-Disposition: attachment）
  String downloadUrl(String id) =>
      '${_dio.options.baseUrl}/api/v1/files/$id?download=true';
}

final fileRepositoryProvider = Provider<FileRepository>(
  (ref) => FileRepository(ref.watch(dioProvider)),
);
