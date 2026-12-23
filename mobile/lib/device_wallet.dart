import 'dart:convert';
import 'dart:ffi';
import 'dart:io';
import 'package:ffi/ffi.dart';
import 'package:flutter_secure_storage/flutter_secure_storage.dart';

class DeviceWallet {
  static const _store = FlutterSecureStorage(
    aOptions:
        AndroidOptions.biometric(enforceBiometrics: true, resetOnError: false),
    iOptions: IOSOptions(
        accessibility: KeychainAccessibility.passcode,
        accessControlFlags: [AccessControlFlag.userPresence],
        useSecureEnclave: true),
  );
  static const _name = 'qv.device.v1';
  final _lib = Platform.isAndroid
      ? DynamicLibrary.open('libqv.so')
      : DynamicLibrary.process();

  // Device record contains the unlock secret. Never export it as a backup.
  Future<String> open({required bool create}) async {
    final inspect = _lib.lookupFunction<
        Int32 Function(Pointer<Uint8>, Int32, Pointer<Uint8>, Int32),
        int Function(Pointer<Uint8>, int, Pointer<Uint8>, int)>('QVInspect');
    final buf = calloc<Uint8>(1024);
    final id = calloc<Uint8>(64);
    final data = buf.asTypedList(1024);
    try {
      String? expected;
      if (create) {
        if (await _store.containsKey(key: _name))
          throw StateError('Already exists');
        final generate = _lib.lookupFunction<
            Int32 Function(Pointer<Uint8>, Int32),
            int Function(Pointer<Uint8>, int)>('QVCreate');
        final size = generate(buf, 1024);
        if (size <= 0 || inspect(buf, size, id, 64) != 64)
          throw StateError('Creation failed');
        expected = ascii.decode(id.asTypedList(64));
        await _store.write(
            key: _name, value: ascii.decode(buf.asTypedList(size)));
        data.fillRange(0, 1024, 0);
      }
      final record = await _store.read(key: _name);
      if (record == null || record.length > 1024)
        throw StateError('Unavailable');
      data.setAll(0, record.codeUnits);
      if (inspect(buf, record.length, id, 64) != 64)
        throw StateError('Invalid record');
      final result = ascii.decode(id.asTypedList(64));
      if (expected != null && result != expected)
        throw StateError('Verification failed');
      return result;
    } finally {
      data.fillRange(0, 1024, 0);
      calloc.free(buf);
      calloc.free(id);
    }
  }

  String _transform(String raw, {required bool inspect}) {
    final call = _lib.lookupFunction<
        Int32 Function(Pointer<Uint8>, Int32, Pointer<Uint8>, Int32),
        int Function(Pointer<Uint8>, int, Pointer<Uint8>,
            int)>(inspect ? 'QVInspect' : 'QVRewrap');
    if (raw.length > 1024) throw StateError('Invalid record');
    final input = calloc<Uint8>(1024), out = calloc<Uint8>(1024);
    try {
      input.asTypedList(1024).setAll(0, raw.codeUnits);
      final n = call(input, raw.length, out, inspect ? 64 : 1024);
      if (n <= 0) throw StateError('Authentication failed');
      return ascii.decode(out.asTypedList(n));
    } finally {
      for (final p in [input, out]) {
        p.asTypedList(1024).fillRange(0, 1024, 0);
        calloc.free(p);
      }
    }
  }

  Future<Map<String, dynamic>> exportEncrypted() async {
    final raw = await _store.read(key: _name);
    if (raw == null) throw StateError('No wallet');
    final portable = _transform(raw, inspect: false);
    if (_transform(raw, inspect: true) != _transform(portable, inspect: true))
      throw StateError('Backup mismatch');
    return jsonDecode(portable);
  }

  String inspectBackup(String raw) => _transform(raw, inspect: true);

  Future<void> restoreNew(String raw, String expected) async {
    final local = _transform(raw, inspect: false);
    if (_transform(local, inspect: true) != expected)
      throw StateError('Wrong identity');
    if (await _store.containsKey(key: _name)) throw StateError('Wallet exists');
    await _store.write(key: _name, value: local);
    if (await open(create: false) != expected)
      throw StateError('Restore mismatch');
  }

  Future<String> approval(Map<String, dynamic> request,
      {String? device, String? proof}) async {
    final payload = <String, dynamic>{
      'Request': request,
      'Sign': proof != null
    };
    if (proof != null) {
      final stored = await _store.read(key: _name);
      if (stored == null) throw StateError('Missing wallet');
      payload.addAll(
          {'Record': jsonDecode(stored), 'Device': device, 'Proof': proof});
    }
    final call = _lib.lookupFunction<
        Int32 Function(Pointer<Uint8>, Int32, Pointer<Uint8>, Int32),
        int Function(Pointer<Uint8>, int, Pointer<Uint8>, int)>('QVApproval');
    final bytes = utf8.encode(jsonEncode(payload));
    final input = calloc<Uint8>(8192);
    final output = calloc<Uint8>(8192);
    try {
      input.asTypedList(8192).setAll(0, bytes);
      final n = call(input, bytes.length, output, 8192);
      if (n <= 0) throw StateError('Rejected');
      return utf8.decode(output.asTypedList(n));
    } finally {
      bytes.fillRange(0, bytes.length, 0);
      input.asTypedList(8192).fillRange(0, 8192, 0);
      calloc.free(input);
      calloc.free(output);
    }
  }
}
