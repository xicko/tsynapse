package expo.modules.tsynapsenative.aloud

import android.speech.tts.TextToSpeech
import android.speech.tts.Voice
import org.junit.Assert.assertEquals
import org.junit.Assert.assertNull
import org.junit.Test
import org.junit.runner.RunWith
import org.robolectric.RobolectricTestRunner
import java.util.Locale

internal fun voice(
  name: String,
  language: String,
  quality: Int = Voice.QUALITY_NORMAL,
  needsServer: Boolean = false,
  features: Set<String> = emptySet(),
) = Voice(name, Locale.forLanguageTag(language), quality, Voice.LATENCY_NORMAL, needsServer, features)

@RunWith(RobolectricTestRunner::class)
class DeviceVoiceTest {
  private val home = Locale.forLanguageTag("en-GB")

  private fun chosen(language: String, vararg voices: Voice, usual: Voice? = null) =
    deviceVoice(voices.toList(), language, usual, home)?.name

  @Test
  fun `never takes a voice that needs a server or is not installed, also when it is the usual one`() {
    val server = voice("server", "en-GB", Voice.QUALITY_VERY_HIGH, needsServer = true)
    val missing = voice("missing", "en-GB", features = setOf(TextToSpeech.Engine.KEY_FEATURE_NOT_INSTALLED))
    assertNull(chosen("en", server, missing, usual = server))
    assertEquals("here", chosen("en", server, missing, voice("here", "en-US", Voice.QUALITY_LOW), usual = missing))
  }

  @Test
  fun `never takes the voice with which Google may choose one on its servers`() {
    val general = voice("en-US-language", "en-US")
    assertNull(chosen("en", general, usual = general))
    assertEquals("en-us-x-iog-local", chosen("en", general, voice("en-us-x-iog-local", "en-US"), usual = general))
  }

  @Test
  fun `never reads a language with the voice of another one`() {
    val voices = arrayOf(voice("english", "en-GB"), voice("russian", "ru-RU"))
    assertNull(chosen("mn", *voices, usual = voices.first()))
    assertEquals("mongolian", chosen("mn", *voices, voice("mongolian", "mn-MN")))
    assertNull(chosen("", *voices, voice("nameless", "und")))
  }

  @Test
  fun `knows a language that an engine writes with three letters`() {
    val engineWithLongNames = Voice("long", Locale("eng", "USA"), 300, 300, false, null)
    assertEquals("long", chosen("en", engineWithLongNames))
  }

  @Test
  fun `takes the usual voice first, then one of the country, then the best`() {
    val american = voice("american", "en-US", Voice.QUALITY_VERY_HIGH)
    val british = voice("british", "en-GB")
    val better = voice("better", "en-GB", Voice.QUALITY_HIGH)
    assertEquals("american", chosen("en", british, better, american, usual = american))
    assertEquals("better", chosen("en", american, british, better))
  }
}
