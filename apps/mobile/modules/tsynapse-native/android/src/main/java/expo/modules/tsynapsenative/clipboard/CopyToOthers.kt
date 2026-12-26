package expo.modules.tsynapsenative.clipboard

import android.content.Intent
import android.os.Bundle
import expo.modules.tsynapsenative.push.readableText

internal class CopyToOthers : SendingActivity() {
  override fun onCreate(savedInstanceState: Bundle?) {
    super.onCreate(savedInstanceState)
    val isAsked = intent.action == Intent.ACTION_PROCESS_TEXT && savedInstanceState == null
    if (!isAsked || isPhoneLocked) return finish()
    send(Copied.of(intent.readableText(Intent.EXTRA_PROCESS_TEXT)))
  }
}
