import 'recovery.dart';
import 'package:flutter/services.dart';
import 'package:qr_flutter/qr_flutter.dart';
import 'companion.dart';
import 'device_wallet.dart';
import 'package:flutter/material.dart';

void main() => runApp(const QuantumVaultApp());

const background = Color(0xFF090F15);
const surface = Color(0xFF141F29);
const mint = Color(0xFF8AF1D5);

class QuantumVaultApp extends StatelessWidget {
  const QuantumVaultApp({super.key});
  @override
  Widget build(BuildContext context) => MaterialApp(
        title: 'QuantumVault',
        debugShowCheckedModeBanner: false,
        theme: ThemeData(
          useMaterial3: true,
          filledButtonTheme: FilledButtonThemeData(
              style: FilledButton.styleFrom(
                  backgroundColor: mint,
                  foregroundColor: background,
                  minimumSize: const Size(0, 52),
                  textStyle: const TextStyle(
                      fontWeight: FontWeight.w700, fontSize: 15))),
          outlinedButtonTheme: OutlinedButtonThemeData(
              style: OutlinedButton.styleFrom(
                  minimumSize: const Size(0, 52),
                  side: const BorderSide(color: Color(0xff35535a)))),
          inputDecorationTheme: InputDecorationTheme(
              filled: true,
              fillColor: surface,
              border: OutlineInputBorder(
                  borderRadius: BorderRadius.circular(18),
                  borderSide: BorderSide.none)),
          brightness: Brightness.dark,
          scaffoldBackgroundColor: background,
          colorScheme: const ColorScheme.dark(primary: mint, surface: surface),
          textTheme: const TextTheme(
              headlineLarge: TextStyle(
                  fontSize: 34,
                  fontWeight: FontWeight.w700,
                  letterSpacing: -1.5),
              headlineSmall:
                  TextStyle(fontSize: 23, fontWeight: FontWeight.w700)),
          cardTheme: CardThemeData(
              color: surface,
              elevation: 0,
              shape: RoundedRectangleBorder(
                  borderRadius: BorderRadius.circular(22))),
          appBarTheme:
              const AppBarTheme(backgroundColor: background, elevation: 0),
        ),
        home: const HomeScreen(),
      );
}

class HomeScreen extends StatefulWidget {
  const HomeScreen({super.key});
  @override
  State<HomeScreen> createState() => _HomeScreenState();
}

class _HomeScreenState extends State<HomeScreen> {
  int tab = 0;
  bool concealed = false;
  bool busy = false;
  String? status;
  Data? account;
  String? issue;
  Future<void> refresh() async {
    if (busy) return;
    setState(() {
      busy = true;
      issue = null;
    });
    try {
      final id = await DeviceWallet().open(create: false);
      final result = await relay({'Action': 'account', 'KeyID': id});
      if (result['Account']['Address'] != id) throw StateError('Wrong account');
      if (mounted) setState(() => account = result['Account']);
    } catch (_) {
      if (mounted)
        setState(() {
          account = null;
          issue =
              'Unable to load finalized state. Check the wallet, USB and validators.';
        });
    } finally {
      if (mounted) setState(() => busy = false);
    }
  }

  Future<void> transfer(bool direct) async {
    final completed = await Navigator.push<bool>(context,
        MaterialPageRoute(builder: (_) => CompanionPage(direct: direct)));
    if (mounted && (completed == true || account != null)) await refresh();
  }

  Widget syncButton() => OutlinedButton.icon(
      onPressed: busy ? null : refresh,
      icon: const Icon(Icons.sync),
      label: Text(busy ? 'Checking…' : 'Refresh ledger'));
  Widget history(Data x) {
    final outgoing = x['Sender'] == account?['Address'];
    return Card(
        child: ExpansionTile(
            leading: CircleAvatar(
                backgroundColor: const Color(0xff213941),
                child: Icon(outgoing ? Icons.north_east : Icons.south_west,
                    color: mint)),
            title:
                Text("${outgoing ? 'Sent' : 'Received'}  ${x['Amount']} QVT"),
            subtitle: Text("Finalized • Block ${x['Height']}"),
            children: [
          Padding(
              padding: const EdgeInsets.all(16),
              child: SelectableText(
                  "From  ${x['Sender']}\nTo  ${x['Recipient']}\nFee  ${x['Fee']} QVT • Nonce ${x['Nonce']}\n\nTransaction\n${x['ID']}\n\nBlock hash\n${x['Block']}"))
        ]));
  }

