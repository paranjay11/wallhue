import 'dart:async';
import 'dart:typed_data';

import 'package:flutter/material.dart';
import 'package:image_picker/image_picker.dart';

import '../services/texture_repository.dart';
import '../services/texture_selection_controller.dart';
import 'texture_candidates_screen.dart';
import 'texture_library_screen.dart';

typedef PhotoPicker = Future<List<Uint8List>> Function();

Future<List<Uint8List>> pickWallpaperPhotos() async {
  final files = await ImagePicker().pickMultiImage();
  return Future.wait(files.map((file) => file.readAsBytes()));
}

class TextureCaptureScreen extends StatefulWidget {
  const TextureCaptureScreen({
    super.key,
    required this.repository,
    required this.selection,
    this.picker = pickWallpaperPhotos,
  });

  final TextureRepository repository;
  final TextureSelectionController selection;
  final PhotoPicker picker;

  @override
  State<TextureCaptureScreen> createState() => _TextureCaptureScreenState();
}

class _TextureCaptureScreenState extends State<TextureCaptureScreen> {
  List<Uint8List> _photos = [];
  bool _uploading = false;
  String? _error;

  Future<void> _choose() async {
    try {
      final photos = await widget.picker();
      if (!mounted) return;
      setState(() {
        _error = photos.length == 3 || photos.length == 4
            ? null
            : 'Choose 3 or 4 photos.';
        if (_error == null) _photos = photos;
      });
    } catch (_) {
      if (!mounted) return;
      setState(
        () => _error = 'Could not read those photos. Try another selection.',
      );
    }
  }

  Future<void> _upload() async {
    if (_photos.length != 3 && _photos.length != 4 || _uploading) return;
    setState(() {
      _uploading = true;
      _error = null;
    });
    try {
      final batch = await widget.repository.createTextures(_photos);
      if (!mounted) return;
      setState(() => _uploading = false);
      await Navigator.of(context).push(
        MaterialPageRoute<void>(
          builder: (_) => TextureCandidatesScreen(
            repository: widget.repository,
            selection: widget.selection,
            batch: batch,
          ),
        ),
      );
    } on TimeoutException {
      if (!mounted) return;
      setState(() {
        _uploading = false;
        _error =
            'Texture generation timed out. Check the Wi-Fi connection and retry.';
      });
    } catch (_) {
      if (!mounted) return;
      setState(() {
        _uploading = false;
        _error = 'Could not generate textures. Check the photos and retry.';
      });
    }
  }

  void _openLibrary() {
    Navigator.of(context).push(
      MaterialPageRoute<void>(
        builder: (_) => TextureLibraryScreen(
          repository: widget.repository,
          selection: widget.selection,
        ),
      ),
    );
  }

  @override
  Widget build(BuildContext context) {
    return Scaffold(
      appBar: AppBar(
        title: const Text('Add wallpaper texture'),
        actions: [
          IconButton(
            key: const Key('texture-library'),
            onPressed: _openLibrary,
            icon: const Icon(Icons.grid_view_outlined),
            tooltip: 'Texture library',
          ),
        ],
      ),
      body: ListView(
        padding: const EdgeInsets.all(16),
        children: [
          Text(
            'Choose 3–4 clear wallpaper photos. Avoid glare and keep the camera square to the pattern.',
            style: Theme.of(context).textTheme.bodyLarge,
          ),
          const SizedBox(height: 16),
          OutlinedButton.icon(
            key: const Key('choose-photos'),
            onPressed: _uploading ? null : _choose,
            icon: const Icon(Icons.photo_library_outlined),
            label: const Text('Choose photos'),
          ),
          if (_photos.isNotEmpty) ...[
            const SizedBox(height: 16),
            Text(
              '${_photos.length} photos selected',
              style: Theme.of(context).textTheme.titleMedium,
            ),
            const SizedBox(height: 8),
            GridView.builder(
              shrinkWrap: true,
              physics: const NeverScrollableScrollPhysics(),
              gridDelegate: const SliverGridDelegateWithFixedCrossAxisCount(
                crossAxisCount: 4,
                crossAxisSpacing: 8,
              ),
              itemCount: _photos.length,
              itemBuilder: (context, index) => ClipRRect(
                borderRadius: BorderRadius.circular(8),
                child: Image.memory(
                  _photos[index],
                  fit: BoxFit.cover,
                  errorBuilder: (context, error, stackTrace) =>
                      const ColoredBox(
                        color: Colors.black12,
                        child: Icon(Icons.image_outlined),
                      ),
                ),
              ),
            ),
          ],
          if (_error != null) ...[
            const SizedBox(height: 16),
            Text(
              _error!,
              style: TextStyle(color: Theme.of(context).colorScheme.error),
            ),
          ],
          const SizedBox(height: 20),
          if (_uploading)
            const Center(
              child: CircularProgressIndicator(key: Key('upload-progress')),
            )
          else
            FilledButton.icon(
              key: const Key('upload-photos'),
              onPressed: _photos.length == 3 || _photos.length == 4
                  ? _upload
                  : null,
              icon: const Icon(Icons.auto_awesome_outlined),
              label: const Text('Generate seamless textures'),
            ),
        ],
      ),
    );
  }
}
