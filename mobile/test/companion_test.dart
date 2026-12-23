import 'package:flutter_test/flutter_test.dart';
import 'package:quantumvault/main.dart';
import 'package:flutter/material.dart';

void main() {
  testWidgets('Entering and backing out of pairing never opens approval',
      (tester) async {
    await tester.pumpWidget(const QuantumVaultApp());
    await tester.tap(find.text('Approvals'));
    await tester.pumpAndSettle();
    await tester.tap(find.text('Pair with computer'));
    await tester.pumpAndSettle();
    expect(find.text('Scan pairing QR'), findsOneWidget);
    await tester.enterText(find.byType(TextField), '1234');
    await tester.tap(find.text('Connect test wallet'));
    await tester.pumpAndSettle();
    expect(find.text('Enter the eight digits shown on the computer.'),
        findsOneWidget);
    expect(find.text('Approve with biometrics'), findsNothing);
    await tester.binding.handlePopRoute();
    await tester.pumpAndSettle();
    expect(find.text('Pair with computer'), findsOneWidget);
  });
}
