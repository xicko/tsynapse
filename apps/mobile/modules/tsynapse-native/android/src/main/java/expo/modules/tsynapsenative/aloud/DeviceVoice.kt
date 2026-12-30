package expo.modules.tsynapsenative.aloud

import android.speech.tts.TextToSpeech
import android.speech.tts.Voice
import java.util.Locale
import java.util.MissingResourceException

private fun Locale.threeLetters(): String? = try {
  isO3Language
} catch (_: MissingResourceException) {
  null
}

private const val MAY_CHOOSE_A_SERVER = "-language"

private fun Voice.staysOnDevice(): Boolean =
  !isNetworkConnectionRequired &&
    !name.endsWith(MAY_CHOOSE_A_SERVER) &&
    TextToSpeech.Engine.KEY_FEATURE_NOT_INSTALLED !in features.orEmpty()

internal fun deviceVoice(voices: Collection<Voice>, language: String, usual: Voice?, home: Locale): Voice? {
  val wanted = Locale.forLanguageTag(language).threeLetters()
  if (wanted.isNullOrEmpty()) return null
  return voices
    .filter { it.staysOnDevice() && it.locale.threeLetters() == wanted }
    .sortedWith(
      compareByDescending<Voice> { it.name == usual?.name }
        .thenByDescending { it.locale.country == home.country }
        .thenByDescending { it.quality }
        .thenBy { it.latency }
        .thenBy { it.name },
    )
    .firstOrNull()
}
