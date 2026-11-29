import 'package:flutter/material.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:flutter_riverpod/flutter_riverpod.dart';
import 'package:mailmesh/app.dart';

void main() {
  testWidgets('MailMesh app builds and shows welcome', (tester) async {
    await tester.binding.setSurfaceSize(const Size(800, 1200));
    addTearDown(() => tester.binding.setSurfaceSize(null));

    await tester.pumpWidget(
      const ProviderScope(child: MailMeshApp()),
    );
    await tester.pumpAndSettle();
    expect(find.text('MailMesh'), findsWidgets);
    expect(find.textContaining('Explore the demo'), findsOneWidget);
  });
}
