package expo.modules.tsynapsenative.push

import android.content.Intent
import expo.modules.tsynapsenative.logFailure

internal fun Intent.readableText(name: String): String? = try {
  getCharSequenceExtra(name)?.toString()
} catch (failure: RuntimeException) {
  logFailure("reading what opened the app", failure)
  null
}
