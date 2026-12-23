import 'package:flutter/material.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:quantumvault/main.dart';

void main() {
  testWidgets('Wallet starts private and offers reversible balance hiding',
      (t) async {
    await t.pumpWidget(const QuantumVaultApp());
    expect(find.text('Unlock balance'), findsOneWidget);
    await t.tap(find.byTooltip('Hide balance'));
    await t.pumpAndSettle();
    expect(find.text('••••'), findsOneWidget);
    await t.tap(find.byTooltip('Show balance'));
    await t.pumpAndSettle();
    expect(find.text('—'), findsOneWidget);
  });
  testWidgets('Direct send rejects malformed values before key access',
      (t) async {
    await t.pumpWidget(const QuantumVaultApp());
    await t.tap(find.text('Send'));
    await t.pumpAndSettle();
    await t.tap(find.text('Use community pool'));
    await t.enterText(find.byType(TextField).last, '0');
    await t.tap(find.text('Review transfer'));
    await t.pumpAndSettle();
    expect(find.textContaining('positive whole amount'), findsOneWidget);
    expect(find.text('Approve with biometrics'), findsNothing);
  });
}
