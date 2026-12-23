import 'package:flutter/material.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:quantumvault/main.dart';

void main() {
  testWidgets('Wallet fits a compact device and exposes its actions',
      (t) async {
    t.view.physicalSize = const Size(390, 844);
    t.view.devicePixelRatio = 1;
    addTearDown(t.view.resetPhysicalSize);
    addTearDown(t.view.resetDevicePixelRatio);
    await t.pumpWidget(const QuantumVaultApp());
    await t.pumpAndSettle();
    for (final label in ['Send', 'Receive', 'Pair', 'History']) {
      expect(find.text(label).hitTestable(), findsOneWidget);
    }
  });
}
