package expo.modules.tsynapsenative.inuse

import android.app.KeyguardManager
import android.content.BroadcastReceiver
import android.content.Context
import android.content.Intent
import android.content.IntentFilter
import android.os.PowerManager
import androidx.core.content.ContextCompat
import expo.modules.tsynapsenative.inBackground
import kotlinx.coroutines.Job
import kotlinx.coroutines.withTimeoutOrNull

private const val TIME_FOR_A_LAST_WORD = 8_000L

internal class PhoneScreen(private val context: Context) {
  private val power = context.getSystemService(PowerManager::class.java)
  private val keyguard = context.getSystemService(KeyguardManager::class.java)
  private var news: News? = null

  val isOn: Boolean
    get() = power?.isInteractive == true

  val isInUse: Boolean
    get() = isOn && keyguard?.isKeyguardLocked == false

  fun follow(changed: () -> Job) {
    if (news != null) return
    news = News(changed).also {
      ContextCompat.registerReceiver(context, it, screenNews, ContextCompat.RECEIVER_NOT_EXPORTED)
    }
  }

  fun leave() {
    news?.let(context::unregisterReceiver)
    news = null
  }

  private class News(private val changed: () -> Job) : BroadcastReceiver() {
    override fun onReceive(context: Context, intent: Intent) {
      val telling = changed()
      if (intent.action != Intent.ACTION_SCREEN_OFF) return
      inBackground("saying that nobody uses the phone") {
        withTimeoutOrNull(TIME_FOR_A_LAST_WORD) { telling.join() }
      }
    }
  }

  private companion object {
    val screenNews = IntentFilter().apply {
      addAction(Intent.ACTION_SCREEN_ON)
      addAction(Intent.ACTION_SCREEN_OFF)
      addAction(Intent.ACTION_USER_PRESENT)
    }
  }
}
