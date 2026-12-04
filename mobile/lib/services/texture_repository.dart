import 'dart:typed_data';

import '../models/texture_item.dart';

/// Boundary used by texture screens; ApiClient is the production implementation.
abstract class TextureRepository {
  Future<TextureBatch> createTextures(List<Uint8List> photos);
  Future<List<TextureItem>> listTextures();
  Future<void> deleteTexture(String id);
  Uri resolveUri(String path);
}
