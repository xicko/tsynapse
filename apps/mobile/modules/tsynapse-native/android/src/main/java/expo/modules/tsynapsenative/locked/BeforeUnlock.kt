package expo.modules.tsynapsenative.locked

import android.app.Activity
import android.content.BroadcastReceiver
import android.content.Context
import android.content.Intent
import android.os.UserManager
import com.google.android.gms.cloudmessaging.CloudMessage
import com.google.android.gms.cloudmessaging.CloudMessagingReceiver
import expo.modules.tsynapsenative.inBackground

internal const val BEFORE_UNLOCK = "beforeUnlock"
private val turn = Any()

internal class BeforeUnlock(private val context: Context, private val now: () -> Long = System::currentTimeMillis) {
  private val mark = WaitingMark(context)
  private val line = WaitingLine(context)

  private val isLocked: Boolean
    get() = !context.getSystemService(UserManager::class.java).isUserUnlocked

  fun phoneStarted() = whileLocked {
    if (mark.somethingWaits(now())) line.show(aloud = false)
  }

  fun heard(word: String?) = whileLocked {
    when (word) {
      "aloud" -> if (mark.ringsForTheFirstTime()) line.show(aloud = true) else showQuietly()
      "quietly" -> showQuietly()
      "nothing" -> if (!mark.somethingWaits(now())) line.hide()
    }
  }

  private fun showQuietly() {
    if (!line.isShown) line.show(aloud = false)
  }

  private fun whileLocked(work: () -> Unit) = synchronized(turn) {
    if (isLocked) {
      work()
      if (!isLocked) line.hide()
    }
  }
}

internal class LockedStart : BroadcastReceiver() {
  override fun onReceive(context: Context, intent: Intent) {
    if (intent.action != Intent.ACTION_LOCKED_BOOT_COMPLETED) return
    inBackground("saying that something waits") { BeforeUnlock(context).phoneStarted() }
  }
}

internal class LockedMessage : CloudMessagingReceiver() {
  override fun onMessageReceive(context: Context, message: CloudMessage): Int {
    BeforeUnlock(context).heard(message.data[BEFORE_UNLOCK])
    return Activity.RESULT_OK
  }
}
