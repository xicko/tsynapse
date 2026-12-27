package expo.modules.tsynapsenative.push

import android.util.Base64
import expo.modules.tsynapsenative.storage.ServiceSettings
import java.nio.ByteBuffer
import java.security.MessageDigest
import java.security.SecureRandom
import javax.crypto.Mac
import javax.crypto.spec.SecretKeySpec

private const val FIELD = "seal"
private const val ALGORITHM = "HmacSHA256"
private const val KEY_SIZE = 32

internal class PushSeal(private val settings: ServiceSettings) {
  val isAgreed: Boolean
    get() = settings.pushSealKey != null

  fun keyToAgreeOn(): ByteArray =
    settings.pushSealKey ?: ByteArray(KEY_SIZE).also(SecureRandom()::nextBytes)

  fun fits(data: Map<String, String>): Boolean {
    val key = settings.pushSealKey ?: return true
    val seal = data[FIELD] ?: return false
    return MessageDigest.isEqual(seal.toByteArray(), sealOf(key, data).toByteArray())
  }
}

internal fun sealOf(key: ByteArray, data: Map<String, String>): String {
  val seal = Mac.getInstance(ALGORITHM).apply { init(SecretKeySpec(key, ALGORITHM)) }
  data.filterKeys { it != FIELD }.toSortedMap().forEach { (name, value) ->
    for (part in listOf(name.toByteArray(), value.toByteArray())) {
      seal.update(ByteBuffer.allocate(Int.SIZE_BYTES).putInt(part.size).array())
      seal.update(part)
    }
  }
  return Base64.encodeToString(seal.doFinal(), Base64.URL_SAFE or Base64.NO_PADDING or Base64.NO_WRAP)
}
