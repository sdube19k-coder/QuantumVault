import 'package:flutter_test/flutter_test.dart';
import 'package:quantumvault/main.dart';

void main() {
  testWidgets('Back leaves Security without creating a key', (tester) async {
    await tester.pumpWidget(const QuantumVaultApp());
    await tester.tap(find.text('Security'));
    await tester.pumpAndSettle();
    expect(find.text('Create local test key'), findsOneWidget);
    await tester.binding.handlePopRoute();
    await tester.pumpAndSettle();
    expect(find.text('Your wallet'), findsOneWidget);
  });
}
