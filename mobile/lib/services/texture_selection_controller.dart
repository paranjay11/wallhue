import 'package:flutter/foundation.dart';

import '../models/texture_item.dart';

/// Holds the texture chosen for the next preview/AR session. No AR package is
/// needed by this controller, which keeps EP-12 independent of Android.
class TextureSelectionController extends ChangeNotifier {
  TextureItem? _selected;

  TextureItem? get selected => _selected;

  void select(TextureItem item) {
    _selected = item;
    notifyListeners();
  }

  void clear() {
    _selected = null;
    notifyListeners();
  }
}
