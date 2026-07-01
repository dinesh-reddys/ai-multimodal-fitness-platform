import 'dart:convert';

import 'package:http/http.dart' as http;

import '../models/analysis_result.dart';

class ApiClient {
  ApiClient({required this.baseUrl, http.Client? httpClient})
      : _http = httpClient ?? http.Client();

  factory ApiClient.fromEnvironment() {
    return ApiClient(
      baseUrl: const String.fromEnvironment(
        'API_BASE_URL',
        defaultValue: 'http://localhost:8080',
      ),
    );
  }

  final String baseUrl;
  final http.Client _http;

  Future<AnalysisResult> analyzeFood({
    required String imageBase64,
    required Map<String, dynamic> userProfile,
  }) {
    return _postAnalysis(
      path: '/v1/analyze/food',
      imageBase64: imageBase64,
      userProfile: userProfile,
    );
  }

  Future<AnalysisResult> analyzeEquipment({
    required String imageBase64,
    required Map<String, dynamic> userProfile,
  }) {
    return _postAnalysis(
      path: '/v1/analyze/equipment',
      imageBase64: imageBase64,
      userProfile: userProfile,
    );
  }

  Future<AnalysisResult> continueClarification({
    required String sessionId,
    required Map<String, dynamic> answers,
  }) async {
    final response = await _http.post(
      Uri.parse('$baseUrl/v1/clarifications/$sessionId'),
      headers: const {'Content-Type': 'application/json'},
      body: jsonEncode({'answers': answers}),
    );
    return _decode(response);
  }

  Future<AnalysisResult> _postAnalysis({
    required String path,
    required String imageBase64,
    required Map<String, dynamic> userProfile,
  }) async {
    final response = await _http.post(
      Uri.parse('$baseUrl$path'),
      headers: const {'Content-Type': 'application/json'},
      body: jsonEncode({
        'image_base64': imageBase64,
        'locale': 'en-US',
        'user_profile': userProfile,
      }),
    );
    return _decode(response);
  }

  AnalysisResult _decode(http.Response response) {
    final body = jsonDecode(response.body) as Map<String, dynamic>;
    if (response.statusCode < 200 || response.statusCode >= 300) {
      throw ApiException(body['error'] as String? ?? 'Request failed');
    }
    return AnalysisResult.fromJson(body);
  }
}

class ApiException implements Exception {
  ApiException(this.message);

  final String message;

  @override
  String toString() => message;
}
