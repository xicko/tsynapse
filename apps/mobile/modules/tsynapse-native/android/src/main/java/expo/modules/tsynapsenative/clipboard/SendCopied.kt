package expo.modules.tsynapsenative.clipboard

import android.os.Bundle

internal class SendCopied : SendingActivity() {
  private var hasRead = false

  override fun onCreate(savedInstanceState: Bundle?) {
    super.onCreate(savedInstanceState)
    if (savedInstanceState != null || isPhoneLocked) finish()
  }

  override fun onWindowFocusChanged(hasFocus: Boolean) {
    super.onWindowFocusChanged(hasFocus)
    if (!hasFocus || hasRead || isFinishing) return
    hasRead = true
    send(readCopied(this))
  }
}
