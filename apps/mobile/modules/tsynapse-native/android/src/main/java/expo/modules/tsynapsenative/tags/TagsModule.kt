package expo.modules.tsynapsenative.tags

import android.content.ActivityNotFoundException
import android.content.Context
import android.content.Intent
import android.nfc.NfcAdapter
import android.provider.Settings
import expo.modules.kotlin.exception.Exceptions
import expo.modules.kotlin.functions.Coroutine
import expo.modules.kotlin.modules.Module
import expo.modules.kotlin.modules.ModuleDefinition
import kotlinx.coroutines.Dispatchers
import kotlinx.coroutines.withContext

class TagsModule : Module() {
  private val context: Context
    get() = appContext.reactContext?.applicationContext ?: throw Exceptions.ReactContextLost()

  private val adapter: NfcAdapter?
    get() = NfcAdapter.getDefaultAdapter(context)

  private val writer = TagWriter({ adapter })

  override fun definition() = ModuleDefinition {
    Name("TsynapseTags")

    Function("readState") {
      when (adapter?.isEnabled) {
        null -> "missing"
        false -> "off"
        true -> "on"
      }
    }

    AsyncFunction("write") Coroutine { code: String, overwrite: Boolean ->
      withContext(Dispatchers.Main) {
        val activity = appContext.currentActivity ?: throw Exceptions.MissingActivity()
        writer.write(activity, messageOf(code, context.packageName), overwrite)?.word
      }
    }

    AsyncFunction("stop") Coroutine { ->
      withContext(Dispatchers.Main) { writer.stop(appContext.currentActivity) }
    }

    Function("openSettings") {
      try {
        context.startActivity(Intent(Settings.ACTION_NFC_SETTINGS).addFlags(Intent.FLAG_ACTIVITY_NEW_TASK))
        true
      } catch (_: ActivityNotFoundException) {
        false
      }
    }

    OnActivityEntersForeground {
      appContext.currentActivity?.let(writer::listen)
    }

    OnActivityDestroys {
      writer.stop(null)
    }
  }
}
