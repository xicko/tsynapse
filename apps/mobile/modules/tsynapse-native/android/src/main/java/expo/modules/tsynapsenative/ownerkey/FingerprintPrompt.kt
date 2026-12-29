package expo.modules.tsynapsenative.ownerkey

import android.app.Activity
import android.content.Context
import android.hardware.biometrics.BiometricManager.Authenticators
import android.hardware.biometrics.BiometricPrompt
import android.os.Build
import android.os.CancellationSignal
import androidx.annotation.RequiresApi
import kotlinx.coroutines.suspendCancellableCoroutine
import java.security.Signature
import kotlin.coroutines.resume

internal sealed interface Recognition {
  class Owner(val signature: Signature) : Recognition

  data object Cancelled : Recognition

  data object Blocked : Recognition
}

@RequiresApi(Build.VERSION_CODES.S)
internal fun promptFor(context: Context, statement: Statement, cancel: String, onCancel: () -> Unit): BiometricPrompt =
  BiometricPrompt.Builder(context)
    .setTitle(statement.computerName)
    .setDescription(statement.about)
    .setAllowedAuthenticators(Authenticators.BIOMETRIC_STRONG)
    .setConfirmationRequired(true)
    .setNegativeButton(cancel, context.mainExecutor) { _, _ -> onCancel() }
    .build()

@RequiresApi(Build.VERSION_CODES.S)
internal suspend fun askForFingerprint(
  activity: Activity,
  statement: Statement,
  cancel: String,
  signature: Signature,
): Recognition =
  suspendCancellableCoroutine { waiting ->
    val end = CancellationSignal()
    waiting.invokeOnCancellation { end.cancel() }
    val answer = { recognition: Recognition -> if (waiting.isActive) waiting.resume(recognition) }
    promptFor(activity, statement, cancel) { answer(Recognition.Cancelled) }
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
