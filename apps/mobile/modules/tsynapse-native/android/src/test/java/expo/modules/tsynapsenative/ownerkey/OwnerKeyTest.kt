package expo.modules.tsynapsenative.ownerkey

import android.hardware.biometrics.BiometricManager.Authenticators
import android.hardware.biometrics.BiometricPrompt
import android.security.keystore.KeyProperties
import android.util.Base64
import expo.modules.tsynapsenative.testing.FakeKeyStore
import expo.modules.tsynapsenative.testing.context
import org.json.JSONObject
import org.junit.Assert.assertArrayEquals
import org.junit.Assert.assertEquals
import org.junit.Assert.assertTrue
import org.junit.Test
import org.junit.runner.RunWith
import org.robolectric.RobolectricTestRunner
import java.io.File
import java.security.KeyFactory
import java.security.Signature
import java.security.spec.ECGenParameterSpec
import java.security.spec.X509EncodedKeySpec

@RunWith(RobolectricTestRunner::class)
class OwnerKeyTest {
  private val example = JSONObject(File("../../../../../server/internal/ownerkey/testdata/signed.json").readText())
  private val publicKey = Base64.decode(example.getString("publicKey"), Base64.DEFAULT)
  private val statement = example.getJSONObject("statement").let {
    Statement(
      action = it.getString("action"),
      subject = it.getString("subject"),
      about = it.getString("about"),
      computer = it.getString("computer"),
      computerName = it.getString("computerName"),
      number = it.getString("number"),
      until = it.getLong("until"),
    )
  }

  @Test
  fun `the phone signs what the computer checks`() {
    assertEquals(example.getString("signedBytes"), statement.signedBytes().joinToString("") { "%02x".format(it) })
    val isTrue = Signature.getInstance("SHA256withECDSA").run {
      initVerify(KeyFactory.getInstance("EC").generatePublic(X509EncodedKeySpec(publicKey)))
      update(statement.signedBytes())
      verify(Base64.decode(example.getString("signature"), Base64.DEFAULT))
    }
    assertTrue(isTrue)
  }

  @Test
  fun `the phone shows the code that the computer shows`() {
    assertEquals(example.getString("code"), codeOf(publicKey))
  }

  @Test
  fun `Android shows the words that are signed`() {
    val prompt = promptFor(context, statement, "Cancel") {}
    assertEquals(statement.computerName, prompt.title)
    assertEquals(statement.about, prompt.description)
    assertEquals("Cancel", prompt.negativeButtonText)
    assertEquals(Authenticators.BIOMETRIC_STRONG, prompt.allowedAuthenticators)
  }

  @Test
  fun `each use needs a fingerprint, no PIN is enough, and a new fingerprint ends the key`() {
    val rules = rulesOfTheKey()
    assertTrue(rules.isUserAuthenticationRequired)
    assertEquals(0, rules.userAuthenticationValidityDurationSeconds)
    assertEquals(KeyProperties.AUTH_BIOMETRIC_STRONG, rules.userAuthenticationType)
    assertTrue(rules.isInvalidatedByBiometricEnrollment)
    assertEquals(KeyProperties.PURPOSE_SIGN, rules.purposes)
    assertArrayEquals(arrayOf(KeyProperties.DIGEST_SHA256), rules.digests)
    assertEquals("secp256r1", (rules.algorithmParameterSpec as ECGenParameterSpec).name)
  }

  @Test
  fun `a key that does not lie in the hardware of the phone is not kept`() {
    for ((level, isKept) in mapOf(
      KeyProperties.SECURITY_LEVEL_STRONGBOX to true,
      KeyProperties.SECURITY_LEVEL_TRUSTED_ENVIRONMENT to true,
      KeyProperties.SECURITY_LEVEL_UNKNOWN_SECURE to false,
      KeyProperties.SECURITY_LEVEL_SOFTWARE to false,
      KeyProperties.SECURITY_LEVEL_UNKNOWN to false,
    )) {
      val phone = FakeKeyStore(level)
      phone.use { assertEquals("level $level", isKept, OwnerKey().create()) }
      assertEquals("level $level", if (isKept) 1 else 0, phone.kept.size)
    }
  }

  @Test
  fun `too many wrong fingers are told apart from a no`() {
    val answers = mutableListOf<Recognition>()
    val prompt = listener(answers::add)
    prompt.onAuthenticationError(BiometricPrompt.BIOMETRIC_ERROR_LOCKOUT, null)
    prompt.onAuthenticationError(BiometricPrompt.BIOMETRIC_ERROR_USER_CANCELED, null)
    prompt.onAuthenticationFailed()
    assertEquals(listOf(Recognition.Blocked, Recognition.Cancelled), answers)
  }
}
