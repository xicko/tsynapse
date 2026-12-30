package expo.modules.tsynapsenative.testing

import android.security.keystore.KeyInfo
import org.robolectric.shadow.api.Shadow
import org.robolectric.util.ReflectionHelpers
import java.io.InputStream
import java.io.OutputStream
import java.security.Key
import java.security.KeyFactorySpi
import java.security.KeyPair
import java.security.KeyPairGenerator
import java.security.KeyStoreSpi
import java.security.PrivateKey
import java.security.Provider
import java.security.PublicKey
import java.security.SecureRandom
import java.security.Security
import java.security.cert.Certificate
import java.security.spec.AlgorithmParameterSpec
import java.security.spec.KeySpec
import java.util.Collections
import java.util.Date
import java.util.Enumeration

private const val NAME = "AndroidKeyStore"
private const val KEPT_AS = "owner-key"

internal class FakeKeyStore(private val level: Int) : Provider(NAME, 1.0, "Keys of a phone that is not there") {
  val kept = mutableMapOf<String, PrivateKey>()

  init {
    offer("KeyStore", NAME) { Entries() }
    offer("KeyPairGenerator", "EC") { Generator() }
    offer("KeyFactory", "EC") { Factory() }
  }

  fun use(work: () -> Unit) {
    Security.addProvider(this)
    try {
      work()
    } finally {
      Security.removeProvider(NAME)
    }
  }

  private fun offer(type: String, algorithm: String, make: () -> Any) = putService(
    object : Service(this, type, algorithm, FakeKeyStore::class.java.name, null, null) {
      override fun newInstance(parameter: Any?): Any = make()
    },
  )

  private inner class Generator : KeyPairGenerator("EC") {
    override fun initialize(rules: AlgorithmParameterSpec, random: SecureRandom?) = Unit

    override fun generateKeyPair(): KeyPair =
      getInstance("EC", "BC").generateKeyPair().also { kept[KEPT_AS] = it.private }
  }

  private inner class Factory : KeyFactorySpi() {
    override fun <T : KeySpec> engineGetKeySpec(key: Key, kind: Class<T>): T = kind.cast(
      Shadow.newInstanceOf(KeyInfo::class.java).also { ReflectionHelpers.setField(it, "mSecurityLevel", level) },
    )!!

    override fun engineGeneratePublic(spec: KeySpec): PublicKey = error("not asked")

    override fun engineGeneratePrivate(spec: KeySpec): PrivateKey = error("not asked")

    override fun engineTranslateKey(key: Key): Key = error("not asked")
  }

  private inner class Entries : KeyStoreSpi() {
    override fun engineLoad(from: InputStream?, password: CharArray?) = Unit

    override fun engineGetKey(alias: String, password: CharArray?): Key? = kept[alias]

    override fun engineDeleteEntry(alias: String) {
      kept.remove(alias)
    }

    override fun engineAliases(): Enumeration<String> = Collections.enumeration(kept.keys)

    override fun engineContainsAlias(alias: String) = alias in kept

    override fun engineSize() = kept.size

    override fun engineIsKeyEntry(alias: String) = alias in kept

    override fun engineIsCertificateEntry(alias: String) = false

    override fun engineGetCertificate(alias: String): Certificate? = null

    override fun engineGetCertificateChain(alias: String): Array<Certificate>? = null

    override fun engineGetCertificateAlias(certificate: Certificate): String? = null

    override fun engineGetCreationDate(alias: String): Date? = null

    override fun engineSetKeyEntry(alias: String, key: Key, password: CharArray?, chain: Array<Certificate>?) =
      error("not asked")

    override fun engineSetKeyEntry(alias: String, key: ByteArray, chain: Array<Certificate>?) = error("not asked")

    override fun engineSetCertificateEntry(alias: String, certificate: Certificate) = error("not asked")

    override fun engineStore(into: OutputStream?, password: CharArray?) = Unit
  }
}
