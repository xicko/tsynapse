package expo.modules.tsynapsenative.ownerkey

import android.app.Activity
import android.content.Context
import android.hardware.biometrics.BiometricManager
import android.hardware.biometrics.BiometricManager.Authenticators
import android.os.Build
import android.util.Base64
import androidx.annotation.RequiresApi
import expo.modules.kotlin.exception.Exceptions
import expo.modules.kotlin.functions.Coroutine
import expo.modules.kotlin.modules.Module
import expo.modules.kotlin.modules.ModuleDefinition
import kotlinx.coroutines.Dispatchers
import kotlinx.coroutines.withContext

class OwnerKeyModule : Module() {
  private val context: Context
    get() = appContext.reactContext?.applicationContext ?: throw Exceptions.ReactContextLost()

  override fun definition() = ModuleDefinition {
    Name("TsynapseOwnerKey")

    AsyncFunction("read") Coroutine { -> withContext(Dispatchers.IO) { read() } }

    AsyncFunction("create") Coroutine { -> withContext(Dispatchers.IO) { create() } }

    AsyncFunction("sign") Coroutine { statement: Statement, cancel: String ->
      val activity = appContext.currentActivity ?: throw Exceptions.MissingActivity()
      if (Build.VERSION.SDK_INT < Build.VERSION_CODES.S) outcome("invalid") else sign(activity, statement, cancel)
    }
  }

  private fun read(): Map<String, String?> {
    if (Build.VERSION.SDK_INT < Build.VERSION_CODES.S) return state("unsupported")
    val problem = problem()
    if (problem != null) return state(problem)
    val key = OwnerKey()
    val publicKey = key.publicKey() ?: return state("missing")
    return if (key.signature() == null) state("invalid") else state("there", publicKey)
  }

  private fun create(): Map<String, String?> {
    if (Build.VERSION.SDK_INT < Build.VERSION_CODES.S) return state("unsupported")
    return problem()?.let(::state) ?: if (OwnerKey().create()) read() else state("unsupported")
  }

  @RequiresApi(Build.VERSION_CODES.S)
  private suspend fun sign(activity: Activity, statement: Statement, cancel: String): Map<String, String?> {
    val signature = withContext(Dispatchers.IO) { OwnerKey().signature() } ?: return outcome("invalid")
    val recognition = withContext(Dispatchers.Main) { askForFingerprint(activity, statement, cancel, signature) }
    return when (recognition) {
      Recognition.Cancelled -> outcome("cancelled")

      Recognition.Blocked -> outcome("blocked")

      is Recognition.Owner -> withContext(Dispatchers.IO) {
        recognition.signature.update(statement.signedBytes())
        outcome("signed", recognition.signature.sign())
      }
    }
  }

  @RequiresApi(Build.VERSION_CODES.S)
  private fun problem(): String? {
    val biometrics = context.getSystemService(BiometricManager::class.java)
    return when (biometrics.canAuthenticate(Authenticators.BIOMETRIC_STRONG)) {
      BiometricManager.BIOMETRIC_SUCCESS -> null
      BiometricManager.BIOMETRIC_ERROR_NONE_ENROLLED -> "no-fingerprint"
      else -> "unsupported"
    }
  }

  private fun state(state: String, publicKey: ByteArray? = null) =
    mapOf("state" to state, "publicKey" to publicKey?.let(::base64), "code" to publicKey?.let(::codeOf))

  private fun outcome(outcome: String, signature: ByteArray? = null) =
    mapOf("outcome" to outcome, "signature" to signature?.let(::base64))

  private fun base64(bytes: ByteArray) = Base64.encodeToString(bytes, Base64.NO_WRAP)
}
