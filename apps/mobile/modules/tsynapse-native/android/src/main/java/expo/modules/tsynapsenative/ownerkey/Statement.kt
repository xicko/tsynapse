package expo.modules.tsynapsenative.ownerkey

import android.util.Base64
import expo.modules.kotlin.records.Field
import expo.modules.kotlin.records.Record
import java.io.ByteArrayOutputStream
import java.io.DataOutputStream
import java.security.MessageDigest

private const val PURPOSE = "tsynapse: the owner agrees to this action, version 1"
private const val CODE_SIZE = 10
private const val CODE_GROUP = 4

internal class Statement(
  @Field val action: String = "",
  @Field val subject: String = "",
  @Field val about: String = "",
  @Field val computer: String = "",
  @Field val computerName: String = "",
  @Field val number: String = "",
  @Field val until: Long = 0,
) : Record {
  fun signedBytes(): ByteArray {
    val signed = ByteArrayOutputStream()
    val parts = listOf(PURPOSE, action, subject, about, computer, computerName).map(String::toByteArray) +
      Base64.decode(number, Base64.DEFAULT) + until.toString().toByteArray()
    DataOutputStream(signed).use { out ->
      parts.forEach {
        out.writeInt(it.size)
        out.write(it)
      }
    }
    return signed.toByteArray()
  }
}

internal fun codeOf(publicKey: ByteArray): String = MessageDigest.getInstance("SHA-256")
  .digest(publicKey)
  .take(CODE_SIZE)
  .joinToString("") { "%02x".format(it) }
  .chunked(CODE_GROUP)
  .joinToString(" ")
