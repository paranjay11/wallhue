import 'package:arcore_flutter_plus/arcore_flutter_plus.dart';
import 'package:flutter/material.dart';
import 'package:flutter/services.dart';

/// EP-13 risk spike: prove that a textured quad can be anchored to a real
/// vertical wall through the live camera on a physical phone.
///
/// This is deliberately a throwaway screen. It uses a bundled sample texture
/// so the spike tests AR alone, independent of the capture pipeline. Success
/// is judged on the device: the texture must appear where the user taps on a
/// wall and stay anchored while the phone moves.
class ArSpikeScreen extends StatefulWidget {
  const ArSpikeScreen({super.key});

  @override
  State<ArSpikeScreen> createState() => _ArSpikeScreenState();
}

class _ArSpikeScreenState extends State<ArSpikeScreen> {
  ArCoreController? _controller;
  Uint8List? _textureBytes;
  String? _nodeName;
  String _status = 'Starting AR session…';
  bool? _arcoreAvailable;

  @override
  void initState() {
    super.initState();
    _loadTexture();
    _checkArCore();
  }

  Future<void> _loadTexture() async {
    final data = await rootBundle.load('assets/spike/sample_wall_texture.png');
    if (mounted) {
      setState(() => _textureBytes = data.buffer.asUint8List());
    }
  }

  Future<void> _checkArCore() async {
    try {
      final available = await ArCoreController.checkArCoreAvailability();
      final installed = await ArCoreController.checkIsArCoreInstalled();
      if (!mounted) return;
      setState(
        () => _arcoreAvailable = (available == true) && (installed == true),
      );
    } on PlatformException {
      if (mounted) setState(() => _arcoreAvailable = false);
    }
  }

  void _onArCoreViewCreated(ArCoreController controller) {
    _controller = controller;
    controller.onPlaneDetected = _onPlaneDetected;
    controller.onPlaneTap = _onPlaneTap;
    controller.onError = (error) {
      if (mounted) setState(() => _status = 'AR error: $error');
    };
    setState(() => _status = 'Point the phone at a wall, then tap the wall.');
  }

  void _onPlaneDetected(ArCorePlane plane) {
    if (!mounted) return;
    if (plane.type == ArCorePlaneType.VERTICAL) {
      setState(
        () => _status = 'Vertical wall found — tap it to place the texture.',
      );
    }
  }

  Future<void> _onPlaneTap(List<ArCoreHitTestResult> hits) async {
    if (hits.isEmpty || _textureBytes == null) return;
    final hit = hits.first;

    // Move the quad on a new tap: remove the previous anchored node first.
    if (_nodeName != null) {
      await _controller?.removeNode(nodeName: _nodeName);
      _nodeName = null;
    }

    final node = ArCoreNode(
      name: 'spike-wall-quad',
      shape: ArCoreQuad(
        width: 1.0,
        height: 1.0,
        materials: [
          ArCoreMaterial(
            textureBytes: _textureBytes,
            metallic: 0,
            roughness: 1,
          ),
        ],
      ),
      position: hit.pose.translation,
      rotation: hit.pose.rotation,
    );
    _nodeName = node.name;
    await _controller?.addArCoreNodeWithAnchor(node);
    if (mounted) {
      setState(
        () => _status =
            'Texture placed. Move the phone: it should stay anchored to the wall. Tap elsewhere to move it.',
      );
    }
  }

  @override
  void dispose() {
    _controller?.dispose();
    super.dispose();
  }

  @override
  Widget build(BuildContext context) {
    return Scaffold(
      appBar: AppBar(title: const Text('AR spike — wall texture')),
      body: _arcoreAvailable == false
          ? const Center(child: Text('ARCore is not available on this device.'))
          : Stack(
              children: [
                ArCoreView(
                  onArCoreViewCreated: _onArCoreViewCreated,
                  enableTapRecognizer: true,
                  enablePlaneRenderer: true,
                ),
                Positioned(
                  left: 16,
                  right: 16,
                  bottom: 24,
                  child: Card(
                    color: Colors.black87,
                    child: Padding(
                      padding: const EdgeInsets.all(12),
                      child: Text(
                        _status,
                        style: const TextStyle(color: Colors.white),
                      ),
                    ),
                  ),
                ),
              ],
            ),
    );
  }
}
