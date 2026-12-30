package expo.modules.tsynapsenative.aloud

import android.media.AudioManager
import android.os.Looper
import android.speech.tts.TextToSpeech
import expo.modules.tsynapsenative.testing.context
import kotlinx.coroutines.CoroutineScope
import kotlinx.coroutines.Deferred
import kotlinx.coroutines.Dispatchers
import kotlinx.coroutines.ExperimentalCoroutinesApi
import kotlinx.coroutines.async
import org.junit.Assert.assertEquals
import org.junit.Assert.assertFalse
import org.junit.Assert.assertNull
import org.junit.Assert.assertTrue
import org.junit.Test
import org.junit.runner.RunWith
import org.robolectric.RobolectricTestRunner
import org.robolectric.Shadows.shadowOf
import org.robolectric.shadows.ShadowTextToSpeech
import org.robolectric.util.ReflectionHelpers

@OptIn(ExperimentalCoroutinesApi::class)
@RunWith(RobolectricTestRunner::class)
class ReadingTest {
  private val audio = shadowOf(context.getSystemService(AudioManager::class.java))
  private val scope = CoroutineScope(Dispatchers.Unconfined)
  private val engine get() = shadowOf(ShadowTextToSpeech.getLastTextToSpeechInstance())

  private fun read(status: Int = TextToSpeech.SUCCESS): Deferred<Ending> {
    val reading = scope.async { Reading(context, "en", listOf("One.", "Two.")).read() }
    engine.onInitListener.onInit(status)
    return reading
  }

  private fun assertEnds(ending: Ending, reading: Deferred<Ending>) {
    assertTrue(reading.isCompleted)
    assertEquals(ending, reading.getCompleted())
    assertTrue(engine.isShutdown)
  }

  @Test
  fun `reads every piece with a voice of the device and leaves nothing behind`() {
    ShadowTextToSpeech.addVoice(voice("here", "en-US"))
    val reading = read()
    assertEquals("here", engine.currentVoice.name)
    assertFalse(reading.isCompleted)
    shadowOf(Looper.getMainLooper()).idle()
    assertEnds(Ending.Done, reading)
    assertEquals(listOf("One.", "Two."), engine.spokenTextList)
    assertEquals(audio.lastAudioFocusRequest.audioFocusRequest, audio.lastAbandonedAudioFocusRequest)
  }

  @Test
  fun `says nothing without a voice of the device`() {
    ShadowTextToSpeech.addVoice(voice("server", "en-US", needsServer = true))
    ShadowTextToSpeech.addVoice(voice("mongolian", "mn-MN"))
    assertEnds(Ending.NoVoice, read())
    assertEquals(emptyList<String>(), engine.spokenTextList)
    assertNull(audio.lastAudioFocusRequest)
  }

  @Test
  fun `a call takes the sound away and ends it`() {
    ShadowTextToSpeech.addVoice(voice("here", "en-US"))
    val reading = read()
    val listener = ReflectionHelpers.callInstanceMethod<AudioManager.OnAudioFocusChangeListener>(
      audio.lastAudioFocusRequest.audioFocusRequest,
      "getOnAudioFocusChangeListener",
    )
    listener.onAudioFocusChange(AudioManager.AUDIOFOCUS_LOSS_TRANSIENT_CAN_DUCK)
    assertFalse(reading.isCompleted)
    listener.onAudioFocusChange(AudioManager.AUDIOFOCUS_LOSS_TRANSIENT)
    assertEnds(Ending.Stopped, reading)
  }

  @Test
  fun `does not begin while a call has the sound`() {
    ShadowTextToSpeech.addVoice(voice("here", "en-US"))
    audio.setNextFocusRequestResponse(AudioManager.AUDIOFOCUS_REQUEST_FAILED)
    assertEnds(Ending.SoundInUse, read())
    assertEquals(emptyList<String>(), engine.spokenTextList)
  }

  @Test
  fun `tells when the engine does not start`() = assertEnds(Ending.Failed, read(TextToSpeech.ERROR))

  @Test
  fun `turns the engine off when it is stopped`() {
    ShadowTextToSpeech.addVoice(voice("here", "en-US"))
    read().cancel()
    assertTrue(engine.isShutdown)
    assertEquals(audio.lastAudioFocusRequest.audioFocusRequest, audio.lastAbandonedAudioFocusRequest)
  }
}
