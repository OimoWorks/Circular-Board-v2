import 'package:dio/dio.dart';
import 'package:file_picker/file_picker.dart';
import 'package:flutter/material.dart';
import 'package:flutter_riverpod/flutter_riverpod.dart';
import 'package:go_router/go_router.dart';

import 'package:circular_board/core/providers/settings_provider.dart';
import 'package:circular_board/features/auth/providers/auth_provider.dart';
import 'package:circular_board/features/files/data/models/file_models.dart';
import 'package:circular_board/features/files/providers/file_provider.dart';

class FileListScreen extends ConsumerStatefulWidget {
  const FileListScreen({super.key});

  @override
  ConsumerState<FileListScreen> createState() => _FileListScreenState();
}

class _FileListScreenState extends ConsumerState<FileListScreen> {
  int? _filterYear;
  int? _filterMonth;

  @override
  Widget build(BuildContext context) {
    final isSenior = ref.watch(settingsProvider).valueOrNull?.seniorMode ?? false;
    final isAdmin = ref.watch(authProvider).valueOrNull?.user?.isAdmin ?? false;
    final filesAsync = ref.watch(fileListProvider);

    return Scaffold(
      appBar: AppBar(
        title: const Text('ファイル'),
        actions: [
          IconButton(
            tooltip: 'フィルタ',
            icon: const Icon(Icons.filter_list),
            onPressed: () => _showFilterDialog(context),
          ),
        ],
      ),
      body: filesAsync.when(
        loading: () => const Center(child: CircularProgressIndicator()),
        error: (e, _) => Center(
          child: Column(
            mainAxisSize: MainAxisSize.min,
            children: [
              const Icon(Icons.error_outline, size: 48, color: Colors.red),
              const SizedBox(height: 12),
              Text('読み込みに失敗しました', style: Theme.of(context).textTheme.titleMedium),
              const SizedBox(height: 8),
              ElevatedButton(
                onPressed: () => ref
                    .read(fileListProvider.notifier)
                    .load(year: _filterYear, month: _filterMonth),
                child: const Text('再試行'),
              ),
            ],
          ),
        ),
        data: (files) {
          if (files.isEmpty) {
            return Center(
              child: Column(
                mainAxisSize: MainAxisSize.min,
                children: [
                  Icon(Icons.folder_open,
                      size: isSenior ? 80 : 64,
                      color: Theme.of(context).colorScheme.outline),
                  const SizedBox(height: 16),
                  Text(
                    'ファイルがありません',
                    style: Theme.of(context).textTheme.titleMedium,
                  ),
                ],
              ),
            );
          }
          return _GroupedFileList(
            files: files,
            isSenior: isSenior,
            isAdmin: isAdmin,
            filterYear: _filterYear,
            filterMonth: _filterMonth,
          );
        },
      ),
      floatingActionButton: isAdmin
          ? FloatingActionButton.extended(
              icon: const Icon(Icons.upload_file),
              label: const Text('アップロード'),
              onPressed: () => _showUploadDialog(context),
            )
          : null,
    );
  }

  Future<void> _showFilterDialog(BuildContext context) async {
    int? year = _filterYear;
    int? month = _filterMonth;

    await showDialog<void>(
      context: context,
      builder: (ctx) => _FilterDialog(
        initialYear: year,
        initialMonth: month,
        onApply: (y, m) {
          setState(() {
            _filterYear = y;
            _filterMonth = m;
          });
          ref
              .read(fileListProvider.notifier)
              .load(year: y, month: m);
        },
      ),
    );
  }

  Future<void> _showUploadDialog(BuildContext context) async {
    await showDialog<void>(
      context: context,
      builder: (ctx) => _UploadDialog(
        onUpload: (year, month, file) async {
          try {
            await ref
                .read(fileListProvider.notifier)
                .upload(year: year, month: month, file: file);
            if (context.mounted) {
              ScaffoldMessenger.of(context).showSnackBar(
                const SnackBar(content: Text('アップロードしました')),
              );
            }
          } catch (e) {
            if (context.mounted) {
              ScaffoldMessenger.of(context).showSnackBar(
                SnackBar(
                  content: Text('アップロードに失敗しました: $e'),
                  backgroundColor: Theme.of(context).colorScheme.error,
                ),
              );
            }
          }
        },
      ),
    );
  }
}

// ─── Grouped list ────────────────────────────────────────────────────────────

class _GroupedFileList extends ConsumerWidget {
  const _GroupedFileList({
    required this.files,
    required this.isSenior,
    required this.isAdmin,
    required this.filterYear,
    required this.filterMonth,
  });

  final List<FileItem> files;
  final bool isSenior;
  final bool isAdmin;
  final int? filterYear;
  final int? filterMonth;

