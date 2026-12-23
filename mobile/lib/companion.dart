import 'dart:convert';
import 'dart:io';
import 'package:crypto/crypto.dart';
import 'package:flutter/material.dart';
import 'package:flutter/services.dart';
import 'package:mobile_scanner/mobile_scanner.dart';
import 'device_wallet.dart';

typedef Data = Map<String, dynamic>;
const pin = String.fromEnvironment('QV_PIN');

Future<Data> relay(Data payload) async {
  final client = HttpClient(context: SecurityContext(withTrustedRoots: false))
    ..connectionTimeout = const Duration(seconds: 4)
    ..findProxy = ((_) => 'DIRECT')
    ..badCertificateCallback = (cert, host, port) =>
        host == '127.0.0.1' &&
        port == 8443 &&
        sha256.convert(cert.der).toString() == pin &&
        cert.endValidity.isAfter(DateTime.now()) &&
        cert.startValidity.isBefore(DateTime.now());
  try {
    final req =
        await client.postUrl(Uri.parse('https://127.0.0.1:8443/companion'));
    req.followRedirects = false;
    req.headers.set('Content-Type', 'application/json');
    req.add(utf8.encode(jsonEncode(payload)));
    final res = await req.close().timeout(const Duration(seconds: 7));
    if (res.statusCode != 200) throw StateError('Session unavailable');
    return jsonDecode(await res
        .transform(utf8.decoder)
        .join()
        .timeout(const Duration(seconds: 5))) as Data;
  } finally {
    client.close(force: true);
  }
}

class CompanionPage extends StatefulWidget {
  final bool direct;
  const CompanionPage({super.key, this.direct = false});
  @override
  State<CompanionPage> createState() => _CompanionState();
}

class _CompanionState extends State<CompanionPage> with WidgetsBindingObserver {
  static const channel = MethodChannel('qv/approval');
  final recipient = TextEditingController(), amount = TextEditingController();
  String receipt = "";
  final code = TextEditingController();
  String token = '',
      match = '',
      session = '',
      device = '',
      key = '',
      stage = 'join',
      error = '';
  int expiry = 0, epoch = 0;
  bool busy = false;
  Data? review;
  @override
  void initState() {
    super.initState();
    if (widget.direct) stage = "prepare";
    WidgetsBinding.instance.addObserver(this);
  }

  @override
  void didChangeAppLifecycleState(AppLifecycleState state) {
    if (state == AppLifecycleState.paused ||
        state == AppLifecycleState.hidden) {
      epoch++;
      if (mounted && stage == 'review')
        setState(() {
          stage = 'confirmed';
          review = null;
        });
    }
  }

  @override
  void dispose() {
    epoch++;
    WidgetsBinding.instance.removeObserver(this);
    code.dispose();
    recipient.dispose();
    amount.dispose();
    if (token.isNotEmpty &&
        !['verified', 'rejected', 'revoked', 'pending', 'unknown', 'finalized']
            .contains(stage)) {
      relay({'Action': 'revoke', 'Token': token}).ignore();
    }
    super.dispose();
  }

  Future<void> run(Future<void> Function(int) task) async {
    if (busy) return;
    setState(() {
      busy = true;
      error = '';
    });
    try {
      await task(epoch);
    } on PlatformException catch (e) {
      error = e.code == 'cancel'
          ? 'Authentication cancelled. No signature released.'
          : 'Device authentication unavailable. Check biometric enrollment.';
    } on StateError catch (e) {
      error = switch (e.message) {
        'Bad transfer' =>
          'Enter a wallet address or community-pool and a positive whole amount.',
        'Interrupted' => 'Review interrupted. Return to the app and try again.',
        'Stale request' => 'Request changed or expired. Start a new session.',
        'Rejected' =>
          'Local signature checks failed. Check the expiry and wallet.',
        'Session unavailable' => 'Session expired, revoked or unavailable.',
        'Invalid code' => 'Enter the eight digits shown on the computer.',
        _ => 'Unable to verify this request.'
      };
    } catch (_) {
      error =
          'Action stopped. Check the session, USB connection and device authentication.';
    } finally {
      if (mounted) setState(() => busy = false);
    }
  }

  void check(int n) {
    if (!mounted ||
        n != epoch ||
        ModalRoute.of(context)?.isCurrent != true ||
        WidgetsBinding.instance.lifecycleState != AppLifecycleState.resumed)
      throw StateError('Interrupted');
  }

  // Android may return a CryptoObject before the system prompt releases
  // window focus. A hidden/paused route invalidates the operation via epoch.
  Future<void> afterPrompt(int n) async {
    for (var i = 0;
        i < 40 &&
            mounted &&
            n == epoch &&
            WidgetsBinding.instance.lifecycleState ==
                AppLifecycleState.inactive;
        i++) {
      await Future<void>.delayed(const Duration(milliseconds: 50));
    }
    check(n);
  }

