import 'dart:async';
import 'dart:convert';
import 'dart:typed_data';

import 'package:http/http.dart' as http;

import '../models/product.dart';
import '../models/texture_item.dart';
import '../services/texture_repository.dart';

/// Thrown when the backend answers with a non-2xx status.
class ApiException implements Exception {
  ApiException(this.statusCode, this.message);

  final int statusCode;
  final String message;

  @override
  String toString() => 'ApiException($statusCode): $message';
}

/// Thin HTTP client for the Wallhue Go backend.
///
/// The default empty base URL makes browser requests same-origin when the Go
/// server hosts build/web. Set `--dart-define=WALLHUE_API_URL=http://PC-IP:8080`
/// for a native phone build or a separately hosted development web server.
class ApiClient implements TextureRepository {
  ApiClient({
    required this.baseUrl,
    http.Client? client,
    Duration? requestTimeout,
  }) : _client = client ?? http.Client(),
       _requestTimeout = requestTimeout ?? const Duration(seconds: 30);

  final String baseUrl;
  final http.Client _client;
  final Duration _requestTimeout;

  static const defaultBaseUrl = String.fromEnvironment('WALLHUE_API_URL');

  Uri _uri(String path, [Map<String, String>? query]) {
    final uri = Uri.parse('$baseUrl$path');
    return query == null || query.isEmpty
        ? uri
        : uri.replace(queryParameters: query);
  }

  Future<ProductPage> listProducts({
    String? category,
    String? kind,
    String? color,
    String? material,
    String? query,
    int? maxPriceCents,
    String? sort,
    int? limit,
    int? offset,
  }) async {
    final params = <String, String>{
      'category': ?category,
      'kind': ?kind,
      'color': ?color,
      'material': ?material,
      'q': ?query,
      if (maxPriceCents != null) 'max_price': '$maxPriceCents',
      'sort': ?sort,
      if (limit != null) 'limit': '$limit',
      if (offset != null) 'offset': '$offset',
    };
    final res = await _client
        .get(_uri('/api/v1/products', params))
        .timeout(_requestTimeout);
    _ensureOk(res);
    return ProductPage.fromJson(jsonDecode(res.body) as Map<String, dynamic>);
  }

  Future<Product> getProduct(String id) async {
    final res = await _client
        .get(_uri('/api/v1/products/$id'))
        .timeout(_requestTimeout);
    _ensureOk(res);
    return Product.fromJson(jsonDecode(res.body) as Map<String, dynamic>);
  }

  @override
  Future<TextureBatch> createTextures(List<Uint8List> photos) async {
    final request = http.MultipartRequest('POST', _uri('/api/v1/textures'));
    request.headers['X-WallHue-Client'] = '1';
    for (var i = 0; i < photos.length; i++) {
      request.files.add(
        http.MultipartFile.fromBytes('photos', photos[i], filename: 'photo-$i'),
      );
    }
    final streamed = await _client.send(request).timeout(_requestTimeout);
    final res = await http.Response.fromStream(
      streamed,
    ).timeout(_requestTimeout);
    _ensureOk(res);
    return TextureBatch.fromJson(jsonDecode(res.body) as Map<String, dynamic>);
  }

  @override
  Future<List<TextureItem>> listTextures() async {
    final res = await _client
        .get(_uri('/api/v1/textures'))
        .timeout(_requestTimeout);
    _ensureOk(res);
    return (jsonDecode(res.body) as List<dynamic>)
        .map((item) => TextureItem.fromJson(item as Map<String, dynamic>))
        .toList();
  }

  @override
  Future<void> deleteTexture(String id) async {
    final res = await _client
        .delete(_uri('/api/v1/textures/$id'))
        .timeout(_requestTimeout);
    _ensureOk(res);
  }

  @override
  Uri resolveUri(String path) {
    final uri = Uri.parse(path);
    if (uri.hasScheme || baseUrl.isEmpty) return uri;
    return Uri.parse(baseUrl).resolveUri(uri);
  }

  void _ensureOk(http.Response res) {
    if (res.statusCode < 200 || res.statusCode >= 300) {
      throw ApiException(res.statusCode, res.body);
    }
  }
}
