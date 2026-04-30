import 'package:dio/dio.dart';
import 'package:flutter_riverpod/flutter_riverpod.dart';

import 'package:circular_board/features/files/data/models/file_models.dart';
import 'package:circular_board/features/files/data/repositories/file_repository.dart';

class FileListNotifier extends AsyncNotifier<List<FileItem>> {
  late FileRepository _repo;

  @override
  Future<List<FileItem>> build() async {
    _repo = ref.watch(fileRepositoryProvider);
    return _repo.listFiles();
  }

  Future<void> load({int? year, int? month}) async {
    state = const AsyncLoading();
    state = await AsyncValue.guard(
      () => _repo.listFiles(year: year, month: month),
    );
  }

  Future<void> upload({
    required int year,
    required int month,
    required MultipartFile file,
  }) async {
    await _repo.uploadFile(year: year, month: month, file: file);
    await load(year: year, month: month);
  }

  Future<void> delete(String id, {int? year, int? month}) async {
    await _repo.deleteFile(id);
    await load(year: year, month: month);
  }
}

final fileListProvider =
    AsyncNotifierProvider<FileListNotifier, List<FileItem>>(
  FileListNotifier.new,
);

/// 年・月フィルタ付きで絞り込んだビュー（年→月のグルーピングに使用）
final groupedFilesProvider = Provider.family<
    Map<int, Map<int, List<FileItem>>>, List<FileItem>>((ref, files) {
  final map = <int, Map<int, List<FileItem>>>{};
  for (final f in files) {
    map.putIfAbsent(f.year, () => {});
    map[f.year]!.putIfAbsent(f.month, () => []);
    map[f.year]![f.month]!.add(f);
  }
  return map;
});
