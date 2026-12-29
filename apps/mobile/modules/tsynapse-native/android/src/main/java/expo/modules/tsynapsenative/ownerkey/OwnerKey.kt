package expo.modules.tsynapsenative.ownerkey

import android.os.Build
import android.security.keystore.KeyGenParameterSpec
import android.security.keystore.KeyInfo
import android.security.keystore.KeyProperties
import androidx.annotation.RequiresApi
import java.security.InvalidKeyException
import java.security.KeyFactory
import java.security.KeyPairGenerator
import java.security.KeyStore
import java.security.PrivateKey
import java.security.Signature
import java.security.UnrecoverableKeyException
import java.security.spec.ECGenParameterSpec

private const val STORE = "AndroidKeyStore"
private const val ALIAS = "owner-key"

@RequiresApi(Build.VERSION_CODES.S)
internal fun rulesOfTheKey(): KeyGenParameterSpec =
  KeyGenParameterSpec.Builder(ALIAS, KeyProperties.PURPOSE_SIGN)
    .setAlgorithmParameterSpec(ECGenParameterSpec("secp256r1"))
    .setDigests(KeyProperties.DIGEST_SHA256)
    .setUserAuthenticationRequired(true)
    .setUserAuthenticationParameters(0, KeyProperties.AUTH_BIOMETRIC_STRONG)
    .setInvalidatedByBiometricEnrollment(true)
    .build()

@RequiresApi(Build.VERSION_CODES.S)
internal class OwnerKey {
  private val store = KeyStore.getInstance(STORE).apply { load(null) }

  fun publicKey(): ByteArray? = store.getCertificate(ALIAS)?.publicKey?.encoded

  fun create(): Boolean {
    val pair = KeyPairGenerator.getInstance(KeyProperties.KEY_ALGORITHM_EC, STORE)
      .apply { initialize(rulesOfTheKey()) }
      .generateKeyPair()
    if (liesInHardware(pair.private)) return true
    store.deleteEntry(ALIAS)
    return false
  }

  fun signature(): Signature? = try {
    (store.getKey(ALIAS, null) as? PrivateKey)?.let { key ->
      Signature.getInstance("SHA256withECDSA").apply { initSign(key) }
    }
  } catch (_: InvalidKeyException) {
    null
  } catch (_: UnrecoverableKeyException) {
    null
  }

  private fun liesInHardware(key: PrivateKey): Boolean {
    val level = KeyFactory.getInstance(key.algorithm, STORE).getKeySpec(key, KeyInfo::class.java).securityLevel
    return level == KeyProperties.SECURITY_LEVEL_TRUSTED_ENVIRONMENT || level == KeyProperties.SECURITY_LEVEL_STRONGBOX
  }
}