  Future<void> prepare(int n) async {
    final target = recipient.text.trim();
    final units = int.tryParse(amount.text);
    if (units == null ||
        units < 1 ||
        units > 1000000 ||
        !(target == 'community-pool' ||
            RegExp(r'^[a-f0-9]{64}$').hasMatch(target)))
      throw StateError('Bad transfer');
    device = base64Encode((await channel.invokeMethod<Uint8List>('device'))!);
    key = await DeviceWallet().open(create: false);
    await afterPrompt(n);
    final data = await relay({
      'Action': 'prepare',
      'Recipient': target,
      'Amount': units,
      'KeyID': key,
      'Device': device
    });
    check(n);
    token = data['Token'];
    session = data['Session'];
    expiry = data['Expires'];
    final r = data['Request'] as Data;
    if (r['Recipient'] != target || r['Amount'] != units || r['Chain'] == '')
      throw StateError('Stale request');
    await validate(r, data['Account'], n);
    stage = 'review';
  }

  Future<void> validate(Data r, Data? account, int n) async {
    if (r['Session'] != session || r['KeyID'] != key || r['Expires'] != expiry)
      throw StateError('Session mismatch');
    if (r['Chain'] != '') {
      if (account == null ||
          account['Address'] != key ||
          account['Chain'] != r['Chain'] ||
          account['Nonce'] + 1 != r['Nonce'] ||
          account['Balance'] <= r['Amount'] ||
          account['Height'] >= r['ExpiryHeight'] ||
          r['ExpiryHeight'] > account['Height'] + 150)
        throw StateError('Stale request');
    }
    await DeviceWallet().approval(r);
    check(n);
    review = Map.unmodifiable(r);
  }

  Future<void> join(int n) async {
    final value = code.text;
    if (!RegExp(r'^[0-9]{8}$').hasMatch(value))
      throw StateError('Invalid code');
    device = base64Encode((await channel.invokeMethod<Uint8List>('device'))!);
    key = await DeviceWallet().open(create: false);
    await afterPrompt(n);
    final data = await relay(
        {'Action': 'join', 'Code': value, 'Device': device, 'KeyID': key});
    check(n);
    token = data['Token'];
    session = data['Session'];
    match = data['Match'];
    expiry = data['Expires'];
    stage = 'compare';
  }

  Future<Data> send(String action, [Data? extra]) =>
      relay({'Token': token, 'Action': action, ...?extra});
  Future<void> update(String action, int n) async {
    final data = await send(action);
    check(n);
    if (data['State'] == 'review') {
      final r = data['Request'] as Data;
      await validate(r, data['Account'], n);
    }
    stage = data['State'];
  }

  Future<void> approve(int n) async {
    final r = review!;
    final wallet = DeviceWallet();
    final message = await wallet.approval(r);
    check(n);
    final proof = base64Encode((await channel.invokeMethod<Uint8List>(
        'approve', utf8.encode(message)))!);
    await afterPrompt(n);
    final latest = await send('status');
    check(n);
    if (latest['State'] != 'review' ||
        jsonEncode(latest['Request']) != jsonEncode(r))
      throw StateError('Stale request');
    await validate(r, latest['Account'], n);
    final signed =
        jsonDecode(await wallet.approval(r, device: device, proof: proof))
            as Data;
    await afterPrompt(n);
    stage = 'unknown';
    var result = await send('approve', {'Proof': proof, ...signed});
    for (int i = 0; i < 12 && mounted && result['State'] == 'pending'; i++) {
      await Future<void>.delayed(const Duration(seconds: 1));
      if (!mounted || epoch != n) return;
      result = await send('status');
    }
    if (mounted) {
      stage = result['State'];
      receipt = result['ID'] ?? '';
    }
  }

  Future<void> scan() async {
    bool used = false;
    final value = await Navigator.push<String>(
        context,
        MaterialPageRoute(
            builder: (ctx) => Scaffold(
                appBar: AppBar(title: const Text('Scan QuantumVault code')),
                body: MobileScanner(onDetect: (capture) {
                  for (final b in capture.barcodes) {
                    final v = b.rawValue ?? '';
                    if (!used && RegExp(r'^qv1:[0-9]{8}$').hasMatch(v)) {
                      used = true;
                      Navigator.pop(ctx, v.substring(4));
                    }
                  }
                }))));
    if (mounted && value != null) code.text = value;
  }

