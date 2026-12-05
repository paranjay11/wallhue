import 'dart:async';
import 'dart:convert';
import 'dart:typed_data';

import 'package:flutter/material.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:http/http.dart' as http;
import 'package:http/testing.dart';
import 'package:wallhue/api/api_client.dart';
import 'package:wallhue/models/texture_item.dart';
import 'package:wallhue/screens/home_shell.dart';
import 'package:wallhue/screens/texture_candidates_screen.dart';
import 'package:wallhue/screens/texture_capture_screen.dart';
import 'package:wallhue/screens/texture_library_screen.dart';
import 'package:wallhue/services/texture_repository.dart';
import 'package:wallhue/services/texture_selection_controller.dart';

void main() {
  testWidgets('capture validates that at least three photos are selected', (
    tester,
  ) async {
    final repo = FakeTextureRepository();
    await tester.pumpWidget(
      MaterialApp(
        home: TextureCaptureScreen(
          repository: repo,
          selection: TextureSelectionController(),
          picker: () async => [testPixel, testPixel],
        ),
      ),
    );

    await tester.tap(find.byKey(const Key('choose-photos')));
    await tester.pumpAndSettle();

    expect(find.text('Choose 3 or 4 photos.'), findsOneWidget);
    expect(repo.createCalls, 0);
  });

  testWidgets('capture rejects more than four photos', (tester) async {
    await tester.pumpWidget(
      MaterialApp(
        home: TextureCaptureScreen(
          repository: FakeTextureRepository(),
          selection: TextureSelectionController(),
          picker: () async => List.filled(5, testPixel),
        ),
      ),
    );

    await tester.tap(find.byKey(const Key('choose-photos')));
    await tester.pumpAndSettle();
    expect(find.text('Choose 3 or 4 photos.'), findsOneWidget);
  });

  testWidgets(
    'upload shows progress, retains failure selections, and retries',
    (tester) async {
      final repo = FakeTextureRepository();
      var calls = 0;
      final firstUpload = Completer<TextureBatch>();
      repo.onCreate = (photos) {
        calls++;
        if (calls == 1) return firstUpload.future;
        return Future.value(testBatch());
      };
      await tester.pumpWidget(
        MaterialApp(
          home: TextureCaptureScreen(
            repository: repo,
            selection: TextureSelectionController(),
            picker: () async => List.filled(3, testPixel),
          ),
        ),
      );

      await tester.tap(find.byKey(const Key('choose-photos')));
      await tester.pump();
      expect(find.text('3 photos selected'), findsOneWidget);

      await tester.tap(find.byKey(const Key('upload-photos')));
      await tester.pump();
      expect(find.byKey(const Key('upload-progress')), findsOneWidget);
      firstUpload.completeError(ApiException(503, 'offline'));
      await tester.pumpAndSettle();
      expect(
        find.text('Could not generate textures. Check the photos and retry.'),
        findsOneWidget,
      );
      expect(find.text('3 photos selected'), findsOneWidget);

      await tester.tap(find.byKey(const Key('upload-photos')));
      await tester.pumpAndSettle();
      expect(find.byType(TextureCandidatesScreen), findsOneWidget);
      expect(calls, 2);
    },
  );

  testWidgets('upload timeout shows a timeout error and keeps selections', (
    tester,
  ) async {
    final repo = FakeTextureRepository();
    repo.onCreate = (photos) =>
        Future.error(TimeoutException('texture upload timed out'));
    await tester.pumpWidget(
      MaterialApp(
        home: TextureCaptureScreen(
          repository: repo,
          selection: TextureSelectionController(),
          picker: () async => List.filled(3, testPixel),
        ),
      ),
    );

    await tester.tap(find.byKey(const Key('choose-photos')));
    await tester.pump();
    await tester.tap(find.byKey(const Key('upload-photos')));
    await tester.pumpAndSettle();

    expect(
      find.text(
        'Texture generation timed out. Check the Wi-Fi connection and retry.',
      ),
      findsOneWidget,
    );
    expect(find.text('3 photos selected'), findsOneWidget);
  });

  testWidgets('candidate switching, use, and delete update selection', (
    tester,
  ) async {
    await useTallSurface(tester);
    final repo = FakeTextureRepository();
    repo.onDelete = (_) async {};
    final selection = TextureSelectionController();
    addTearDown(selection.dispose);
    await tester.pumpWidget(
      MaterialApp(
        home: TextureCandidatesScreen(
          repository: repo,
          selection: selection,
          batch: testBatch(),
          imageBuilder: testTextureImage,
        ),
      ),
    );

    expect(find.byKey(const Key('repeated-preview-b')), findsOneWidget);
    await tester.tap(find.byKey(const Key('candidate-c')));
    await tester.pump();
    expect(find.byKey(const Key('repeated-preview-c')), findsOneWidget);

    await tester.tap(find.byKey(const Key('use-texture')));
    await tester.pump();
    expect(selection.selected?.id, 'c');

    await tester.tap(find.byKey(const Key('delete-texture')));
    await tester.pumpAndSettle();
    await tester.tap(find.text('Delete').last);
    await tester.pumpAndSettle();
    expect(repo.deleted, ['c']);
    expect(selection.selected, isNull);
    expect(find.byKey(const Key('repeated-preview-b')), findsOneWidget);
  });

  testWidgets('delete failure is shown without changing selection', (
    tester,
  ) async {
    await useTallSurface(tester);
    final repo = FakeTextureRepository();
    repo.onDelete = (_) async => throw ApiException(500, 'disk');
    final selection = TextureSelectionController();
    addTearDown(selection.dispose);
    await tester.pumpWidget(
      MaterialApp(
        home: TextureCandidatesScreen(
          repository: repo,
          selection: selection,
          batch: testBatch(),
          imageBuilder: testTextureImage,
        ),
      ),
    );
    await tester.tap(find.byKey(const Key('use-texture')));
    await tester.pump();
    await tester.tap(find.byKey(const Key('delete-texture')));
    await tester.pumpAndSettle();
    await tester.tap(find.text('Delete').last);
    await tester.pumpAndSettle();

    expect(find.text('Could not delete the texture. Retry.'), findsOneWidget);
    expect(selection.selected?.id, 'b');
  });

  testWidgets('library shows empty and loaded states and selects an item', (
    tester,
  ) async {
    final repo = FakeTextureRepository();
    repo.onList = () async => [];
    final selection = TextureSelectionController();
    addTearDown(selection.dispose);
    await tester.pumpWidget(
      MaterialApp(
        home: TextureLibraryScreen(repository: repo, selection: selection),
      ),
    );
    await tester.pumpAndSettle();
    expect(
      find.text('No textures yet. Capture 3–4 wallpaper photos to begin.'),
      findsOneWidget,
    );

    repo.onList = () async => [testItem('a'), testItem('b')];
    await tester.tap(find.byKey(const Key('reload-library')));
    await tester.pumpAndSettle();
    expect(find.byKey(const Key('library-item-a')), findsOneWidget);
    await tester.tap(find.byKey(const Key('library-item-b')));
    await tester.pump();
    expect(selection.selected?.id, 'b');
  });

  testWidgets('library error can retry successfully', (tester) async {
    final repo = FakeTextureRepository();
    var calls = 0;
    repo.onList = () async {
      calls++;
      if (calls == 1) throw ApiException(503, 'offline');
      return [testItem('a')];
    };
    await tester.pumpWidget(
      MaterialApp(
        home: TextureLibraryScreen(
          repository: repo,
          selection: TextureSelectionController(),
          imageBuilder: testTextureImage,
        ),
      ),
    );
    await tester.pumpAndSettle();
    expect(find.text('Could not load textures.'), findsOneWidget);

    await tester.tap(find.text('Retry'));
    await tester.pumpAndSettle();
    expect(find.byKey(const Key('library-item-a')), findsOneWidget);
    expect(calls, 2);
  });

  testWidgets('Home camera action opens texture capture', (tester) async {
    final api = ApiClient(
      baseUrl: 'http://test',
      client: MockClient(
        (_) async => http.Response(
          jsonEncode({'items': [], 'total': 0, 'limit': 24, 'offset': 0}),
          200,
        ),
      ),
    );
    await tester.pumpWidget(MaterialApp(home: HomeShell(api: api)));
    await tester.pumpAndSettle();

    await tester.tap(find.byKey(const Key('capture-texture')));
    await tester.pumpAndSettle();
    expect(find.byType(TextureCaptureScreen), findsOneWidget);
  });
}