  Future<void> openKey(bool create) async {
    if (busy) return;
    setState(() {
      busy = true;
      status = null;
    });
    try {
      final id = await DeviceWallet().open(create: create);
      if (mounted) setState(() => status = 'Verified public key ID\n$id');
    } catch (_) {
      if (mounted)
        setState(() => status = create
            ? 'Could not confirm creation. Try verifying an existing key. Device authentication and native support are required.'
            : 'Key unavailable or unlock cancelled.');
    } finally {
      if (mounted) setState(() => busy = false);
    }
  }

  static const labels = ['Home', 'Activity', 'Approvals', 'Security'];
  static const icons = [
    Icons.dashboard_rounded,
    Icons.history_rounded,
    Icons.verified_user_rounded,
    Icons.shield_rounded
  ];
  Future<bool> handleBack() async {
    if (tab != 0) {
      setState(() => tab = 0);
      return false;
    }
    return true;
  }

  @override
  Widget build(BuildContext context) => PopScope(
        canPop: tab == 0,
        onPopInvokedWithResult: (didPop, result) {
          if (!didPop && tab != 0) setState(() => tab = 0);
        },
        child: Scaffold(
          body: SafeArea(
              child: AnimatedSwitcher(
                  duration: const Duration(milliseconds: 230),
                  child: KeyedSubtree(key: ValueKey(tab), child: buildPage()))),
          bottomNavigationBar: NavigationBar(
            backgroundColor: const Color(0xFF101921),
            indicatorColor: const Color(0xFF234B4A),
            selectedIndex: tab,
            onDestinationSelected: (i) => setState(() => tab = i),
            destinations: List.generate(
                4,
                (i) => NavigationDestination(
                    icon: Icon(icons[i]), label: labels[i])),
          ),
        ),
      );
  Widget buildPage() {
    switch (tab) {
      case 1:
        return page('Activity', [
          syncButton(),
          if (issue != null) Text(issue!),
          if (account != null) ...[
            Text("Finalized through block ${account!['Height']}"),
            if ((account!['History'] as List).isEmpty)
              const Text('No finalized transfers yet.'),
            for (final x in account!['History']) history(x)
          ] else
            const Text('Refresh to load your transactions.')
        ]);
      case 2:
        return page('Approvals', [
          const Icon(Icons.devices_rounded, size: 72, color: mint),
          const SizedBox(height: 20),
          const InfoTile('Web companion',
              'Review a single test transfer over USB. Each signature requires a strong biometric.'),
          FilledButton(
              onPressed: () => transfer(false),
              child: const Text('Pair with computer')),
          const SizedBox(height: 16),
          warning()
        ]);
      case 3:
        return page('Security', [
          const Icon(Icons.fingerprint_rounded, size: 78, color: mint),
          const SizedBox(height: 16),
          const InfoTile('ML-DSA-65 test key',
              'Back up your wallet before uninstalling or changing device security. Store the encrypted file and recovery code separately.'),
          FilledButton(
              onPressed: busy ? null : () => openKey(true),
              child: const Text('Create local test key')),
          OutlinedButton(
              onPressed: busy ? null : () => openKey(false),
              child: const Text('Verify stored key')),
          if (busy) const LinearProgressIndicator(),
          if (status != null) Text(status!),
          const SizedBox(height: 12),
          OutlinedButton.icon(
              onPressed: busy
                  ? null
                  : () => Navigator.push(context,
                      MaterialPageRoute(builder: (_) => const RecoveryPage())),
              icon: const Icon(Icons.lock_outline),
              label: const Text("Backup and recovery")),
          const SizedBox(height: 20),
          const SizedBox(height: 16),
          warning()
        ]);
      default:
        return home();
    }
  }

