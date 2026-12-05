import 'package:flutter/material.dart';

import '../api/api_client.dart';
import '../models/product.dart';
import '../services/texture_selection_controller.dart';
import '../ui/colors.dart';
import 'home_screen.dart';
import 'texture_capture_screen.dart';

/// The Feed-first shell: three tabs (Home, Saved, Cart) per the design spec.
/// Saved and Cart are placeholders until their epics; Home shows the feed.
class HomeShell extends StatefulWidget {
  const HomeShell({super.key, required this.api});

  final ApiClient api;

  @override
  State<HomeShell> createState() => _HomeShellState();
}

class _HomeShellState extends State<HomeShell> {
  int _tab = 0;
  final _textureSelection = TextureSelectionController();

  @override
  void dispose() {
    _textureSelection.dispose();
    super.dispose();
  }

  void _openTextureCapture() {
    Navigator.of(context).push(
      MaterialPageRoute<void>(
        builder: (_) => TextureCaptureScreen(
          repository: widget.api,
          selection: _textureSelection,
        ),
      ),
    );
  }

  @override
  Widget build(BuildContext context) {
    return Scaffold(
      body: IndexedStack(
        index: _tab,
        children: [
          HomeScreen(api: widget.api, onCaptureTexture: _openTextureCapture),
          const _Placeholder(
            icon: Icons.bookmark_border_outlined,
            title: 'Saved',
            message: 'Nothing saved yet. Tap Save on a design to keep it here.',
          ),
          const _Placeholder(
            icon: Icons.shopping_cart_outlined,
            title: 'Cart',
            message: 'Your cart is empty.',
          ),
        ],
      ),
      bottomNavigationBar: NavigationBar(
        selectedIndex: _tab,
        onDestinationSelected: (i) => setState(() => _tab = i),
        destinations: const [
          NavigationDestination(
            icon: Icon(Icons.home_outlined),
            selectedIcon: Icon(Icons.home),
            label: 'Home',
          ),
          NavigationDestination(
            icon: Icon(Icons.bookmark_border_outlined),
            selectedIcon: Icon(Icons.bookmark),
            label: 'Saved',
          ),
          NavigationDestination(
            icon: Icon(Icons.shopping_cart_outlined),
            selectedIcon: Icon(Icons.shopping_cart),
            label: 'Cart',
          ),
        ],
      ),
    );
  }
}

/// Card tile for one product: variant color swatch, name, price.
/// The seed image URLs are placeholders, so the swatch carries the visual
/// until real photography exists.
class ProductTile extends StatelessWidget {
  const ProductTile({super.key, required this.product, this.onTap});

  final Product product;
  final VoidCallback? onTap;

  @override
  Widget build(BuildContext context) {
    final variant = product.firstVariant;
    final swatch = variant == null ? Colors.grey : parseHexColor(variant.color);
    return Card(
      clipBehavior: Clip.antiAlias,
      child: InkWell(
        onTap: onTap,
        child: Column(
          crossAxisAlignment: CrossAxisAlignment.stretch,
          children: [
            Expanded(
              child: Container(
                color: swatch,
                child: Center(
                  child: Text(
                    product.kind,
                    style: TextStyle(
                      color: contrastOn(swatch),
                      fontSize: 12,
                      fontWeight: FontWeight.w600,
                      letterSpacing: 0.5,
                    ),
                  ),
                ),
              ),
            ),
            Padding(
              padding: const EdgeInsets.all(10),
              child: Column(
                crossAxisAlignment: CrossAxisAlignment.start,
                children: [
                  Text(
                    product.name,
                    maxLines: 2,
                    overflow: TextOverflow.ellipsis,
                    style: const TextStyle(
                      fontWeight: FontWeight.w600,
                      fontSize: 13,
                    ),
                  ),
                  const SizedBox(height: 2),
                  Text(
                    formatCents(product.priceCents),
                    style: TextStyle(
                      color: Theme.of(context).colorScheme.primary,
                      fontWeight: FontWeight.w700,
                      fontSize: 13,
                    ),
                  ),
                ],
              ),
            ),
          ],
        ),
      ),
    );
  }
}

class _Placeholder extends StatelessWidget {
  const _Placeholder({
    required this.icon,
    required this.title,
    required this.message,
  });

  final IconData icon;
  final String title;
  final String message;

  @override
  Widget build(BuildContext context) {
    return Center(
      child: Column(
        mainAxisSize: MainAxisSize.min,
        children: [
          Icon(icon, size: 48, color: Theme.of(context).colorScheme.outline),
          const SizedBox(height: 12),
          Text(title, style: Theme.of(context).textTheme.titleMedium),
          const SizedBox(height: 4),
          Padding(
            padding: const EdgeInsets.symmetric(horizontal: 32),
            child: Text(
              message,
              textAlign: TextAlign.center,
              style: TextStyle(color: Theme.of(context).colorScheme.outline),
            ),
          ),
        ],
      ),
    );
  }
}