Future<void> useTallSurface(WidgetTester tester) async {
  await tester.binding.setSurfaceSize(const Size(800, 1200));
  addTearDown(() => tester.binding.setSurfaceSize(null));
}

final Uint8List testPixel = Uint8List.fromList(
  base64Decode(
    'iVBORw0KGgoAAAANSUhEUgAAAAEAAAABCAYAAAAfFcSJAAAADUlEQVR42mNkYPhfDwAChwGA60e6kgAAAABJRU5ErkJggg==',
  ),
);

Widget testTextureImage(BuildContext context, TextureItem item) {
  return Image.memory(testPixel, key: Key('test-image-${item.id}'));
}

TextureItem testItem(String id) => TextureItem(
  id: id,
  width: 1024,
  height: 1024,
  tileUrl: '/api/v1/textures/$id/tile',
  createdAt: DateTime.utc(2026, 12, 5),
);

TextureBatch testBatch() => TextureBatch(
  items: [testItem('b'), testItem('a'), testItem('c')],
  recommendedId: 'b',
);

class FakeTextureRepository implements TextureRepository {
  Future<TextureBatch> Function(List<Uint8List> photos)? onCreate;
  Future<List<TextureItem>> Function()? onList;
  Future<void> Function(String id)? onDelete;
  int createCalls = 0;
  List<String> deleted = [];

  @override
  Future<TextureBatch> createTextures(List<Uint8List> photos) {
    createCalls++;
    if (onCreate != null) return onCreate!(photos);
    return Future.value(testBatch());
  }

  @override
  Future<List<TextureItem>> listTextures() {
    if (onList != null) return onList!();
    return Future.value([]);
  }

  @override
  Future<void> deleteTexture(String id) {
    deleted.add(id);
    if (onDelete != null) return onDelete!(id);
    return Future.value();
  }

  @override
  Uri resolveUri(String path) => Uri.parse(path);
}
