import 'package:flutter_test/flutter_test.dart';
import 'package:wallhue/models/texture_item.dart';
import 'package:wallhue/services/texture_selection_controller.dart';

void main() {
  test('selection controller selects, notifies, and clears', () {
    final controller = TextureSelectionController();
    var notifications = 0;
    controller.addListener(() => notifications++);
    final item = TextureItem(
      id: 'a',
      width: 1024,
      height: 1024,
      tileUrl: '/api/v1/textures/a/tile',
      createdAt: DateTime.utc(2026, 12, 5),
    );

    expect(controller.selected, isNull);
    controller.select(item);
    expect(controller.selected, same(item));
    expect(notifications, 1);
    controller.clear();
    expect(controller.selected, isNull);
    expect(notifications, 2);
  });
}
