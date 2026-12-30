package expo.modules.tsynapsenative.aloud

import android.content.Context
import android.speech.tts.TextToSpeech
import android.speech.tts.UtteranceProgressListener
import kotlinx.coroutines.CompletableDeferred
import kotlinx.coroutines.withTimeoutOrNull
import java.util.Locale

private const val STARTS_WITHIN = 10_000L

internal enum class Ending(val value: String) {
  Done("done"),
  Stopped("stopped"),
  NoVoice("no_voice"),
  SoundInUse("sound_in_use"),
  Failed("failed"),
}

internal class Reading(private val context: Context, private val language: String, private val pieces: List<String>) {
  private val ending = CompletableDeferred<Ending>()

  suspend fun read(): Ending {
    val started = CompletableDeferred<Int>()
    val speech = TextToSpeech(context) { started.complete(it) }
    return try {
      val status = withTimeoutOrNull(STARTS_WITHIN) { started.await() }
      if (status == TextToSpeech.SUCCESS) readWith(speech) else Ending.Failed
    } finally {
      speech.stop()
      speech.shutdown()
    }
  }

  private suspend fun readWith(speech: TextToSpeech): Ending {
    val voice = deviceVoice(speech.voices.orEmpty(), language, speech.voice, Locale.getDefault())
      ?: return Ending.NoVoice
    if (speech.setVoice(voice) != TextToSpeech.SUCCESS) return Ending.Failed
    val sound = Sound(context) { ending.complete(Ending.Stopped) }
    if (!sound.take()) return Ending.SoundInUse
    return try {
      say(speech)
      ending.await()
    } finally {
      sound.giveBack()
    }
  }

  private fun say(speech: TextToSpeech) {
    speech.setAudioAttributes(speechAttributes)
    speech.setOnUtteranceProgressListener(Progress())
    val isQueued = pieces.withIndex().all { (index, piece) ->
      speech.speak(piece, TextToSpeech.QUEUE_ADD, null, index.toString()) == TextToSpeech.SUCCESS
    }
    if (!isQueued) ending.complete(Ending.Failed)
    if (pieces.isEmpty()) ending.complete(Ending.Done)
  }

  private inner class Progress : UtteranceProgressListener() {
    override fun onStart(utteranceId: String) = Unit

    override fun onDone(utteranceId: String) {
      if (utteranceId == pieces.lastIndex.toString()) ending.complete(Ending.Done)
    }

    override fun onStop(utteranceId: String, interrupted: Boolean) {
      ending.complete(Ending.Stopped)
    }

    override fun onError(utteranceId: String, errorCode: Int) {
      ending.complete(Ending.Failed)
    }

    @Deprecated("Android still asks for it")
    override fun onError(utteranceId: String) {
      ending.complete(Ending.Failed)
    }
  }
}
