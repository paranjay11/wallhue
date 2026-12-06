import 'package:flutter/material.dart';

import '../api/api_client.dart';
import '../models/product.dart';
import 'ar_spike_screen.dart';
import 'home_shell.dart';
import 'product_detail_sheet.dart';

/// The feed: search field, kind chips, and a two-column product grid.
class HomeScreen extends StatefulWidget {
  const HomeScreen({
    super.key,
    required this.api,
    required this.onCaptureTexture,
  });

  final ApiClient api;
  final VoidCallback onCaptureTexture;

  @override
  State<HomeScreen> createState() => _HomeScreenState();
}

class _HomeScreenState extends State<HomeScreen> {
  static const _chips = [
    (label: 'All', kind: null),
    (label: 'Furniture', kind: 'furniture'),
    (label: 'Decor', kind: 'decor'),
    (label: 'Textures', kind: 'texture'),
  ];

  String? _kind;
  String _query = '';
  late Future<ProductPage> _future;
  final _searchController = TextEditingController();

  @override
  void initState() {
    super.initState();
    _future = _load();
  }

  @override
  void dispose() {
    _searchController.dispose();
    super.dispose();
  }

  Future<ProductPage> _load() => widget.api.listProducts(
    kind: _kind,
    query: _query.isEmpty ? null : _query,
    limit: 24,
  );

  /// Kicks off a reload. The future is created outside setState because
  /// setState callbacks must not return a Future.
  void _reload() {
    final future = _load();
    setState(() {
      _future = future;
    });
  }

  @override
  Widget build(BuildContext context) {
    final scheme = Theme.of(context).colorScheme;
    return Scaffold(
      appBar: AppBar(
        title: const Text(
          'WallHue',
          style: TextStyle(fontWeight: FontWeight.w800, letterSpacing: -0.3),
        ),
        centerTitle: false,
        actions: [
          // EP-13 risk spike entry — temporary, removed when the spike passes.
          IconButton(
            key: const Key('ar-spike'),
            onPressed: () => Navigator.of(context).push(
              MaterialPageRoute<void>(builder: (_) => const ArSpikeScreen()),
            ),
            icon: const Icon(Icons.view_in_ar_outlined),
            tooltip: 'AR spike',
          ),
          IconButton(
            key: const Key('capture-texture'),
            onPressed: widget.onCaptureTexture,
            icon: const Icon(Icons.add_a_photo_outlined),
            tooltip: 'Add wallpaper texture',
          ),
        ],
      ),
      body: Column(
        children: [
          Padding(
            padding: const EdgeInsets.fromLTRB(12, 8, 12, 0),
            child: TextField(
              key: const Key('search-field'),
              controller: _searchController,
              textInputAction: TextInputAction.search,
              onSubmitted: (value) {
                _query = value;
                _reload();
              },
              decoration: InputDecoration(
                hintText: 'Search designs, materials, colors',
                prefixIcon: const Icon(Icons.search),
                isDense: true,
                filled: true,
                fillColor: scheme.surfaceContainerHighest.withValues(
                  alpha: 0.4,
                ),
                border: OutlineInputBorder(
                  borderRadius: BorderRadius.circular(12),
                  borderSide: BorderSide.none,
                ),
                suffixIcon: _query.isEmpty
                    ? null
                    : IconButton(
                        icon: const Icon(Icons.close),
                        onPressed: () {
                          _searchController.clear();
                          _query = '';
                          _reload();
                        },
                      ),
              ),
            ),
          ),
          SizedBox(
            height: 48,
            child: ListView(
              scrollDirection: Axis.horizontal,
              padding: const EdgeInsets.symmetric(horizontal: 12, vertical: 8),
              children: [
                for (final (i, chip) in _chips.indexed)
                  Padding(
                    padding: EdgeInsets.only(
                      right: i == _chips.length - 1 ? 0 : 8,
                    ),
                    child: ChoiceChip(
                      key: Key('chip-${chip.label}'),
                      label: Text(chip.label),
                      selected: _kind == chip.kind,
                      onSelected: (_) {
                        setState(() => _kind = chip.kind);
                        _reload();
                      },
                    ),
                  ),
              ],
            ),
          ),
          Expanded(
            child: RefreshIndicator(
              onRefresh: () async => _reload(),
              child: FutureBuilder<ProductPage>(
                future: _future,
                builder: (context, snapshot) {
                  if (snapshot.connectionState != ConnectionState.done) {
                    return const Center(child: CircularProgressIndicator());
                  }
                  if (snapshot.hasError) {
                    return ListView(
                      children: [
                        const SizedBox(height: 120),
                        Icon(
                          Icons.cloud_off,
                          size: 48,
                          color: Theme.of(context).colorScheme.outline,
                        ),
                        const SizedBox(height: 12),
                        Center(
                          child: Text(
                            'Could not reach the backend.',
                            style: TextStyle(
                              color: Theme.of(context).colorScheme.outline,
                            ),
                          ),
                        ),
                        const SizedBox(height: 8),
                        Center(
                          child: Text(
                            _errorHint(snapshot.error),
                            textAlign: TextAlign.center,
                            style: const TextStyle(
                              fontSize: 12,
                              color: Colors.grey,
                            ),
                          ),
                        ),
                        const SizedBox(height: 16),
                        Center(
                          child: FilledButton(
                            onPressed: _reload,
                            child: const Text('Retry'),
                          ),
                        ),
                      ],
                    );
                  }
                  final page = snapshot.data!;
                  if (page.items.isEmpty) {
                    return ListView(
                      children: [
                        const SizedBox(height: 120),
                        Icon(
                          Icons.search_off,
                          size: 48,
                          color: Theme.of(context).colorScheme.outline,
                        ),
                        const SizedBox(height: 12),
                        const Center(
                          child: Text('No designs match. Try another search.'),
                        ),
                      ],
                    );
                  }
                  return GridView.builder(
                    padding: const EdgeInsets.all(12),
                    gridDelegate:
                        const SliverGridDelegateWithFixedCrossAxisCount(
                          crossAxisCount: 2,
                          mainAxisSpacing: 10,
                          crossAxisSpacing: 10,
                          childAspectRatio: 0.78,
                        ),
                    itemCount: page.items.length,
                    itemBuilder: (context, i) => ProductTile(
                      product: page.items[i],
                      onTap: () =>
                          showProductDetailSheet(context, page.items[i]),
                    ),
                  );
                },
              ),
            ),
          ),
        ],
      ),
    );
  }

  String _errorHint(Object? error) {
    if (error is ApiException) {
      return 'The server answered ${error.statusCode}. Is the Go server running?';
    }
    return 'Start it with: go run ./cmd/server  (from the backend folder)';
  }
}
