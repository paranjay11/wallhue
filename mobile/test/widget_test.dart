import 'dart:convert';

import 'package:flutter/material.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:http/http.dart' as http;
import 'package:http/testing.dart';
import 'package:wallhue/api/api_client.dart';
import 'package:wallhue/screens/home_shell.dart';

void main() {
  ApiClient seededClient() => ApiClient(
        baseUrl: 'http://test',
        client: MockClient((request) async {
          final items = List.generate(
            10,
            (i) => {
              'id': 'p-$i',
              'name': 'Product $i',
              'kind': i % 3 == 0 ? 'texture' : 'decor',
              'price_cents': 4900 + i * 100,
              'variants': [
                {
                  'id': 'v-$i',
                  'name': 'White',
                  'color': '#F4F1EA',
                  'price_cents': 4900 + i * 100,
                  'in_stock': true,
                }
              ],
              'images': [],
            },
          );
          return http.Response(
            jsonEncode({'items': items, 'total': 10, 'limit': 24, 'offset': 0}),
            200,
          );
        }),
      );

  testWidgets('shell renders the three tabs and the feed', (tester) async {
    await tester.pumpWidget(MaterialApp(home: HomeShell(api: seededClient())));

    // Tabs are present.
    expect(find.text('Home'), findsOneWidget);
    expect(find.text('Saved'), findsOneWidget);
    expect(find.text('Cart'), findsOneWidget);

    // The feed loads the 10 seeded products. The grid builds lazily,
    // so the last item is verified after scrolling to it. The chip row is
    // its own horizontal scroller, so the grid's scroller is named.
    await tester.pumpAndSettle();
    expect(find.text('Product 0'), findsOneWidget);
    await tester.scrollUntilVisible(
      find.text('Product 9'),
      200,
      scrollable: find.byType(Scrollable).last,
    );
    expect(find.text('Product 9'), findsOneWidget);
  });

  testWidgets('Saved and Cart show their placeholder states', (tester) async {
    await tester.pumpWidget(MaterialApp(home: HomeShell(api: seededClient())));
    await tester.pumpAndSettle();

    await tester.tap(find.text('Saved'));
    await tester.pumpAndSettle();
    expect(find.text('Nothing saved yet. Tap Save on a design to keep it here.'), findsOneWidget);

    await tester.tap(find.text('Cart'));
    await tester.pumpAndSettle();
    expect(find.text('Your cart is empty.'), findsOneWidget);
  });
}
