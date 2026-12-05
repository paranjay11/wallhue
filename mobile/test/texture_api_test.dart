import 'dart:async';
import 'dart:convert';
import 'dart:typed_data';

import 'package:flutter_test/flutter_test.dart';
import 'package:http/http.dart' as http;
import 'package:http/testing.dart';
import 'package:wallhue/api/api_client.dart';

void main() {
  test(
    'createTextures sends three multipart byte files and client header',
    () async {
      late http.MultipartRequest seen;
      final client = ApiClient(
        baseUrl: 'http://test',
        client: MockClient.streaming((request, _) async {
          expect(request, isA<http.MultipartRequest>());
          seen = request as http.MultipartRequest;
          return http.StreamedResponse(
            Stream.value(
              utf8.encode(
                jsonEncode({
                  'items': [
                    textureJson('a'),
                    textureJson('b'),
                    textureJson('c'),
                  ],
                  'recommended_id': 'b',
                }),
              ),
            ),
            201,
          );
        }),
      );

      final batch = await client.createTextures([
        Uint8List.fromList([1, 2]),
        Uint8List.fromList([3, 4]),
        Uint8List.fromList([5, 6]),
      ]);

      expect(seen.url.toString(), 'http://test/api/v1/textures');
      expect(seen.headers['X-WallHue-Client'], '1');
      expect(
        seen.headers['Content-Type'],
        startsWith('multipart/form-data; boundary='),
      );
      expect(seen.files, hasLength(3));
      expect(seen.files[1].filename, 'photo-1');
      expect(seen.files[1].length, 2);
      expect(batch.items, hasLength(3));
      expect(batch.recommendedId, 'b');
      expect(batch.items.first.id, 'a');
      expect(batch.items.first.createdAt, DateTime.utc(2026, 12, 5));
    },
  );

  test('createTextures throws ApiException for a failed upload', () async {
    final client = ApiClient(
      baseUrl: 'http://test',
      client: MockClient(
        (request) async =>
            http.Response('{"error":{"message":"bad photos"}}', 422),
      ),
    );

    expect(
      () => client.createTextures([Uint8List(1), Uint8List(1), Uint8List(1)]),
      throwsA(
        isA<ApiException>().having((e) => e.statusCode, 'statusCode', 422),
      ),
    );
  });

  test('createTextures times out when the server stops responding', () async {
    final never = Completer<http.StreamedResponse>();
    final client = ApiClient(
      baseUrl: 'http://test',
      requestTimeout: const Duration(milliseconds: 10),
      client: MockClient.streaming((request, _) => never.future),
    );

    await expectLater(
      client.createTextures([Uint8List(1), Uint8List(1), Uint8List(1)]),
      throwsA(isA<TimeoutException>()),
    );
  });

  test('listTextures times out when the server stops responding', () async {
    final never = Completer<http.Response>();
    final client = ApiClient(
      baseUrl: 'http://test',
      requestTimeout: const Duration(milliseconds: 10),
      client: MockClient((request) => never.future),
    );

    await expectLater(client.listTextures(), throwsA(isA<TimeoutException>()));
  });

  test('listTextures parses an empty library', () async {
    final client = ApiClient(
      baseUrl: 'http://test',
      client: MockClient((request) async {
        expect(request.url.path, '/api/v1/textures');
        expect(request.method, 'GET');
        return http.Response('[]', 200);
      }),
    );

    expect(await client.listTextures(), isEmpty);
  });

  test('deleteTexture accepts 204 and throws on 404', () async {
    final codes = <int>[204, 404];
    final client = ApiClient(
      baseUrl: 'http://test',
      client: MockClient((request) async {
        expect(request.method, 'DELETE');
        expect(request.url.path, '/api/v1/textures/a');
        return http.Response('', codes.removeAt(0));
      }),
    );

    await client.deleteTexture('a');
    expect(() => client.deleteTexture('a'), throwsA(isA<ApiException>()));
  });

  test('resolveUri handles configured, same-origin, and absolute URLs', () {
    final configured = ApiClient(baseUrl: 'http://192.168.1.20:8080');
    expect(
      configured.resolveUri('/api/v1/textures/a/tile').toString(),
      'http://192.168.1.20:8080/api/v1/textures/a/tile',
    );
    final sameOrigin = ApiClient(baseUrl: '');
    expect(
      sameOrigin.resolveUri('/api/v1/textures/a/tile').toString(),
      '/api/v1/textures/a/tile',
    );
    expect(
      configured.resolveUri('https://cdn.test/a.png').toString(),
      'https://cdn.test/a.png',
    );
  });
}

Map<String, dynamic> textureJson(String id) => {
  'id': id,
  'width': 1024,
  'height': 1024,
  'tile_url': '/api/v1/textures/$id/tile',
  'created_at': '2026-12-05T00:00:00Z',
};
