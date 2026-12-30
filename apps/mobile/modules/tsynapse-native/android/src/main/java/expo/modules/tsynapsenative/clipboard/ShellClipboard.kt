package expo.modules.tsynapsenative.clipboard

import android.content.AttributionSource
import android.content.ClipData
import android.content.ClipDescription
import android.os.Binder
import android.os.Build
import android.os.Bundle
import android.os.IBinder
import android.system.Os
import android.util.Base64
import androidx.annotation.Keep
import androidx.annotation.RequiresApi
import kotlin.system.exitProcess

internal const val SHELL_UID = 2000
private const val SHELL = "com.android.shell"
private const val SAYS = "tsynapse-clipboard"

internal enum class ClipboardTask(val value: String) {
  LISTEN("listen"),
  LEAVE("leave"),
  READ("read"),
}

internal object ShellClipboard {
  fun said(lines: List<String>): String? = lines.find { it.startsWith(SAYS) }?.removePrefix(SAYS)?.trim()

  fun textIn(said: String): String = Base64.decode(said, Base64.NO_WRAP).decodeToString()

  @Keep
  @RequiresApi(Build.VERSION_CODES.S)
  @JvmStatic
  fun main(words: Array<String>) {
    Os.setgid(SHELL_UID)
    Os.setuid(SHELL_UID)
    val (task, authority, user) = words
    val clipboard = HiddenService("clipboard", "android.content.IClipboard")
    val answer = when (task) {
      ClipboardTask.LISTEN.value -> clipboard.change("addPrimaryClipChangedListener", authority, user.toInt())
      ClipboardTask.LEAVE.value -> clipboard.change("removePrimaryClipChangedListener", authority, user.toInt())
      else -> clipboard.read(user.toInt())
    }
    println("$SAYS $answer")
    exitProcess(0)
  }

  @RequiresApi(Build.VERSION_CODES.S)
  private fun HiddenService.change(method: String, authority: String, user: Int): String {
    val listener = asInterface("android.content.IOnPrimaryClipChangedListener", listenerOf(authority, user))
    call(method, listOf(listener, SHELL, user))
    return ""
  }

  private fun HiddenService.read(user: Int): String {
    val description = call("getPrimaryClipDescription", listOf(SHELL, user)) as ClipDescription?
    if (description == null || !description.mayLeave) return ""
    val clip = (call("getPrimaryClip", listOf(SHELL, user)) as ClipData?)?.takeIf { it.description.mayLeave } ?: return ""
    val text = textOf(clip).toByteArray()
    return if (text.size > MOST_BYTES) "" else Base64.encodeToString(text, Base64.NO_WRAP)
  }

  @RequiresApi(Build.VERSION_CODES.S)
  private fun listenerOf(authority: String, user: Int): IBinder {
    val holder = HiddenService("activity", "android.app.IActivityManager")
      .call("getContentProviderExternal", listOf(authority, user, Binder()))
    val provider = checkNotNull(holder).javaClass.getField("provider").get(holder)
    val caller = AttributionSource.Builder(SHELL_UID).setPackageName(SHELL).build()
    val answer = Class.forName("android.content.IContentProvider")
      .getMethod("call", AttributionSource::class.java, String::class.java, String::class.java, String::class.java, Bundle::class.java)
      .invoke(provider, caller, authority, CopyListenerProvider.LISTENER, null, null)
    return checkNotNull((answer as Bundle).getBinder(CopyListenerProvider.LISTENER))
  }
}

private class HiddenService(name: String, private val type: String) {
  private val service: Any = asInterface(
    type,
    Class.forName("android.os.ServiceManager").getMethod("getService", String::class.java).invoke(null, name) as IBinder,
  )

  fun asInterface(type: String, binder: IBinder): Any =
    checkNotNull(Class.forName("$type\$Stub").getMethod("asInterface", IBinder::class.java).invoke(null, binder))

  fun call(name: String, given: List<Any>): Any? {
    val method = Class.forName(type).methods.first { it.name == name }
    val left = given.toMutableList()
    val arguments = method.parameterTypes.map { wanted ->
      val fitting = left.find { wanted.kotlin.isInstance(it) }?.also(left::remove)
      fitting ?: if (wanted == Int::class.javaPrimitiveType) 0 else null
    }
    return method.invoke(service, *arguments.toTypedArray())
  }
}
