import 'dart:io';

import 'package:file_picker/file_picker.dart';

Future<List<File>> pickFiles() async {
  final results = await FilePicker.platform.pickFiles(
    allowMultiple: true,
    type: FileType.image,
    withData: true,
  );

  if (results == null || results.files.isEmpty) return [];

  final files = results.files
      .where((f) => f.path != null)
      .map((f) => File(f.path!))
      .toList();

  return files;
}
