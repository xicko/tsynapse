package expo.modules.tsynapsenative.tags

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
import androidx.annotation.RequiresApi
import androidx.core.content.IntentCompat
import expo.modules.tsynapsenative.CardActivity
import expo.modules.tsynapsenative.R
import expo.modules.tsynapsenative.hub.HubReply
import kotlinx.coroutines.Job
import kotlinx.coroutines.launch
import kotlinx.coroutines.suspendCancellableCoroutine
import kotlin.coroutines.resume

internal class TagActivity : CardActivity() {
  private var tapped: String? = null
  private var work: Job? = null

  override fun onCreate(savedInstanceState: Bundle?) {
    super.onCreate(savedInstanceState)
    if (savedInstanceState == null) take(intent) else finish()
  }

  override fun onNewIntent(intent: Intent) {
    super.onNewIntent(intent)
    take(intent)
  }

  private fun take(intent: Intent) {
    val code = codeOf(intent)
    if (code == null || isPhoneLocked) return finish()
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
    if (services.settings.hubUrl == null) return fail(getString(R.string.tsynapse_widget_no_hub))
    say(getString(R.string.tsynapse_tag_asking), isWorking = true)
    val reply = services.tags.tap(code, isLocked = !services.appLock.isOpen)
    if (reply !is HubReply.Given || !reply.value.needsOwner) return tell(reply)
    say(reply.value.message, isWorking = false)
    if (!isOwner(reply.value.message)) return fail(getString(R.string.tsynapse_tag_not_unlocked))
    say(getString(R.string.tsynapse_tag_asking), isWorking = true)
    tell(services.tags.tap(code, isLocked = false))
  }

  private suspend fun tell(reply: HubReply<Tap>) = when (reply) {
    is HubReply.Given -> if (reply.value.isDone) end(reply.value.message, isDone = true) else fail(reply.value.message)
    is HubReply.Refused -> fail(reasonOf(reply))
    HubReply.Away -> fail(getString(R.string.tsynapse_tag_away))
  }

  private suspend fun fail(message: String) {
    tapped = null
    end(message, isDone = false)
  }

  private fun reasonOf(refusal: HubReply.Refused): String = when {
    refusal.isFromHubWithoutTags -> getString(R.string.tsynapse_tag_old_hub)
    refusal.detail == null -> getString(R.string.tsynapse_tag_refused)
    else -> getString(R.string.tsynapse_tag_refused_because, refusal.detail)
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
      .authenticate(
        signal,
        mainExecutor,
        object : BiometricPrompt.AuthenticationCallback() {
          override fun onAuthenticationSucceeded(result: BiometricPrompt.AuthenticationResult) {
            if (waiting.isActive) waiting.resume(true)
          }

          override fun onAuthenticationError(errorCode: Int, errString: CharSequence) {
            if (waiting.isActive) waiting.resume(false)
          }
        },
      )
  }
}
