package expo.modules.tsynapsenative.tags

import android.app.Activity
import android.app.KeyguardManager
import android.content.Intent
import android.hardware.biometrics.BiometricManager.Authenticators.BIOMETRIC_WEAK
import android.hardware.biometrics.BiometricManager.Authenticators.DEVICE_CREDENTIAL
import android.hardware.biometrics.BiometricPrompt
import android.nfc.NdefMessage
import android.nfc.NfcAdapter
import android.os.Build
import android.os.Bundle
import android.os.CancellationSignal
import android.view.HapticFeedbackConstants
import android.view.View
import android.widget.TextView
import androidx.annotation.RequiresApi
import androidx.core.content.IntentCompat
import expo.modules.tsynapsenative.R
import expo.modules.tsynapsenative.Services
import expo.modules.tsynapsenative.hub.HubReply
import kotlinx.coroutines.CoroutineScope
import kotlinx.coroutines.Dispatchers
import kotlinx.coroutines.Job
import kotlinx.coroutines.SupervisorJob
import kotlinx.coroutines.cancel
import kotlinx.coroutines.delay
import kotlinx.coroutines.launch
import kotlinx.coroutines.suspendCancellableCoroutine
import kotlin.coroutines.resume

private const val READING_TIME = 2_500L
private const val LONG_READING_TIME = 5_000L

internal class TagActivity : Activity() {
  private val services by lazy { Services.of(this) }
  private val scope = CoroutineScope(SupervisorJob() + Dispatchers.Main.immediate)
  private var tapped: String? = null
  private var work: Job? = null

  override fun onCreate(savedInstanceState: Bundle?) {
    super.onCreate(savedInstanceState)
    setContentView(R.layout.tsynapse_tag)
    findViewById<View>(R.id.tsynapse_tag).setOnClickListener { finish() }
    if (savedInstanceState == null) take(intent) else finish()
  }

  override fun onNewIntent(intent: Intent) {
    super.onNewIntent(intent)
    take(intent)
  }

  override fun onDestroy() {
    super.onDestroy()
    scope.cancel()
  }

  private fun take(intent: Intent) {
    val code = codeOf(intent)
    if (code == null || getSystemService(KeyguardManager::class.java).isDeviceLocked) return finish()
    if (code == tapped) return
    tapped = code
    work?.cancel()
    work = scope.launch { tap(code) }
  }

  private fun codeOf(intent: Intent): String? {
    if (intent.action != NfcAdapter.ACTION_NDEF_DISCOVERED) return null
    val messages =
      IntentCompat.getParcelableArrayExtra(intent, NfcAdapter.EXTRA_NDEF_MESSAGES, NdefMessage::class.java)
    return codeIn(messages?.firstOrNull() as? NdefMessage)
  }

  private suspend fun tap(code: String) {
    if (services.settings.hubUrl == null) return end(getString(R.string.tsynapse_widget_no_hub), isDone = false)
    say(getString(R.string.tsynapse_tag_asking), isWorking = true)
    val reply = services.tags.tap(code, isLocked = !services.appLock.isOpen)
    if (reply !is HubReply.Given || !reply.value.needsOwner) return tell(reply)
    say(reply.value.message, isWorking = false)
    if (!isOwner(reply.value.message)) return end(getString(R.string.tsynapse_tag_not_unlocked), isDone = false)
    say(getString(R.string.tsynapse_tag_asking), isWorking = true)
    tell(services.tags.tap(code, isLocked = false))
  }

  private suspend fun tell(reply: HubReply<Tap>) = when (reply) {
    is HubReply.Given -> end(reply.value.message, reply.value.isDone)
    is HubReply.Refused -> end(reasonOf(reply), isDone = false)
    HubReply.Away -> end(getString(R.string.tsynapse_tag_away), isDone = false)
  }

  private fun reasonOf(refusal: HubReply.Refused): String = when {
    refusal.isFromHubWithoutTags -> getString(R.string.tsynapse_tag_old_hub)
    refusal.detail == null -> getString(R.string.tsynapse_tag_refused)
    else -> getString(R.string.tsynapse_tag_refused_because, refusal.detail)
  }

  private suspend fun end(message: String, isDone: Boolean) {
    say(message, isWorking = false)
    if (!isDone) tapped = null
    if (Build.VERSION.SDK_INT >= Build.VERSION_CODES.R) {
      val feeling = if (isDone) HapticFeedbackConstants.CONFIRM else HapticFeedbackConstants.REJECT
      window.decorView.performHapticFeedback(feeling)
    }
    delay(if (isDone) READING_TIME else LONG_READING_TIME)
    finish()
  }

  private fun say(message: String, isWorking: Boolean) {
    findViewById<TextView>(R.id.tsynapse_tag_message).text = message
    findViewById<View>(R.id.tsynapse_tag_working).visibility = if (isWorking) View.VISIBLE else View.GONE
  }

  private suspend fun isOwner(title: String): Boolean = when {
    !getSystemService(KeyguardManager::class.java).isDeviceSecure -> true
    Build.VERSION.SDK_INT >= Build.VERSION_CODES.R -> recognise(title)
    else -> false
  }

  @RequiresApi(Build.VERSION_CODES.R)
  private suspend fun recognise(title: String): Boolean = suspendCancellableCoroutine { waiting ->
    val signal = CancellationSignal()
    waiting.invokeOnCancellation { signal.cancel() }
    BiometricPrompt.Builder(this)
      .setTitle(title)
      .setAllowedAuthenticators(BIOMETRIC_WEAK or DEVICE_CREDENTIAL)
      .build()
      .authenticate(signal, mainExecutor, object : BiometricPrompt.AuthenticationCallback() {
        override fun onAuthenticationSucceeded(result: BiometricPrompt.AuthenticationResult) {
          if (waiting.isActive) waiting.resume(true)
        }

        override fun onAuthenticationError(errorCode: Int, errString: CharSequence) {
          if (waiting.isActive) waiting.resume(false)
        }
      })
  }
}
