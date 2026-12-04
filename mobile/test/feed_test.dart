import 'dart:convert';

import 'package:flutter/material.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:http/http.dart' as http;
import 'package:http/testing.dart';
import 'package:wallhue/api/api_client.dart';
import 'package:wallhue/screens/home_shell.dart';

/// A mock backend that answers based on the query parameters the app sends,
/// so the tests exercise the real filtering flow end to end.
http.Client filteringClient({
  Map<String, dynamic> Function(Map<String, String>) respond = _defaultRespond,
}) => MockClient(
  (request) async =>
      http.Response(jsonEncode(respond(request.url.queryParameters)), 200),
);

Map<String, dynamic> _defaultRespond(Map<String, String> params) {
  if (params['q'] == 'plaster') {
    return {
      'items': [
        {
          'id': 'p-plaster',
          'name': 'Silk Plaster',
          'kind': 'texture',
          'variants': [
            {
              'id': 'v-silk',
              'name': 'Pearl Grey',
              'color': '#CFCBC4',
              'price_cents': 14900,
              'in_stock': true,
            },
          ],
          'images': [],
        },
      ],
      'total': 1,
      'limit': 24,
      'offset': 0,
    };
  }
  if (params['kind'] == 'texture') {
    return {
      'items': [
        {
          'id': 'p-limewash',
          'name': 'Limewash Paint',
          'kind': 'texture',
          'variants': [
            {
              'id': 'v-lime',
              'name': 'Linen Veil',
              'color': '#EFE6D8',
              'price_cents': 8900,
              'in_stock': true,
            },
          ],
          'images': [],
        },
      ],
      'total': 1,
      'limit': 24,
      'offset': 0,
    };
  }
  return {
    'items': [
      {
        'id': 'p-sofa',
        'name': 'Avalon Sofa',
        'kind': 'furniture',
        'material': 'Linen',
        'description': 'A deep-seated three-seat sofa.',
        'variants': [
          {
            'id': 'v-sofa-oat',
            'name': 'Oatmeal',
            'color': '#E4D5B7',
            'price_cents': 179900,
            'in_stock': true,
          },
          {
            'id': 'v-sofa-slate',
            'name': 'Slate',
            'color': '#5B6770',
            'price_cents': 189900,
            'in_stock': true,
          },
        ],
        'images': [],
      },
      {
        'id': 'p-vase',
        'name': 'Halo Vase',
        'kind': 'decor',
        'variants': [
          {
            'id': 'v-vase',
            'name': 'White',
            'color': '#F4F1EA',
            'price_cents': 4900,
            'in_stock': true,
          },
        ],
        'images': [],
      },
    ],
    'total': 2,
    'limit': 24,
    'offset': 0,
  };
}

Widget app(ApiClient client) => MaterialApp(home: HomeShell(api: client));

void main() {
  testWidgets('tapping a tile opens the detail sheet and switches variants', (
    tester,
  ) async {
    // Taller surface so the full product tile is tappable without scrolling.
    await tester.binding.setSurfaceSize(const Size(800, 1200));
    addTearDown(() => tester.binding.setSurfaceSize(null));

    await tester.pumpWidget(
      app(ApiClient(baseUrl: 'http://test', client: filteringClient())),
    );
    await tester.pumpAndSettle();

    await tester.tap(find.text('Avalon Sofa'));
    await tester.pumpAndSettle();

    // Sheet shows the product, the material and the first variant's price
    // (the tile behind it shows the same price, hence findsWidgets).
    expect(find.text('Avalon Sofa'), findsWidgets);
    expect(find.text('Linen'), findsOneWidget);
    expect(find.text(r'$1,799'), findsWidgets);

    // Switching to the Slate variant updates the price.
    await tester.tap(find.byKey(const Key('variant-v-sofa-slate')));
    await tester.pumpAndSettle();
    expect(find.text(r'$1,899'), findsOneWidget);
  });

  testWidgets('searching filters the feed through the API', (tester) async {
    await tester.pumpWidget(
      app(ApiClient(baseUrl: 'http://test', client: filteringClient())),
    );
    await tester.pumpAndSettle();
    expect(find.text('Avalon Sofa'), findsOneWidget);

    await tester.enterText(find.byKey(const Key('search-field')), 'plaster');
    await tester.testTextInput.receiveAction(TextInputAction.done);
    await tester.pumpAndSettle();

    expect(find.text('Silk Plaster'), findsOneWidget);
    expect(find.text('Avalon Sofa'), findsNothing);
  });

  testWidgets('tapping the Textures chip filters by kind', (tester) async {
    await tester.pumpWidget(
      app(ApiClient(baseUrl: 'http://test', client: filteringClient())),
    );
    await tester.pumpAndSettle();
    expect(find.text('Avalon Sofa'), findsOneWidget);

    await tester.tap(find.byKey(const Key('chip-Textures')));
    await tester.pumpAndSettle();

    expect(find.text('Limewash Paint'), findsOneWidget);
    expect(find.text('Avalon Sofa'), findsNothing);
  });
}
