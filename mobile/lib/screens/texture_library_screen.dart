import 'package:flutter/material.dart';

import '../models/texture_item.dart';
import '../services/texture_repository.dart';
import '../services/texture_selection_controller.dart';
import '../widgets/repeated_texture.dart';

class TextureLibraryScreen extends StatefulWidget {
  const TextureLibraryScreen({
    super.key,
    required this.repository,
    required this.selection,
    this.imageBuilder,
  });

  final TextureRepository repository;
  final TextureSelectionController selection;
  final TextureImageBuilder? imageBuilder;

  @override
  State<TextureLibraryScreen> createState() => _TextureLibraryScreenState();
}

class _TextureLibraryScreenState extends State<TextureLibraryScreen> {
  late Future<List<TextureItem>> _future;

  @override
  void initState() {
    super.initState();
    _future = widget.repository.listTextures();
  }

  void _reload() {
    final future = widget.repository.listTextures();
    setState(() {
      _future = future;
    });
  }

  void _select(TextureItem item) {
    widget.selection.select(item);
    ScaffoldMessenger.of(context).showSnackBar(
      const SnackBar(content: Text('Texture selected for the wall preview.')),
    );
  }

  @override
  Widget build(BuildContext context) {
    return Scaffold(
      appBar: AppBar(
        title: const Text('Texture library'),
        actions: [
          IconButton(
            key: const Key('reload-library'),
            onPressed: _reload,
            icon: const Icon(Icons.refresh),
            tooltip: 'Reload textures',
          ),
        ],
      ),
      body: RefreshIndicator(
        onRefresh: () async => _reload(),
        child: FutureBuilder<List<TextureItem>>(
          future: _future,
          builder: (context, snapshot) {
            if (snapshot.connectionState != ConnectionState.done) {
              return const Center(child: CircularProgressIndicator());
            }
            if (snapshot.hasError) {
              return ListView(
                padding: const EdgeInsets.all(24),
                children: [
                  const SizedBox(height: 120),
                  const Icon(Icons.cloud_off, size: 48),
                  const SizedBox(height: 12),
                  const Center(child: Text('Could not load textures.')),
                  const SizedBox(height: 12),
                  Center(
                    child: FilledButton(
                      onPressed: _reload,
                      child: const Text('Retry'),
                    ),
                  ),
                ],
              );
            }
            final items = snapshot.data!;
            if (items.isEmpty) {
              return ListView(
                children: const [
                  SizedBox(height: 160),
                  Center(child: Icon(Icons.grid_view_outlined, size: 48)),
                  SizedBox(height: 12),
                  Center(
                    child: Text(
                      'No textures yet. Capture 3–4 wallpaper photos to begin.',
                    ),
                  ),
                ],
              );
            }
            return GridView.builder(
              padding: const EdgeInsets.all(12),
              gridDelegate: const SliverGridDelegateWithFixedCrossAxisCount(
                crossAxisCount: 2,
                mainAxisSpacing: 10,
                crossAxisSpacing: 10,
              ),
              itemCount: items.length,
              itemBuilder: (context, index) {
                final item = items[index];
                return Card(
                  clipBehavior: Clip.antiAlias,
                  child: InkWell(
                    key: Key('library-item-${item.id}'),
                    onTap: () => _select(item),
                    child: RepeatedTexture(
                      item: item,
                      repository: widget.repository,
                      imageBuilder: widget.imageBuilder,
                    ),
                  ),
                );
              },
            );
          },
        ),
      ),
    );
  }
}
