package dev.quantumvault.quantumvault

import android.security.keystore.KeyGenParameterSpec
import android.security.keystore.KeyProperties
import android.os.Build
import android.content.Intent
import android.app.Activity
import android.view.WindowManager
import androidx.biometric.BiometricPrompt
import androidx.biometric.BiometricManager.Authenticators.BIOMETRIC_STRONG
import androidx.core.content.ContextCompat
import io.flutter.embedding.android.FlutterFragmentActivity
import io.flutter.embedding.engine.FlutterEngine
import io.flutter.plugin.common.MethodChannel
import java.security.KeyPairGenerator
import java.security.KeyStore
import java.security.PrivateKey
import java.security.Signature
import java.security.spec.ECGenParameterSpec

class MainActivity : FlutterFragmentActivity() {
    private val alias = "qv.approve.v1"
    private var active: BiometricPrompt? = null

    private var documentResult: MethodChannel.Result? = null
    private var encryptedFile: ByteArray? = null

    @Deprecated("Legacy document result")
    override fun onActivityResult(requestCode: Int, resultCode: Int, data: Intent?) {
        if (requestCode != 8391 && requestCode != 8392) {
            super.onActivityResult(requestCode, resultCode, data)
            return
        }
        val reply = documentResult ?: return
        documentResult = null
        try {
            val uri = data?.data
            check(resultCode == Activity.RESULT_OK && uri != null && uri.scheme == "content")
            if (requestCode == 8391) {
                val bytes = requireNotNull(encryptedFile)
                requireNotNull(contentResolver.openOutputStream(uri, "wt")).use { it.write(bytes) }
                reply.success(true)
            } else {
                val bytes = requireNotNull(contentResolver.openInputStream(uri)).use { input ->
                    val buffer = ByteArray(1025)
                    var n = 0
                    while (n < buffer.size) {
                        val read = input.read(buffer, n, buffer.size - n)
                        if (read < 0) break
                        check(read > 0)
                        n += read
                    }
                    check(n in 1..1024)
                    buffer.copyOf(n)
                }
                reply.success(bytes)
            }
        } catch (_: Exception) {
            reply.error("document", "File unavailable", null)
        } finally { encryptedFile = null }
    }

    override fun onStop() {
        active?.cancelAuthentication()
        super.onStop()
    }

    override fun configureFlutterEngine(engine: FlutterEngine) {
        super.configureFlutterEngine(engine)
        MethodChannel(engine.dartExecutor.binaryMessenger, "qv/approval").setMethodCallHandler { call, result ->
            try {
                val store = KeyStore.getInstance("AndroidKeyStore").apply { load(null) }
                when (call.method) {
                    "protect" -> {
                        if (call.arguments == true) window.addFlags(WindowManager.LayoutParams.FLAG_SECURE)
                        else window.clearFlags(WindowManager.LayoutParams.FLAG_SECURE)
                        result.success(true)
                    }
                    "saveBackup", "loadBackup" -> {
                        check(documentResult == null)
                        val saving = call.method == "saveBackup"
                        val intent = Intent(if (saving) Intent.ACTION_CREATE_DOCUMENT else Intent.ACTION_OPEN_DOCUMENT)
                        intent.addCategory(Intent.CATEGORY_OPENABLE)
                        intent.type = if (saving) "application/json" else "*/*"
                        if (saving) {
                            encryptedFile = call.arguments as ByteArray
                            intent.putExtra(Intent.EXTRA_TITLE, "QuantumVault-backup.json")
                        }
                        startActivityForResult(intent, if (saving) 8391 else 8392)
                        documentResult = result
                    }
                    "device" -> {
                        if (!store.containsAlias(alias)) {
                            val spec = KeyGenParameterSpec.Builder(alias, KeyProperties.PURPOSE_SIGN)
                                .setAlgorithmParameterSpec(ECGenParameterSpec("secp256r1"))
                                .setDigests(KeyProperties.DIGEST_SHA256)
                                .setUserAuthenticationRequired(true)
                                .setInvalidatedByBiometricEnrollment(true)
                            if (Build.VERSION.SDK_INT >= 30) {
                                spec.setUserAuthenticationParameters(0, KeyProperties.AUTH_BIOMETRIC_STRONG)
                            }
                            KeyPairGenerator.getInstance("EC", "AndroidKeyStore").apply {
                                initialize(spec.build())
                                generateKeyPair()
                            }
                        }
                        result.success(store.getCertificate(alias).publicKey.encoded)
                    }
                    "approve", "recovery" -> {
                        val recovery = call.method == "recovery"
                        check(active == null)
                        val bytes = if (recovery) "QUANTUMVAULT/LOCAL-RECOVERY/V1".toByteArray() else call.arguments as ByteArray
                        val signer = Signature.getInstance("SHA256withECDSA")
                        signer.initSign(store.getKey(alias, null) as PrivateKey)
                        val prompt = BiometricPrompt(this, ContextCompat.getMainExecutor(this),
                            object : BiometricPrompt.AuthenticationCallback() {
                                override fun onAuthenticationError(code: Int, message: CharSequence) {
                                    active = null
                                    result.error("cancel", "Authentication cancelled", null)
                                }
                                override fun onAuthenticationSucceeded(auth: BiometricPrompt.AuthenticationResult) {
                                    active = null
                                    try {
                                        val authorized = requireNotNull(auth.cryptoObject?.signature)
                                        authorized.update(bytes)
                                        result.success(authorized.sign())
                                    } catch (_: Exception) {
                                        result.error("failed", "Approval unavailable", null)
                                    }
                                }
                            })
                        val info = BiometricPrompt.PromptInfo.Builder()
                            .setTitle(if (recovery) "Access wallet recovery" else "Approve reviewed test transfer")
                            .setSubtitle(if (recovery) "Protect your backup and recovery code" else "One signature • Test network only")
                            .setAllowedAuthenticators(BIOMETRIC_STRONG)
                            .setNegativeButtonText("Cancel").build()
                        active = prompt
                        prompt.authenticate(info, BiometricPrompt.CryptoObject(signer))
                    }
                    else -> result.notImplemented()
                }
            } catch (_: Exception) {
                active = null
                result.error("unavailable", "Strong biometric required", null)
            }
        }
    }
}


