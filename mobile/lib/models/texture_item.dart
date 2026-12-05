class TextureItem {
  const TextureItem({
    required this.id,
    required this.width,
    required this.height,
    required this.tileUrl,
    required this.createdAt,
  });

  factory TextureItem.fromJson(Map<String, dynamic> json) => TextureItem(
    id: json['id'] as String,
    width: (json['width'] as num).toInt(),
    height: (json['height'] as num).toInt(),
    tileUrl: json['tile_url'] as String,
    createdAt: DateTime.parse(json['created_at'] as String).toUtc(),
  );

  final String id;
  final int width;
  final int height;
  final String tileUrl;
  final DateTime createdAt;
}

class TextureBatch {
  const TextureBatch({required this.items, required this.recommendedId});

  factory TextureBatch.fromJson(Map<String, dynamic> json) => TextureBatch(
    items: (json['items'] as List<dynamic>)
        .map((item) => TextureItem.fromJson(item as Map<String, dynamic>))
        .toList(),
    recommendedId: json['recommended_id'] as String,
  );

  final List<TextureItem> items;
  final String recommendedId;
}
