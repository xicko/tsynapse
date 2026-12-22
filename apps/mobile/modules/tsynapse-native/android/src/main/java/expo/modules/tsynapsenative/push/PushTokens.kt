package expo.modules.tsynapsenative.push

import android.content.Context
import com.google.android.gms.tasks.Task
import com.google.firebase.FirebaseApp
import com.google.firebase.messaging.FirebaseMessaging
import kotlinx.coroutines.suspendCancellableCoroutine
import java.io.IOException
import kotlin.coroutines.resume

internal interface PushTokens {
  val isSetUp: Boolean

  suspend fun current(): String

  suspend fun replace()
}

internal class FirebasePushTokens(private val context: Context) : PushTokens {
  override val isSetUp: Boolean
    get() = FirebaseApp.getApps(context).isNotEmpty()

  override suspend fun current(): String = FirebaseMessaging.getInstance().token.result("read the push token")

  override suspend fun replace() {
    FirebaseMessaging.getInstance().deleteToken().result("replace the push token")
  }

  private suspend fun <T> Task<T>.result(action: String): T {
    suspendCancellableCoroutine { waiting -> addOnCompleteListener { waiting.resume(Unit) } }
    if (!isSuccessful) throw IOException("could not $action", exception)
    return result
  }
}
