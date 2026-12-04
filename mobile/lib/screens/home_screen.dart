import 'package:flutter/material.dart';

import '../api/api_client.dart';
import '../models/product.dart';
import 'home_shell.dart';

/// The feed: a two-column grid of all products, refreshed on pull.
class HomeScreen extends StatefulWidget {
  const HomeScreen({super.key, required this.api});

  final ApiClient api;

  @override
  State<HomeScreen> createState() => _HomeScreenState();
}

class _HomeScreenState extends State<HomeScreen> {
  late Future<ProductPage> _future;

  @override
  void initState() {
    super.initState();
    _future = widget.api.listProducts(limit: 24);
  }

  void _reload() {
    setState(() => _future = widget.api.listProducts(limit: 24));
  }

  @override
  Widget build(BuildContext context) {
    return Scaffold(
      appBar: AppBar(
        title: const Text('WallHue', style: TextStyle(fontWeight: FontWeight.w800, letterSpacing: -0.3)),
        centerTitle: false,
      ),
      body: RefreshIndicator(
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
                  Icon(Icons.cloud_off, size: 48, color: Theme.of(context).colorScheme.outline),
                  const SizedBox(height: 12),
                  Center(child: Text('Could not reach the backend.', style: TextStyle(color: Theme.of(context).colorScheme.outline))),
                  const SizedBox(height: 8),
                  Center(child: Text(_errorHint(snapshot.error), textAlign: TextAlign.center, style: const TextStyle(fontSize: 12, color: Colors.grey))),
                  const SizedBox(height: 16),
                  Center(child: FilledButton(onPressed: _reload, child: const Text('Retry'))),
                ],
              );
            }
            final page = snapshot.data!;
            return GridView.builder(
              padding: const EdgeInsets.all(12),
              gridDelegate: const SliverGridDelegateWithFixedCrossAxisCount(crossAxisCount: 2, mainAxisSpacing: 10, crossAxisSpacing: 10, childAspectRatio: 0.78),
              itemCount: page.items.length,
              itemBuilder: (context, i) => ProductTile(product: page.items[i]),
            );
          },
        ),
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
