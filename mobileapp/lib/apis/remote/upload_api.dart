import 'dart:io';
import 'package:dio/dio.dart';
import '../../core/services/dio_service.dart';

class UploadApi {
  final DioService _dioService = DioService.instance;

  // ---------------- UPLOAD ATTACHMENT ----------------
  Future<String?> uploadAttachment(File file, int privateId) async {
    try {
      final formData = FormData.fromMap({
        'file': await MultipartFile.fromFile(
          file.path,
          filename: file.path.split('/').last,
        ),
      });

      final res = await _dioService.dio.post(
        '/files/$privateId',
        data: formData,
      );

      if (res.data['success'] == true) return res.data['data'];
      return null;
    } catch (_) {
      return null;
    }
  }
}
