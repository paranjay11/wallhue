import 'dart:convert';

import 'package:http/http.dart' as http;

import '../models/product.dart';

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
/// The base URL comes from --dart-define=WALLHUE_API_URL=... so the same
/// build can point at localhost (desktop web) or the PC's Wi-Fi address
/// (phone browser), per decision.txt D1/D6.
class ApiClient {
  ApiClient({required this.baseUrl, http.Client? client})
      : _client = client ?? http.Client();

  final String baseUrl;
  final http.Client _client;

  static const defaultBaseUrl =
      String.fromEnvironment('WALLHUE_API_URL', defaultValue: 'http://localhost:8080');

  Uri _uri(String path, [Map<String, String>? query]) {
    final uri = Uri.parse('$baseUrl$path');
    return query == null || query.isEmpty ? uri : uri.replace(queryParameters: query);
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
      if (category != null) 'category': category,
      if (kind != null) 'kind': kind,
      if (color != null) 'color': color,
      if (material != null) 'material': material,
      if (query != null) 'q': query,
      if (maxPriceCents != null) 'max_price': '$maxPriceCents',
      if (sort != null) 'sort': sort,
      if (limit != null) 'limit': '$limit',
      if (offset != null) 'offset': '$offset',
    };
    final res = await _client.get(_uri('/api/v1/products', params));
    _ensureOk(res);
    return ProductPage.fromJson(jsonDecode(res.body) as Map<String, dynamic>);
  }

  Future<Product> getProduct(String id) async {
    final res = await _client.get(_uri('/api/v1/products/$id'));
    _ensureOk(res);
    return Product.fromJson(jsonDecode(res.body) as Map<String, dynamic>);
  }

  void _ensureOk(http.Response res) {
    if (res.statusCode < 200 || res.statusCode >= 300) {
      throw ApiException(res.statusCode, res.body);
    }
  }
}