  @override
  Widget build(BuildContext context, WidgetRef ref) {
    final grouped = ref.watch(groupedFilesProvider(files));
    final years = grouped.keys.toList()..sort((a, b) => b.compareTo(a));

    return ListView.builder(
      itemCount: years.length,
      itemBuilder: (ctx, yi) {
        final year = years[yi];
        final months = grouped[year]!.keys.toList()..sort((a, b) => b.compareTo(a));

        return ExpansionTile(
          initiallyExpanded: true,
          leading: Icon(Icons.calendar_today,
              size: isSenior ? 28 : 22,
              color: Theme.of(context).colorScheme.primary),
          title: Text(
            '$year年',
            style: Theme.of(context)
                .textTheme
                .titleMedium
                ?.copyWith(fontWeight: FontWeight.bold),
          ),
          children: [
            for (final month in months) ...[
              Padding(
                padding: const EdgeInsets.only(left: 16),
                child: ExpansionTile(
                  initiallyExpanded: true,
                  leading: Icon(Icons.folder,
                      size: isSenior ? 26 : 20,
                      color: Theme.of(context).colorScheme.secondary),
                  title: Text('$month月'),
                  children: [
                    for (final file in grouped[year]![month]!)
                      _FileListTile(
                        file: file,
                        isSenior: isSenior,
                        isAdmin: isAdmin,
                        filterYear: filterYear,
                        filterMonth: filterMonth,
                      ),
                  ],
                ),
              ),
            ],
          ],
        );
      },
    );
  }
}

// ─── File tile ────────────────────────────────────────────────────────────────

class _FileListTile extends ConsumerWidget {
  const _FileListTile({
    required this.file,
    required this.isSenior,
    required this.isAdmin,
    required this.filterYear,
    required this.filterMonth,
  });

  final FileItem file;
  final bool isSenior;
  final bool isAdmin;
  final int? filterYear;
  final int? filterMonth;

  @override
  Widget build(BuildContext context, WidgetRef ref) {
    final iconSize = isSenior ? 28.0 : 22.0;

    return ListTile(
      contentPadding: const EdgeInsets.symmetric(horizontal: 32, vertical: 4),
      leading: Icon(
        file.isPdf
            ? Icons.picture_as_pdf
            : file.isImage
                ? Icons.image_outlined
                : Icons.insert_drive_file_outlined,
        size: iconSize,
        color: file.isPdf ? Colors.red.shade700 : null,
      ),
      title: Text(
        file.filename,
        maxLines: 1,
        overflow: TextOverflow.ellipsis,
        style: TextStyle(fontSize: isSenior ? 16 : 14),
      ),
      subtitle: Text(
        file.fileSizeLabel,
        style: TextStyle(fontSize: isSenior ? 13 : 11),
      ),
      trailing: isAdmin
          ? IconButton(
              icon: Icon(Icons.delete_outline, size: iconSize),
              tooltip: '削除',
              onPressed: () => _confirmDelete(context, ref),
            )
          : null,
      onTap: () => context.push('/files/${file.id}'),
    );
  }

  Future<void> _confirmDelete(BuildContext context, WidgetRef ref) async {
    final confirmed = await showDialog<bool>(
      context: context,
      builder: (ctx) => AlertDialog(
        title: const Text('ファイルを削除'),
        content: Text('「${file.filename}」を削除しますか？'),
        actions: [
          TextButton(
            onPressed: () => Navigator.of(ctx).pop(false),
            child: const Text('キャンセル'),
          ),
          TextButton(
            onPressed: () => Navigator.of(ctx).pop(true),
            child: Text(
              '削除',
              style: TextStyle(
                  color: Theme.of(context).colorScheme.error),
            ),
          ),
        ],
      ),
    );
    if (confirmed == true && context.mounted) {
      try {
        await ref
            .read(fileListProvider.notifier)
            .delete(file.id, year: filterYear, month: filterMonth);
        if (context.mounted) {
          ScaffoldMessenger.of(context).showSnackBar(
            const SnackBar(content: Text('削除しました')),
          );
        }
      } catch (e) {
        if (context.mounted) {
          ScaffoldMessenger.of(context).showSnackBar(
            SnackBar(
              content: Text('削除に失敗しました: $e'),
              backgroundColor: Theme.of(context).colorScheme.error,
            ),
          );
        }
      }
    }
  }
}

// ─── Filter dialog ────────────────────────────────────────────────────────────

class _FilterDialog extends StatefulWidget {
  const _FilterDialog({
    required this.initialYear,
    required this.initialMonth,
    required this.onApply,
  });

  final int? initialYear;
  final int? initialMonth;
  final void Function(int? year, int? month) onApply;

  @override
  State<_FilterDialog> createState() => _FilterDialogState();
}

class _FilterDialogState extends State<_FilterDialog> {
  int? _year;
  int? _month;

  @override
  void initState() {
    super.initState();
    _year = widget.initialYear;
    _month = widget.initialMonth;
  }

