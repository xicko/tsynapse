package expo.modules.tsynapsenative.aloud

import android.content.Context
import expo.modules.kotlin.exception.Exceptions
import expo.modules.kotlin.functions.Coroutine
import expo.modules.kotlin.modules.Module
import expo.modules.kotlin.modules.ModuleDefinition
import expo.modules.tsynapsenative.SystemScreens

class AloudModule : Module() {
  private val context: Context
    get() = appContext.reactContext?.applicationContext ?: throw Exceptions.ReactContextLost()

  private val one by lazy { OneReading(appContext.backgroundCoroutineScope) }

  override fun definition() = ModuleDefinition {
    Name("TsynapseAloud")

    OnDestroy { one.stop(Int.MAX_VALUE) }

    AsyncFunction("readAloud") Coroutine { number: Int, language: String, pieces: List<String> ->
      one.begin(number) { Reading(context, language, pieces).read() }.value
    }

    Function("stopReading") { upTo: Int -> one.stop(upTo) }

    Function("openVoiceSettings") { SystemScreens(context).openVoiceSettings() }
  }
}
