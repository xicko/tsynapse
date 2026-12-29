package expo.modules.tsynapsenative.ownerkey

import android.app.Activity
import android.hardware.biometrics.BiometricManager.Authenticators
import android.hardware.biometrics.BiometricPrompt
import android.os.Build
import android.os.CancellationSignal
import androidx.annotation.RequiresApi
import expo.modules.kotlin.records.Field
import expo.modules.kotlin.records.Record
import kotlinx.coroutines.suspendCancellableCoroutine
import java.security.Signature
import kotlin.coroutines.resume

internal class PromptWords(
  @Field val title: String = "",
  @Field val description: String = "",
  @Field val cancel: String = "",
) : Record

internal sealed interface Recognition {
  class Owner(val signature: Signature) : Recognition

  data object Cancelled : Recognition

  data object Blocked : Recognition
}

@RequiresApi(Build.VERSION_CODES.S)
internal suspend fun askForFingerprint(activity: Activity, words: PromptWords, signature: Signature): Recognition =
  suspendCancellableCoroutine { waiting ->
    val end = CancellationSignal()
    waiting.invokeOnCancellation { end.cancel() }
    val answer = { recognition: Recognition -> if (waiting.isActive) waiting.resume(recognition) }
    BiometricPrompt.Builder(activity)
      .setTitle(words.title)
      .setDescription(words.description)
      .setAllowedAuthenticators(Authenticators.BIOMETRIC_STRONG)
      .setConfirmationRequired(true)
      .setNegativeButton(words.cancel, activity.mainExecutor) { _, _ -> answer(Recognition.Cancelled) }
      .build()
      .authenticate(BiometricPrompt.CryptoObject(signature), end, activity.mainExecutor, listener(answer))
  }

@RequiresApi(Build.VERSION_CODES.S)
internal fun listener(answer: (Recognition) -> Unit) = object : BiometricPrompt.AuthenticationCallback() {
  override fun onAuthenticationSucceeded(result: BiometricPrompt.AuthenticationResult) {
    answer(result.cryptoObject?.signature?.let(Recognition::Owner) ?: Recognition.Cancelled)
  }

  override fun onAuthenticationError(code: Int, message: CharSequence?) {
    val isBlocked = code == BiometricPrompt.BIOMETRIC_ERROR_LOCKOUT ||
      code == BiometricPrompt.BIOMETRIC_ERROR_LOCKOUT_PERMANENT
    answer(if (isBlocked) Recognition.Blocked else Recognition.Cancelled)
  }
}