  @override
  Widget build(BuildContext context) {
    final currentYear = DateTime.now().year;
    final years = List.generate(10, (i) => currentYear - i);

    return AlertDialog(
      title: const Text('フィルタ'),
      content: Column(
        mainAxisSize: MainAxisSize.min,
        children: [
          DropdownButtonFormField<int?>(
            value: _year,
            decoration: const InputDecoration(labelText: '年'),
            items: [
              const DropdownMenuItem(value: null, child: Text('すべて')),
              for (final y in years)
                DropdownMenuItem(value: y, child: Text('$y年')),
            ],
            onChanged: (v) => setState(() => _year = v),
          ),
          const SizedBox(height: 12),
          DropdownButtonFormField<int?>(
            value: _month,
            decoration: const InputDecoration(labelText: '月'),
            items: [
              const DropdownMenuItem(value: null, child: Text('すべて')),
              for (int m = 1; m <= 12; m++)
                DropdownMenuItem(value: m, child: Text('$m月')),
            ],
            onChanged: (v) => setState(() => _month = v),
          ),
        ],
      ),
      actions: [
        TextButton(
          onPressed: () {
            setState(() {
              _year = null;
              _month = null;
            });
            widget.onApply(null, null);
            Navigator.of(context).pop();
          },
          child: const Text('リセット'),
        ),
        ElevatedButton(
          onPressed: () {
            widget.onApply(_year, _month);
            Navigator.of(context).pop();
          },
          child: const Text('適用'),
        ),
      ],
    );
  }
}

// ─── Upload dialog ────────────────────────────────────────────────────────────

class _UploadDialog extends StatefulWidget {
  const _UploadDialog({required this.onUpload});

  final Future<void> Function(int year, int month, MultipartFile file) onUpload;

  @override
  State<_UploadDialog> createState() => _UploadDialogState();
}

class _UploadDialogState extends State<_UploadDialog> {
  int _year = DateTime.now().year;
  int _month = DateTime.now().month;
  PlatformFile? _pickedFile;
  bool _uploading = false;

  Future<void> _pickFile() async {
    final result = await FilePicker.platform.pickFiles(withData: true);
    if (result != null && result.files.isNotEmpty) {
      setState(() => _pickedFile = result.files.first);
    }
  }

  Future<void> _submit() async {
    if (_pickedFile == null) return;

    setState(() => _uploading = true);
    try {
      final bytes = _pickedFile!.bytes;
      if (bytes == null) return;

      final multipart = MultipartFile.fromBytes(
        bytes,
        filename: _pickedFile!.name,
      );
      await widget.onUpload(_year, _month, multipart);
      if (mounted) Navigator.of(context).pop();
    } finally {
      if (mounted) setState(() => _uploading = false);
    }
  }

  @override
  Widget build(BuildContext context) {
    final currentYear = DateTime.now().year;
    final years = List.generate(10, (i) => currentYear - i);

    return AlertDialog(
      title: const Text('ファイルをアップロード'),
      content: SingleChildScrollView(
        child: Column(
          mainAxisSize: MainAxisSize.min,
          crossAxisAlignment: CrossAxisAlignment.stretch,
          children: [
            Row(
              children: [
                Expanded(
                  child: DropdownButtonFormField<int>(
                    value: _year,
                    decoration: const InputDecoration(labelText: '年'),
                    items: years
                        .map((y) =>
                            DropdownMenuItem(value: y, child: Text('$y年')))
                        .toList(),
                    onChanged: (v) => setState(() => _year = v!),
                  ),
                ),
                const SizedBox(width: 12),
                Expanded(
                  child: DropdownButtonFormField<int>(
                    value: _month,
                    decoration: const InputDecoration(labelText: '月'),
                    items: List.generate(
                      12,
                      (i) => DropdownMenuItem(
                          value: i + 1, child: Text('${i + 1}月')),
                    ),
                    onChanged: (v) => setState(() => _month = v!),
                  ),
                ),
              ],
            ),
            const SizedBox(height: 16),
            OutlinedButton.icon(
              icon: const Icon(Icons.attach_file),
              label: Text(
                _pickedFile != null ? _pickedFile!.name : 'ファイルを選択',
                overflow: TextOverflow.ellipsis,
              ),
              onPressed: _pickFile,
            ),
          ],
        ),
      ),
      actions: [
        TextButton(
          onPressed: _uploading ? null : () => Navigator.of(context).pop(),
          child: const Text('キャンセル'),
        ),
        ElevatedButton(
          onPressed: (_pickedFile == null || _uploading) ? null : _submit,
          child: _uploading
              ? const SizedBox(
                  width: 18,
                  height: 18,
                  child: CircularProgressIndicator(strokeWidth: 2),
                )
              : const Text('アップロード'),
        ),
      ],
    );
  }
}
