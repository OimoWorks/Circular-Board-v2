import 'dart:io';
import 'dart:typed_data';

import 'package:flutter/foundation.dart' show kIsWeb;
import 'package:flutter/material.dart';
import 'package:flutter_riverpod/flutter_riverpod.dart';
import 'package:open_filex/open_filex.dart';
import 'package:path_provider/path_provider.dart';
import 'package:pdfx/pdfx.dart';
import 'package:url_launcher/url_launcher.dart';

import 'package:circular_board/features/files/data/models/file_models.dart';
import 'package:circular_board/features/files/data/repositories/file_repository.dart';
import 'package:circular_board/features/files/providers/file_provider.dart';

// ─── Providers ────────────────────────────────────────────────────────────────

final _fileByIdProvider = FutureProvider.family<FileItem?, String>((ref, id) async {
  final files = await ref.watch(fileListProvider.future);
  try {
    return files.firstWhere((f) => f.id == id);
  } catch (_) {
    return null;
  }
});

final _fileBytesProvider =
    FutureProvider.family<Uint8List, String>((ref, id) async {
  final bytes = await ref.watch(fileRepositoryProvider).downloadBytes(id);
  return Uint8List.fromList(bytes);
});

// ─── Screen ───────────────────────────────────────────────────────────────────

class FilePreviewScreen extends ConsumerWidget {
  const FilePreviewScreen({super.key, required this.fileId});

  final String fileId;

  @override
  Widget build(BuildContext context, WidgetRef ref) {
    final fileAsync = ref.watch(_fileByIdProvider(fileId));

    return fileAsync.when(
      loading: () => Scaffold(
        appBar: AppBar(),
        body: const Center(child: CircularProgressIndicator()),
      ),
      error: (e, _) => Scaffold(
        appBar: AppBar(title: const Text('エラー')),
        body: Center(child: Text('$e')),
      ),
      data: (file) {
        if (file == null) {
          return Scaffold(
            appBar: AppBar(title: const Text('ファイル')),
            body: const Center(child: Text('ファイルが見つかりません')),
          );
        }
        return _PreviewScaffold(file: file, fileId: fileId);
      },
    );
  }
}

// ─── Scaffold with download button ────────────────────────────────────────────

class _PreviewScaffold extends ConsumerWidget {
  const _PreviewScaffold({required this.file, required this.fileId});

  final FileItem file;
  final String fileId;

  @override
  Widget build(BuildContext context, WidgetRef ref) {
    return Scaffold(
      appBar: AppBar(
        title: Text(
          file.filename,
          maxLines: 1,
          overflow: TextOverflow.ellipsis,
        ),
        actions: [
          IconButton(
            tooltip: 'ダウンロード',
            icon: const Icon(Icons.download),
            onPressed: () => _download(context, ref),
          ),
        ],
      ),
      body: _PreviewBody(file: file, fileId: fileId),
    );
  }

  Future<void> _download(BuildContext context, WidgetRef ref) async {
    final repo = ref.read(fileRepositoryProvider);

    if (kIsWeb) {
      final url = repo.downloadUrl(fileId);
      final uri = Uri.parse(url);
      if (await canLaunchUrl(uri)) {
        await launchUrl(uri);
      }
      return;
    }

    try {
      final bytes = await repo.downloadBytes(fileId);
      final dir = await getApplicationDocumentsDirectory();
      final path = '${dir.path}/${file.filename}';
      await File(path).writeAsBytes(bytes);
      await OpenFilex.open(path);
    } catch (e) {
      if (context.mounted) {
        ScaffoldMessenger.of(context).showSnackBar(
          SnackBar(
            content: Text('ダウンロードに失敗しました: $e'),
            backgroundColor: Theme.of(context).colorScheme.error,
          ),
        );
      }
    }
  }
}

// ─── Preview body ─────────────────────────────────────────────────────────────

class _PreviewBody extends ConsumerWidget {
  const _PreviewBody({required this.file, required this.fileId});

  final FileItem file;
  final String fileId;

  @override
  Widget build(BuildContext context, WidgetRef ref) {
    final bytesAsync = ref.watch(_fileBytesProvider(fileId));

    return bytesAsync.when(
      loading: () => const Center(child: CircularProgressIndicator()),
      error: (e, _) => Center(
        child: Column(
          mainAxisSize: MainAxisSize.min,
          children: [
            const Icon(Icons.error_outline, size: 48, color: Colors.red),
            const SizedBox(height: 12),
            const Text('読み込みに失敗しました'),
            const SizedBox(height: 8),
            ElevatedButton(
              onPressed: () => ref.invalidate(_fileBytesProvider(fileId)),
              child: const Text('再試行'),
            ),
          ],
        ),
      ),
      data: (bytes) {
        if (file.isPdf) {
          return _PdfPreview(bytes: bytes);
        }
        if (file.isImage) {
          return InteractiveViewer(
            child: Center(child: Image.memory(bytes)),
          );
        }
        return Center(
          child: Column(
            mainAxisSize: MainAxisSize.min,
            children: [
              const Icon(Icons.insert_drive_file, size: 72),
              const SizedBox(height: 16),
              Text(file.filename,
                  style: Theme.of(context).textTheme.titleMedium),
              const SizedBox(height: 8),
              Text(file.fileSizeLabel),
            ],
          ),
        );
      },
    );
  }
}

// ─── PDF preview ─────────────────────────────────────────────────────────────

class _PdfPreview extends StatefulWidget {
  const _PdfPreview({required this.bytes});

  final Uint8List bytes;

  @override
  State<_PdfPreview> createState() => _PdfPreviewState();
}

class _PdfPreviewState extends State<_PdfPreview> {
  late final PdfController _controller;

  @override
  void initState() {
    super.initState();
    _controller = PdfController(
      document: PdfDocument.openData(widget.bytes),
    );
  }

  @override
  void dispose() {
    _controller.dispose();
    super.dispose();
  }

  @override
  Widget build(BuildContext context) {
    return PdfView(
      controller: _controller,
      scrollDirection: Axis.vertical,
    );
  }
}
