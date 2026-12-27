package expo.modules.tsynapsenative.clipboard

import android.content.Intent
import android.os.Bundle
import expo.modules.tsynapsenative.R
import expo.modules.tsynapsenative.push.readableText
import expo.modules.tsynapsenative.wasCut

internal class CopyToOthers : SendingActivity() {
  override fun onCreate(savedInstanceState: Bundle?) {
    super.onCreate(savedInstanceState)
    val isAsked = intent.action == Intent.ACTION_PROCESS_TEXT && savedInstanceState == null
    if (!isAsked || isPhoneLocked) return finish()
    val text = intent.readableText(Intent.EXTRA_PROCESS_TEXT)
    send(Copied.of(text, isCut = text != null && wasCut(text)))
  }

  override suspend fun waitUntilAllowed(text: String) {
    val app = whoAsks()
    if (app != null && isTrusted(app)) return
    val question = if (app == null) getString(R.string.tsynapse_send_from_unknown) else getString(R.string.tsynapse_send_from, app.name)
    val always = waitForYes(
      question,
      yes = getString(R.string.tsynapse_send_yes),
      beginning = beginningOf(text),
      always = app?.let { getString(R.string.tsynapse_send_always, it.name) },
    )
    if (app != null && always) services.clipboard.trustedApps.trust(app)
  }

  private fun isTrusted(app: CallingApp) = app.packageName == packageName || services.clipboard.trustedApps.trusts(app)
}