  Widget page(String title, List<Widget> children) => RefreshIndicator(
      onRefresh: refresh,
      child: ListView(
          physics: const AlwaysScrollableScrollPhysics(),
          padding: const EdgeInsets.fromLTRB(20, 16, 20, 28),
          children: [
            Row(children: [
              const Icon(Icons.hexagon_outlined, color: mint, size: 29),
              const SizedBox(width: 7),
              const Expanded(
                  child: Text('QuantumVault',
                      style: TextStyle(
                          fontSize: 19,
                          letterSpacing: -.5,
                          fontWeight: FontWeight.w700))),
              Container(
                  padding:
                      const EdgeInsets.symmetric(horizontal: 11, vertical: 6),
                  decoration: BoxDecoration(
                      color: const Color(0xff193a36),
                      borderRadius: BorderRadius.circular(30)),
                  child: const Text('TESTNET',
                      style: TextStyle(
                          fontSize: 11,
                          fontWeight: FontWeight.w700,
                          letterSpacing: 1,
                          color: mint))),
            ]),
            const SizedBox(height: 20),
            Row(children: [
              Expanded(
                  child: Text(title,
                      style: Theme.of(context).textTheme.headlineLarge)),
              if (tab == 0)
                IconButton(
                    tooltip: 'Refresh ledger',
                    onPressed: busy ? null : refresh,
                    icon: const Icon(Icons.refresh_rounded))
            ]),
            const SizedBox(height: 16),
            ...children
          ]));
  Widget warning() => const Text(
      'Test QVT have no monetary value. Finalized transfers cannot be reversed.',
      style: TextStyle(color: Color(0xffa5b4c3), fontSize: 13, height: 1.45));
  Future<void> receive() async {
    if (account == null) await refresh();
    if (!mounted || account == null) return;
    final String address = account!['Address'];
    await showModalBottomSheet<void>(
        context: context,
        isScrollControlled: true,
        useSafeArea: true,
        showDragHandle: true,
        backgroundColor: surface,
        builder: (ctx) => SafeArea(
            child: SingleChildScrollView(
                padding: const EdgeInsets.fromLTRB(24, 0, 24, 24),
                child: Column(mainAxisSize: MainAxisSize.min, children: [
                  Text('Receive test QVT',
                      style: Theme.of(ctx).textTheme.headlineSmall),
                  const SizedBox(height: 8),
                  Text(account!['Chain']),
                  const SizedBox(height: 22),
                  Container(
                      padding: const EdgeInsets.all(12),
                      decoration: BoxDecoration(
                          color: Colors.white,
                          borderRadius: BorderRadius.circular(22)),
                      child: QrImageView(data: address, size: 200)),
                  const SizedBox(height: 18),
                  SelectableText(address,
                      textAlign: TextAlign.center,
                      style: const TextStyle(fontFamily: 'monospace')),
                  const SizedBox(height: 16),
                  FilledButton.icon(
                      onPressed: () async {
                        await Clipboard.setData(ClipboardData(text: address));
                        if (ctx.mounted) {
                          Navigator.pop(ctx);
                          ScaffoldMessenger.of(context).showSnackBar(
                              const SnackBar(
                                  content: Text('Wallet address copied')));
                        }
                      },
                      icon: const Icon(Icons.copy_rounded),
                      label: const Text('Copy address'))
                ]))));
  }

