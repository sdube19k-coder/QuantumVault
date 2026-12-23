import 'dart:convert';
import 'package:flutter/material.dart';
import 'package:flutter/services.dart';
import 'device_wallet.dart';

class RecoveryPage extends StatefulWidget {
  const RecoveryPage({super.key});
  @override
  State<RecoveryPage> createState() => _RecoveryState();
}

class _RecoveryState extends State<RecoveryPage> with WidgetsBindingObserver {
  static const bridge = MethodChannel('qv/approval');
  final input = TextEditingController();
  String? code, encrypted, identity;
  String message = '';
  bool busy = false, protected = false, importing = false;
  int epoch = 0;

  @override
  void initState() {
    super.initState();
    WidgetsBinding.instance.addObserver(this);
    protect();
  }

  Future<void> protect() async {
    try {
      final ok = await bridge.invokeMethod<bool>('protect', true);
      if (mounted) setState(() => protected = ok == true);
    } catch (_) {
      if (mounted)
        setState(
            () => message = 'Recovery requires Android screen protection.');
    }
  }

  void clear() {
    input.clear();
    code = null;
    encrypted = null;
    identity = null;
    importing = false;
  }

  @override
  void didChangeAppLifecycleState(AppLifecycleState state) {
    if (state == AppLifecycleState.hidden ||
        state == AppLifecycleState.paused) {
      epoch++;
      if (mounted) setState(clear);
    }
  }

  @override
  void dispose() {
    WidgetsBinding.instance.removeObserver(this);
    clear();
    input.dispose();
    bridge.invokeMethod<bool>('protect', false).ignore();
    super.dispose();
  }

  Future<void> run(Future<void> Function() task) async {
    if (!protected || busy) return;
    setState(() {
      busy = true;
      message = '';
    });
    try {
      await task();
    } catch (_) {
      message =
          'Could not finish. Check the file, recovery code and authentication. Existing wallets cannot be replaced.';
    } finally {
      if (mounted) setState(() => busy = false);
    }
  }

  void check(int start) {
    if (!mounted || start != epoch || ModalRoute.of(context)?.isCurrent != true)
      throw StateError('Interrupted');
  }

  Future<void> authenticate() async {
    await bridge.invokeMethod<Uint8List>('device');
    final result = await bridge.invokeMethod<Uint8List>('recovery');
    if (result == null || result.isEmpty) throw StateError('Cancelled');
  }

  Future<void> export() async {
    final start = epoch;
    await authenticate();
    check(start);
    final record = await DeviceWallet().exportEncrypted();
    check(start);
    encrypted = record['Backup'];
    code = record['Secret'];
  }

  Future<void> save() async {
    if (code == null || input.text.trim() != code) {
      message = 'The code did not match. Check your written copy.';
      return;
    }
    final bytes = base64Decode(encrypted!);
    clear();
    setState(() {});
    final ok = await bridge.invokeMethod<bool>('saveBackup', bytes);
    message = ok == true
        ? 'Encrypted file saved. Verify it with your written code before relying on it.'
        : 'Backup cancelled.';
  }

  Future<void> choose() async {
    final bytes = await bridge.invokeMethod<Uint8List>('loadBackup');
    if (!mounted || bytes == null || bytes.length > 512)
      throw StateError('Invalid file');
    encrypted = base64Encode(bytes);
    importing = true;
  }

  String record() {
    final value = input.text.trim();
    if (base64Decode(value).length != 32) throw StateError('Invalid code');
    return jsonEncode({'Backup': encrypted, 'Secret': value});
  }

  Future<void> verify() async {
    identity = DeviceWallet().inspectBackup(record());
    message =
        'File authenticated. Compare the full key ID with your trusted copy.';
  }

  Future<void> restore() async {
    final start = epoch;
    final expected = identity!;
    await authenticate();
    check(start);
    await DeviceWallet().restoreNew(record(), expected);
    check(start);
    clear();
    message = 'Wallet restored and verified.';
  }

  @override
  Widget build(BuildContext context) => Scaffold(
      appBar: AppBar(title: const Text('Wallet recovery')),
      body: SafeArea(
          child: ListView(padding: const EdgeInsets.all(22), children: [
        const Icon(Icons.lock_outline_rounded,
            size: 52, color: Color(0xff8af1d5)),
        const SizedBox(height: 18),
        const Text(
            'Keep the encrypted file and its code in separate places. Anyone with both can sign as you. Never share your code. Leaving this screen clears unfinished steps.'),
        const SizedBox(height: 20),
        if (encrypted == null) ...[
          FilledButton(
              onPressed: !protected || busy ? null : () => run(export),
              child: const Text('Back up this wallet')),
          const SizedBox(height: 10),
          OutlinedButton(
              onPressed: !protected || busy ? null : () => run(choose),
              child: const Text('Verify or restore a backup')),
        ] else ...[
          if (code != null) ...[
            const Text(
                'Write this code down exactly, including the final = sign.'),
            Card(
                child: Padding(
                    padding: const EdgeInsets.all(18),
                    child: Text(code!,
                        style: const TextStyle(
                            fontFamily: 'monospace',
                            fontSize: 18,
                            letterSpacing: 1.2)))),
          ],
          const SizedBox(height: 12),
          TextField(
              controller: input,
              obscureText: true,
              enabled: !busy,
              autocorrect: false,
              enableSuggestions: false,
              enableIMEPersonalizedLearning: false,
              onChanged: (_) {
                if (identity != null)
                  setState(() {
                    identity = null;
                    message = '';
                  });
              },
              decoration: InputDecoration(
                  labelText: importing
                      ? 'Recovery code'
                      : 'Re-enter the written code')),
          const SizedBox(height: 16),
          if (!importing)
            FilledButton(
                onPressed: busy ? null : () => run(save),
                child: const Text('Save encrypted file'))
          else if (identity == null)
            FilledButton(
                onPressed: busy ? null : () => run(verify),
                child: const Text('Verify backup'))
          else ...[
            SelectableText(identity!),
            const SizedBox(height: 12),
            FilledButton(
                onPressed: busy ? null : () => run(restore),
                child: const Text('Restore on empty device'))
          ],
          TextButton(
              onPressed: busy
                  ? null
                  : () => setState(() {
                        clear();
                        message = '';
                      }),
              child: const Text('Cancel')),
        ],
        if (busy) const LinearProgressIndicator(),
        if (message.isNotEmpty)
          Padding(padding: const EdgeInsets.only(top: 16), child: Text(message))
      ])));
}