  @override
  Widget build(BuildContext context) {
    final r = review;
    final terminal = [
      'verified',
      'rejected',
      'revoked',
      'pending',
      'unknown',
      'finalized'
    ].contains(stage);
    return Scaffold(
        appBar: AppBar(
            title: Text(widget.direct ? 'Send test QVT' : 'Web companion')),
        body: SafeArea(
            child: ListView(padding: const EdgeInsets.all(24), children: [
          const Text('QUANTUMCHAIN   /   TESTNET',
              style: TextStyle(color: Color(0xff83e9d9), letterSpacing: 2)),
          const SizedBox(height: 12),
          const Text(
              'Test QVT have no monetary value. Check the recipient before signing.'),
          const SizedBox(height: 20),
          if (stage == 'prepare') ...[
            const SizedBox(height: 10),
            TextField(
                controller: recipient,
                enabled: !busy,
                decoration:
                    const InputDecoration(labelText: 'Recipient wallet ID')),
            TextButton(
                onPressed:
                    busy ? null : () => recipient.text = 'community-pool',
                child: const Text('Use community pool')),
            TextField(
                controller: amount,
                enabled: !busy,
                keyboardType: TextInputType.number,
                decoration: const InputDecoration(
                    labelText: 'Whole test QVT • fee 1 QVT')),
            const SizedBox(height: 20),
            FilledButton.icon(
                icon: const Icon(Icons.arrow_forward_rounded),
                onPressed: busy ? null : () => run(prepare),
                label: const Text('Review transfer'))
          ] else if (stage == 'join') ...[
            OutlinedButton.icon(
                onPressed: busy ? null : scan,
                icon: const Icon(Icons.qr_code_scanner),
                label: const Text('Scan pairing QR')),
            TextField(
                controller: code,
                enabled: !busy,
                keyboardType: TextInputType.number,
                maxLength: 8,
                decoration:
                    const InputDecoration(labelText: '8-digit pairing code')),
            FilledButton(
                onPressed: busy ? null : () => run(join),
                child: const Text('Connect test wallet')),
          ] else if (stage == 'compare') ...[
            const Text(
                'Compare this number on both screens. Cancel if it differs.'),
            Text(match, style: Theme.of(context).textTheme.headlineLarge),
            FilledButton(
                onPressed: busy ? null : () => run((n) => update('confirm', n)),
                child: const Text('Codes match')),
          ] else if (stage == 'confirmed') ...[
            const Text('Check for the latest request before reviewing.'),
            FilledButton(
                onPressed: busy ? null : () => run((n) => update('status', n)),
                child: const Text('Check for request')),
          ] else if (stage == 'review' && r != null) ...[
            Text(r['Chain'] == '' ? 'Preview only' : 'Confirm transfer',
                style: Theme.of(context).textTheme.headlineSmall),
            const SizedBox(height: 10),
            Text("${r['Amount']} QVT",
                style: const TextStyle(
                    fontSize: 44,
                    fontWeight: FontWeight.bold,
                    color: Color(0xff8af1d5))),
            Card(
                child: Padding(
                    padding: const EdgeInsets.all(18),
                    child: Column(
                        crossAxisAlignment: CrossAxisAlignment.stretch,
                        children: [
                          const Text('Recipient',
                              style: TextStyle(color: Colors.white70)),
                          Text(r['Recipient'],
                              style: const TextStyle(
                                  fontWeight: FontWeight.bold, fontSize: 18)),
                          const Divider(height: 26),
                          Text(
                              "Network fee   1 QVT     •     Total   ${r['Amount'] + 1} QVT"),
                          Text(
                              "Nonce   ${r['Nonce'] == 0 ? 1 : r['Nonce']}     •     Expiry block   ${r['ExpiryHeight'] == 0 ? 100 : r['ExpiryHeight']}"),
                          const SizedBox(height: 12),
                          Text(
                              "Network   ${r['Chain'] == '' ? 'qv-preview-$session' : r['Chain']}"),
                          Text(
                              "Session ends   ${DateTime.fromMillisecondsSinceEpoch(expiry * 1000)}"),
                          const SizedBox(height: 12),
                          const Text('Sender • ML-DSA-65',
                              style: TextStyle(color: Colors.white70)),
                          Text(key,
                              style: const TextStyle(
                                  fontSize: 12, fontFamily: 'monospace'))
                        ]))),
            const SizedBox(height: 16),
            FilledButton(
                onPressed: busy ? null : () => run(approve),
                child: const Text('Approve with biometrics')),
            OutlinedButton(
                onPressed: busy ? null : () => run((n) => update('reject', n)),
                child: const Text('Reject request')),
          ] else if (stage == 'finalized') ...[
            const Icon(Icons.check_circle_rounded,
                size: 72, color: Color(0xff8af1d5)),
            const SizedBox(height: 16),
            const Text('Transfer finalized', style: TextStyle(fontSize: 24)),
            const SizedBox(height: 12),
            SelectableText(receipt),
            const SizedBox(height: 24),
            FilledButton(
                onPressed: () => Navigator.pop(context, true),
                child: const Text("Done"))
          ] else if (stage == 'pending' || stage == 'unknown')
            SelectableText(
                'Finality unconfirmed. Refresh Activity before retrying.\n$receipt')
          else
            Text(stage == 'verified'
                ? 'Signature verified. No transfer submitted.'
                : stage == 'rejected'
                    ? 'Request rejected.'
                    : 'Session closed.'),
          if (!terminal && token.isNotEmpty)
            TextButton(
                onPressed: busy ? null : () => run((n) => update('revoke', n)),
                child: const Text('Revoke session')),
          if (busy) const LinearProgressIndicator(),
          if (error.isNotEmpty)
            Text(error, style: const TextStyle(color: Colors.amber)),
        ])));
  }
}
