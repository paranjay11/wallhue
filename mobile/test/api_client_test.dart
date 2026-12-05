import 'dart:convert';

import 'package:flutter_test/flutter_test.dart';
import 'package:http/http.dart' as http;
import 'package:http/testing.dart';
import 'package:wallhue/api/api_client.dart';
import 'package:wallhue/models/product.dart';

void main() {
  group('ApiClient.listProducts', () {
    test('uses same-origin relative URLs by default', () async {
      Uri? requestedUri;
      final client = ApiClient(
        baseUrl: ApiClient.defaultBaseUrl,
        client: MockClient((request) async {
          requestedUri = request.url;
          return http.Response(
            jsonEncode({'items': [], 'total': 0, 'limit': 24, 'offset': 0}),
            200,
          );
        }),
      );

      await client.listProducts();

      expect(ApiClient.defaultBaseUrl, isEmpty);
      expect(requestedUri, isNotNull);
      expect(requestedUri!.hasScheme, isFalse);
      expect(requestedUri!.path, '/api/v1/products');
    });

    test('parses a product page from the backend shape', () async {
      final client = ApiClient(
        baseUrl: 'http://test',
        client: MockClient((request) async {
          if (request.url.path != '/api/v1/products') {
            return http.Response('not found', 404);
          }
          final body = jsonEncode({
            'items': [
              productJson(
                id: 'p-limewash',
                name: 'Huebrush Limewash Paint',
                kind: 'texture',
                priceCents: 8900,
                color: '#EFE6D8',
                tileUrl: 'https://example.test/tile.jpg',
              ),
              productJson(
                id: 'p-vase',
                name: 'Halo Ceramic Vase',
                kind: 'decor',
                priceCents: 4900,
              ),
            ],
            'total': 2,
            'limit': 24,
            'offset': 0,
          });
          return http.Response(body, 200);
        }),
      );

      final page = await client.listProducts();

      expect(page.total, 2);
      expect(page.items, hasLength(2));
      final limewash = page.items.first;
      expect(limewash.id, 'p-limewash');
      expect(limewash.isTexture, isTrue);
      expect(limewash.tileUrl, 'https://example.test/tile.jpg');
      expect(limewash.priceCents, 8900);
      expect(limewash.firstVariant!.color, '#EFE6D8');
      final vase = page.items[1];
      expect(vase.isTexture, isFalse);
    });

    test('sends filters as query parameters', () async {
      Map<String, String>? seenQuery;
      final client = ApiClient(
        baseUrl: 'http://test',
        client: MockClient((request) async {
          seenQuery = request.url.queryParameters;
          return http.Response(
            jsonEncode({'items': [], 'total': 0, 'limit': 10, 'offset': 0}),
            200,
          );
        }),
      );

      await client.listProducts(
        kind: 'texture',
        category: 'paint-textures',
        query: 'plaster',
        limit: 10,
        offset: 20,
      );

      expect(seenQuery, isNotNull);
      expect(seenQuery!['kind'], 'texture');
      expect(seenQuery!['category'], 'paint-textures');
      expect(seenQuery!['q'], 'plaster');
      expect(seenQuery!['limit'], '10');
      expect(seenQuery!['offset'], '20');
    });

    test('throws ApiException on a non-2xx answer', () async {
      final client = ApiClient(
        baseUrl: 'http://test',
        client: MockClient(
          (request) async => http.Response('{"error":{"message":"nope"}}', 404),
        ),
      );

      expect(() => client.getProduct('nope'), throwsA(isA<ApiException>()));
    });
  });

  group('formatCents', () {
    test('formats dollars with thousands separators', () {
      expect(formatCents(4900), r'$49');
      expect(formatCents(8900), r'$89');
      expect(formatCents(179900), r'$1,799');
      expect(formatCents(123456789), r'$1,234,567');
    });
  });
}