  Widget action(IconData icon, String label, VoidCallback fn) => Expanded(
      child: TextButton(
          onPressed: busy ? null : fn,
          style: TextButton.styleFrom(
              foregroundColor: Colors.white,
              padding: const EdgeInsets.symmetric(vertical: 8, horizontal: 2)),
          child: Column(children: [
            CircleAvatar(
                radius: 25,
                backgroundColor: surface,
                child: Icon(icon, color: mint)),
            const SizedBox(height: 8),
            Text(label)
          ])));
  Widget home() => page('Your wallet', [
        ClipRRect(
            borderRadius: BorderRadius.circular(28),
            child: DecoratedBox(
                decoration: const BoxDecoration(
                    gradient: LinearGradient(
                        begin: Alignment.topLeft,
                        end: Alignment.bottomRight,
                        colors: [
                      Color(0xffc1ffe3),
                      Color(0xff77e3cd),
                      Color(0xff51b9ba)
                    ])),
                child: CustomPaint(
                    painter: OrbitLines(),
                    child: Padding(
                        padding: const EdgeInsets.fromLTRB(22, 12, 16, 20),
                        child: Column(
                            crossAxisAlignment: CrossAxisAlignment.start,
                            children: [
                              Row(children: [
                                const Text('Available balance',
                                    style: TextStyle(
                                        color: background,
                                        fontWeight: FontWeight.w600)),
                                IconButton(
                                    tooltip: concealed
                                        ? 'Show balance'
                                        : 'Hide balance',
                                    onPressed: () =>
                                        setState(() => concealed = !concealed),
                                    icon: Icon(
                                        concealed
                                            ? Icons.visibility_off_outlined
                                            : Icons.visibility_outlined,
                                        size: 19,
                                        color: background))
                              ]),
                              FittedBox(
                                  child: Row(
                                      crossAxisAlignment:
                                          CrossAxisAlignment.baseline,
                                      textBaseline: TextBaseline.alphabetic,
                                      children: [
                                    Text(
                                        concealed
                                            ? '••••'
                                            : account?['Balance']?.toString() ??
                                                '—',
                                        style: const TextStyle(
                                            color: background,
                                            fontSize: 52,
                                            fontWeight: FontWeight.w700,
                                            letterSpacing: -2)),
                                    const Text('  QVT',
                                        style: TextStyle(
                                            fontSize: 18,
                                            color: background,
                                            fontWeight: FontWeight.bold))
                                  ])),
                              const SizedBox(height: 18),
                              if (account == null)
                                FilledButton.icon(
                                    style: FilledButton.styleFrom(
                                        backgroundColor: background,
                                        foregroundColor: mint,
                                        minimumSize: const Size(0, 44)),
                                    onPressed: busy ? null : refresh,
                                    icon: const Icon(Icons.fingerprint),
                                    label: Text(busy
                                        ? 'Connecting…'
                                        : 'Unlock balance'))
                              else
                                Text("Finalized at block ${account!['Height']}",
                                    style: const TextStyle(
                                        color: background,
                                        fontWeight: FontWeight.w600)),
                            ]))))),
        if (busy) const LinearProgressIndicator(),
        if (issue != null)
          Padding(
              padding: const EdgeInsets.only(top: 12),
              child: Text(issue!, style: const TextStyle(color: Colors.amber))),
        const SizedBox(height: 14),
        Row(children: [
          action(Icons.north_east_rounded, 'Send', () => transfer(true)),
          action(Icons.qr_code_rounded, 'Receive', receive),
          action(Icons.devices_rounded, 'Pair', () => transfer(false)),
          action(Icons.history, 'History', () => setState(() => tab = 1))
        ]),
        const SizedBox(height: 18),
        Card(
            margin: EdgeInsets.zero,
            child: ListTile(
                contentPadding:
                    const EdgeInsets.symmetric(vertical: 6, horizontal: 16),
                leading: const CircleAvatar(
                    backgroundColor: Color(0xff293853),
                    child: Icon(Icons.hub_outlined, color: Color(0xffafcaff))),
                title: const Text('QuantumChain'),
                subtitle: Text(account?['Chain'] ?? 'Local devnet • USB'),
                trailing: const Icon(Icons.keyboard_arrow_right),
                onTap: busy ? null : refresh)),
        const SizedBox(height: 22),
        const Text('Recent activity',
            style: TextStyle(fontSize: 20, fontWeight: FontWeight.bold)),
        const SizedBox(height: 10),
        if (account == null || (account!['History'] as List).isEmpty)
          Text(
              account == null
                  ? 'Unlock your balance to see finalized transfers.'
                  : 'No finalized transfers yet.',
              style: const TextStyle(color: Color(0xffa5b4c3)))
        else
          for (final x in (account!['History'] as List).take(3)) history(x),
        const SizedBox(height: 20),
        warning()
      ]);
}

class OrbitLines extends CustomPainter {
  @override
  void paint(Canvas canvas, Size size) {
    canvas.translate(size.width * .93, size.height * .45);
    final pen = Paint()
      ..style = PaintingStyle.stroke
      ..strokeWidth = 1
      ..color = const Color(0x35305965);
    for (int i = 0; i < 29; i++) {
      canvas.rotate(.066);
      canvas.drawOval(
          Rect.fromCenter(
              center: Offset(i * .9, 0),
              width: size.width * .66,
              height: size.height * .36),
          pen);
    }
  }

  @override
  bool shouldRepaint(OrbitLines oldDelegate) => false;
}

class InfoTile extends StatelessWidget {
  final String title, detail;
  const InfoTile(this.title, this.detail, {super.key});
  @override
  Widget build(BuildContext context) => Card(
      child: Padding(
          padding: const EdgeInsets.all(20),
          child: Column(
            crossAxisAlignment: CrossAxisAlignment.start,
            children: [
              Text(title, style: const TextStyle(fontWeight: FontWeight.bold)),
              const SizedBox(height: 8),
              Text(detail, style: const TextStyle(color: Color(0xFF9FAFC8)))
            ],
          )));
}

class EmptyState extends StatelessWidget {
  final IconData icon;
  final String title, detail;
  const EmptyState(
      {super.key,
      required this.icon,
      required this.title,
      required this.detail});
  @override
  Widget build(BuildContext context) => Center(
      child: Padding(
          padding: const EdgeInsets.symmetric(vertical: 95, horizontal: 20),
          child: Column(children: [
            Icon(icon, size: 60, color: mint),
            const SizedBox(height: 20),
            Text(title,
                textAlign: TextAlign.center,
                style:
                    const TextStyle(fontSize: 20, fontWeight: FontWeight.bold)),
            const SizedBox(height: 10),
            Text(detail,
                textAlign: TextAlign.center,
                style: const TextStyle(color: Color(0xFF9FAFC8), height: 1.6))
          ])));
}
