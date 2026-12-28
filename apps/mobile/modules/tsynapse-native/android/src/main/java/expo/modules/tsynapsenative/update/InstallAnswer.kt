package expo.modules.tsynapsenative.update

import android.content.BroadcastReceiver
import android.content.Context
import android.content.Intent
import android.content.pm.PackageInstaller
import expo.modules.tsynapsenative.Services

private const val RELEASE = "release"
private const val SHA256 = "sha256"

internal data class InstallResult(
  val status: Int,
  val release: String,
  val sha256: String,
  val message: String? = null,
  val confirmation: Intent? = null,
)

internal class InstallAnswer : BroadcastReceiver() {
  override fun onReceive(context: Context, intent: Intent) {
    val answer = InstallResult(
      status = intent.getIntExtra(PackageInstaller.EXTRA_STATUS, PackageInstaller.STATUS_FAILURE),
      release = intent.getStringExtra(RELEASE).orEmpty(),
      sha256 = intent.getStringExtra(SHA256).orEmpty(),
      message = intent.getStringExtra(PackageInstaller.EXTRA_STATUS_MESSAGE),
      confirmation = confirmationIn(intent),
    )
    Services.of(context).updates.androidAnswered(answer)
  }

  companion object {
    fun intent(context: Context, offer: OfferedApp): Intent = Intent(context, InstallAnswer::class.java)
      .putExtra(RELEASE, offer.release)
      .putExtra(SHA256, offer.sha256)
  }
}
