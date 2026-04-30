class FileItem {
  final String id;
  final String associationId;
  final int year;
  final int month;
  final String filename;
  final int fileSize;
  final String contentType;
  final String uploadedBy;
  final DateTime createdAt;

  const FileItem({
    required this.id,
    required this.associationId,
    required this.year,
    required this.month,
    required this.filename,
    required this.fileSize,
    required this.contentType,
    required this.uploadedBy,
    required this.createdAt,
  });

  factory FileItem.fromJson(Map<String, dynamic> json) => FileItem(
        id: (json['id'] as String?) ?? '',
        associationId: (json['association_id'] as String?) ?? '',
        year: (json['year'] as num).toInt(),
        month: (json['month'] as num).toInt(),
        filename: (json['filename'] as String?) ?? '',
        fileSize: (json['file_size'] as num?)?.toInt() ?? 0,
        contentType: (json['content_type'] as String?) ?? 'application/octet-stream',
        uploadedBy: (json['uploaded_by'] as String?) ?? '',
        createdAt: DateTime.parse((json['created_at'] as String?) ?? DateTime.now().toIso8601String()),
      );

  bool get isPdf => contentType == 'application/pdf' ||
      filename.toLowerCase().endsWith('.pdf');

  bool get isImage => contentType.startsWith('image/');

  String get fileSizeLabel {
    if (fileSize < 1024) return '${fileSize}B';
    if (fileSize < 1024 * 1024) return '${(fileSize / 1024).toStringAsFixed(1)}KB';
    return '${(fileSize / (1024 * 1024)).toStringAsFixed(1)}MB';
  }
}
