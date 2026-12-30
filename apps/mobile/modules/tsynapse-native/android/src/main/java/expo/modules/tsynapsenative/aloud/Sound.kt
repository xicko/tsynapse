package expo.modules.tsynapsenative.aloud

import android.content.Context
import android.media.AudioAttributes
import android.media.AudioFocusRequest
import android.media.AudioManager

internal val speechAttributes: AudioAttributes = AudioAttributes.Builder()
  .setUsage(AudioAttributes.USAGE_MEDIA)
  .setContentType(AudioAttributes.CONTENT_TYPE_SPEECH)
  .build()

internal class Sound(context: Context, private val onTakenAway: () -> Unit) {
  private val manager = context.getSystemService(AudioManager::class.java)

  private val request = AudioFocusRequest.Builder(AudioManager.AUDIOFOCUS_GAIN_TRANSIENT)
    .setAudioAttributes(speechAttributes)
    .setOnAudioFocusChangeListener(::changed)
    .build()

  fun take(): Boolean = manager.requestAudioFocus(request) == AudioManager.AUDIOFOCUS_REQUEST_GRANTED

  fun giveBack() {
    manager.abandonAudioFocusRequest(request)
  }

  private fun changed(change: Int) {
    val isTaken = change == AudioManager.AUDIOFOCUS_LOSS || change == AudioManager.AUDIOFOCUS_LOSS_TRANSIENT
    if (isTaken) onTakenAway()
  }
}
