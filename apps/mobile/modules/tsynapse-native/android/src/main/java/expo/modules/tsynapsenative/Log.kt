package expo.modules.tsynapsenative

import android.util.Log

private const val TAG = "tsynapse"

internal fun logInfo(message: String) {
  Log.i(TAG, message)
}

internal fun logFailure(action: String, cause: Throwable) {
  Log.w(TAG, "$action failed: ${cause.javaClass.simpleName}")
}

internal fun tryTo(action: String, work: () -> Unit) {
  try {
    work()
  } catch (failure: RuntimeException) {
    logFailure(action, failure)
  }
}
