import 'dart:convert';

/// Domain models mirroring the Go backend's JSON shapes.

class ProductImage {
  ProductImage({required this.url, required this.altText});

  factory ProductImage.fromJson(Map<String, dynamic> json) => ProductImage(
        url: json['url'] as String,
        altText: json['alt_text'] as String? ?? '',
      );

  final String url;
  final String altText;
}

class Variant {
  Variant({
    required this.id,
    required this.name,
    required this.color,
    required this.priceCents,
    required this.inStock,
  });

  factory Variant.fromJson(Map<String, dynamic> json) => Variant(
        id: json['id'] as String,
        name: json['name'] as String,
        color: json['color'] as String,
        priceCents: (json['price_cents'] as num).toInt(),
        inStock: json['in_stock'] as bool? ?? false,
      );

  final String id;
  final String name;
  final String color;
  final int priceCents;
  final bool inStock;
}

class Product {
  Product({
    required this.id,
    required this.name,
    required this.kind,
    required this.material,
    required this.description,
    required this.images,
    required this.variants,
    required this.tileUrl,
  });

  factory Product.fromJson(Map<String, dynamic> json) => Product(
        id: json['id'] as String,
        name: json['name'] as String,
        kind: json['kind'] as String,
        material: json['material'] as String? ?? '',
        description: json['description'] as String? ?? '',
        images: (json['images'] as List<dynamic>? ?? [])
            .map((e) => ProductImage.fromJson(e as Map<String, dynamic>))
            .toList(),
        variants: (json['variants'] as List<dynamic>? ?? [])
            .map((e) => Variant.fromJson(e as Map<String, dynamic>))
            .toList(),
        tileUrl: json['tile_url'] as String? ?? '',
      );

  final String id;
  final String name;
  final String kind;
  final String material;
  final String description;
  final List<ProductImage> images;
  final List<Variant> variants;
  final String tileUrl;

  /// Cheapest variant price, in cents; 0 when there are none.
  int get priceCents =>
      variants.fold<int>(0, (min, v) => min == 0 ? v.priceCents : (v.priceCents < min ? v.priceCents : min));

  Variant? get firstVariant => variants.isEmpty ? null : variants.first;

  bool get isTexture => kind == 'texture';
}

class ProductPage {
  ProductPage({required this.items, required this.total, required this.limit});

  factory ProductPage.fromJson(Map<String, dynamic> json) => ProductPage(
        items: (json['items'] as List<dynamic>)
            .map((e) => Product.fromJson(e as Map<String, dynamic>))
            .toList(),
        total: (json['total'] as num).toInt(),
        limit: (json['limit'] as num).toInt(),
      );

  final List<Product> items;
  final int total;
  final int limit;
}

/// Formats cents as a dollar string, e.g. 179900 -> "$1,799".
String formatCents(int cents) {
  final dollars = cents ~/ 100;
  final buf = StringBuffer('\$');
  final s = dollars.toString();
  for (var i = 0; i < s.length; i++) {
    buf.write(s[i]);
    final remaining = s.length - i - 1;
    if (remaining > 0 && remaining % 3 == 0) buf.write(',');
  }
  return buf.toString();
}

/// Used by tests to build a canned [Product] quickly.
Map<String, dynamic> productJson({
  String id = 'p-1',
  String name = 'Test Product',
  String kind = 'decor',
  int priceCents = 4900,
  String color = '#F4F1EA',
  String tileUrl = '',
}) =>
    jsonDecode('''
      {
        "id": "$id",
        "slug": "test-product",
        "name": "$name",
        "kind": "$kind",
        "category_id": "cat-decor",
        "description": "A test product.",
        "material": "Ceramic",
        "images": [{"url": "https://example.test/a.jpg", "alt_text": "a"}],
        "variants": [{
          "id": "v-1", "product_id": "$id", "name": "White",
          "color": "$color", "sku": "TST-1", "price_cents": $priceCents,
          "in_stock": true
        }],
        "room_scene_ids": [],
        "tile_url": "$tileUrl"
      }
    ''') as Map<String, dynamic>;
