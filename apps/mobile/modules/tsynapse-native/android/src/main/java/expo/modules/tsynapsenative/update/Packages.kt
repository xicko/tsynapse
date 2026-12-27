package expo.modules.tsynapsenative.update

import android.content.Context
import android.content.pm.ApplicationInfo
import android.content.pm.PackageInfo
import android.content.pm.PackageManager
import android.content.pm.Signature
import android.os.Build
import androidx.core.content.pm.PackageInfoCompat
import expo.modules.tsynapsenative.logFailure
import expo.modules.tsynapsenative.transfers.hex
import expo.modules.tsynapsenative.transfers.sha256
import java.io.File
import java.security.cert.CertificateException
import java.security.cert.CertificateFactory
import java.security.cert.X509Certificate

private const val KNOWN_TO_EVERYBODY = "CN=Android Debug"

internal data class AppIdentity(
  val packageName: String,
  val versionCode: Long,
  val versionName: String,
  val certificates: Set<String>,
  val isTestBuild: Boolean = false,
  val cameAt: Long = 0,
)

internal interface Packages {
  fun installed(): AppIdentity

  fun read(apk: File): AppIdentity?
}

internal class PhonePackages(private val context: Context) : Packages {
  private val packages: PackageManager = context.packageManager

  private val withSigners =
    PackageManager.GET_SIGNATURES or
      if (Build.VERSION.SDK_INT >= Build.VERSION_CODES.P) PackageManager.GET_SIGNING_CERTIFICATES else 0

  override fun installed(): AppIdentity = identityOf(packages.getPackageInfo(context.packageName, withSigners))

  override fun read(apk: File): AppIdentity? = try {
    packages.getPackageArchiveInfo(apk.path, withSigners)?.let(::identityOf)
  } catch (failure: RuntimeException) {
    logFailure("reading the new app", failure)
    null
  }

  private fun identityOf(info: PackageInfo): AppIdentity {
    val signers = signersOf(info)
    val flags = info.applicationInfo?.flags ?: 0
    return AppIdentity(
      packageName = info.packageName,
      versionCode = PackageInfoCompat.getLongVersionCode(info),
      versionName = info.versionName.orEmpty(),
      certificates = signers.map { sha256().apply { update(it.toByteArray()) }.hex() }.toSet(),
      isTestBuild = flags and ApplicationInfo.FLAG_DEBUGGABLE != 0 || signers.any(::isKnownToEverybody),
      cameAt = info.lastUpdateTime,
    )
  }

  private fun signersOf(info: PackageInfo): List<Signature> {
    if (Build.VERSION.SDK_INT >= Build.VERSION_CODES.P) {
      info.signingInfo?.apkContentsSigners?.takeIf { it.isNotEmpty() }?.let { return it.toList() }
    }
    return info.signatures.orEmpty().filterNotNull()
  }

  private fun isKnownToEverybody(signer: Signature): Boolean = try {
    val certificate = CertificateFactory.getInstance("X.509").generateCertificate(signer.toByteArray().inputStream())
    KNOWN_TO_EVERYBODY in (certificate as X509Certificate).subjectX500Principal.name
  } catch (failure: CertificateException) {
    logFailure("reading the certificate of the app", failure)
    false
  }
}
