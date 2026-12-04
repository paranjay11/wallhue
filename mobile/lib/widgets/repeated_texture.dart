import 'package:flutter/material.dart';

import '../models/texture_item.dart';
import '../services/texture_repository.dart';

typedef TextureImageBuilder =
    Widget Function(BuildContext context, TextureItem item);

/// Displays the generated tile at one quarter natural size and repeats it so
/// seams and obvious pattern repetition are visible before AR placement.
class RepeatedTexture extends StatelessWidget {
  const RepeatedTexture({
    super.key,
    required this.item,
    required this.repository,
    this.imageBuilder,
  });

  final TextureItem item;
  final TextureRepository repository;
  final TextureImageBuilder? imageBuilder;

  @override
  Widget build(BuildContext context) {
    final builder = imageBuilder;
    return SizedBox.expand(
      key: Key('repeated-preview-${item.id}'),
      child: builder != null
          ? builder(context, item)
          : Image.network(
              repository.resolveUri(item.tileUrl).toString(),
              fit: BoxFit.none,
              repeat: ImageRepeat.repeat,
              scale: 4,
              filterQuality: FilterQuality.high,
              errorBuilder: (context, error, stackTrace) => const Center(
                child: Icon(Icons.broken_image_outlined, size: 40),
              ),
            ),
    );
  }
}
