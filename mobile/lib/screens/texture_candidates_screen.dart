import 'package:flutter/material.dart';

import '../models/texture_item.dart';
import '../services/texture_repository.dart';
import '../services/texture_selection_controller.dart';
import '../widgets/repeated_texture.dart';
import 'texture_library_screen.dart';

class TextureCandidatesScreen extends StatefulWidget {
  const TextureCandidatesScreen({
    super.key,
    required this.repository,
    required this.selection,
    required this.batch,
    this.imageBuilder,
  });

  final TextureRepository repository;
  final TextureSelectionController selection;
  final TextureBatch batch;
  final TextureImageBuilder? imageBuilder;

  @override
  State<TextureCandidatesScreen> createState() =>
      _TextureCandidatesScreenState();
}

class _TextureCandidatesScreenState extends State<TextureCandidatesScreen> {
  late List<TextureItem> _items;
  late String _selectedId;
  bool _deleting = false;

  @override
  void initState() {
    super.initState();
    _items = List.of(widget.batch.items);
    _selectedId = widget.batch.recommendedId;
  }

  TextureItem? get _selected {
    for (final item in _items) {
      if (item.id == _selectedId) return item;
    }
    return _items.isEmpty ? null : _items.first;
  }

  void _use() {
    final item = _selected;
    if (item == null) return;
    widget.selection.select(item);
    ScaffoldMessenger.of(context).showSnackBar(
      const SnackBar(content: Text('Texture selected for the wall preview.')),
    );
  }

  Future<void> _delete() async {
    final item = _selected;
    if (item == null || _deleting) return;
    final confirmed = await showDialog<bool>(
      context: context,
      builder: (context) => AlertDialog(
        title: const Text('Delete this texture?'),
        content: const Text(
          'This removes the generated PNG from the Windows library.',
        ),
        actions: [
          TextButton(
            onPressed: () => Navigator.pop(context, false),
            child: const Text('Cancel'),
          ),
          FilledButton(
            onPressed: () => Navigator.pop(context, true),
            child: const Text('Delete'),
          ),
        ],
      ),
    );
    if (confirmed != true || !mounted) return;
    setState(() => _deleting = true);
    try {
      await widget.repository.deleteTexture(item.id);
      if (!mounted) return;
      setState(() {
        _items.removeWhere((candidate) => candidate.id == item.id);
        _selectedId = _items.isEmpty ? '' : _items.first.id;
        _deleting = false;
      });
      if (widget.selection.selected?.id == item.id) widget.selection.clear();
    } catch (_) {
      if (!mounted) return;
      setState(() => _deleting = false);
      ScaffoldMessenger.of(context)
        ..hideCurrentSnackBar()
        ..showSnackBar(
          const SnackBar(content: Text('Could not delete the texture. Retry.')),
        );
    }
  }

  @override
  Widget build(BuildContext context) {
    final selected = _selected;
    return Scaffold(
      appBar: AppBar(
        title: const Text('Choose a seamless texture'),
        actions: [
          IconButton(
            onPressed: () => Navigator.of(context).push(
              MaterialPageRoute<void>(
                builder: (_) => TextureLibraryScreen(
                  repository: widget.repository,
                  selection: widget.selection,
                ),
              ),
            ),
            icon: const Icon(Icons.grid_view_outlined),
            tooltip: 'Texture library',
          ),
        ],
      ),
      body: selected == null
          ? const Center(
              child: Text(
                'No candidates left. Go back and capture more photos.',
              ),
            )
          : ListView(
              padding: const EdgeInsets.all(16),
              children: [
                Wrap(
                  spacing: 8,
                  children: [
                    for (var i = 0; i < _items.length; i++)
                      ChoiceChip(
                        key: Key('candidate-${_items[i].id}'),
                        selected: _items[i].id == selected.id,
                        onSelected: _deleting
                            ? null
                            : (_) => setState(() => _selectedId = _items[i].id),
                        label: Text(
                          _items[i].id == widget.batch.recommendedId
                              ? 'Candidate ${i + 1} · Recommended'
                              : 'Candidate ${i + 1}',
                        ),
                      ),
                  ],
                ),
                const SizedBox(height: 16),
                ClipRRect(
                  borderRadius: BorderRadius.circular(16),
                  child: SizedBox(
                    height: 360,
                    child: RepeatedTexture(
                      item: selected,
                      repository: widget.repository,
                      imageBuilder: widget.imageBuilder,
                    ),
                  ),
                ),
                const SizedBox(height: 12),
                const Text(
                  'Preview the repeated pattern for visible seams, glare, blur, and unwanted symmetry.',
                ),
                const SizedBox(height: 20),
                FilledButton.icon(
                  key: const Key('use-texture'),
                  onPressed: _deleting ? null : _use,
                  icon: const Icon(Icons.check),
                  label: const Text('Use this texture'),
                ),
                const SizedBox(height: 8),
                OutlinedButton.icon(
                  key: const Key('delete-texture'),
                  onPressed: _deleting ? null : _delete,
                  icon: const Icon(Icons.delete_outline),
                  label: Text(_deleting ? 'Deleting…' : 'Delete candidate'),
                ),
              ],
            ),
    );
  }
}
