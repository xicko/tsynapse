package expo.modules.tsynapsenative.look

import android.animation.ObjectAnimator
import android.app.Activity
import android.graphics.Bitmap
import android.graphics.drawable.BitmapDrawable
import android.os.Handler
import android.os.Looper
import android.view.PixelCopy
import android.view.Window
import androidx.core.animation.doOnEnd
import androidx.core.graphics.createBitmap
import kotlinx.coroutines.Dispatchers
import kotlinx.coroutines.suspendCancellableCoroutine
import kotlinx.coroutines.withContext
import kotlin.coroutines.resume

private const val TIME_TO_CHANGE = 100L
private const val FADE = 220L
private const val SOLID = 255

internal suspend fun fadeOutPictureOf(activity: Activity) = withContext(Dispatchers.Main) {
  val page = activity.window.decorView
  val picture = pictureOf(activity.window) ?: return@withContext
  val over = BitmapDrawable(activity.resources, picture)
  over.setBounds(0, 0, page.width, page.height)
  page.overlay.add(over)
  ObjectAnimator.ofInt(over, "alpha", SOLID, 0).apply {
    startDelay = TIME_TO_CHANGE
    duration = FADE
    doOnEnd { page.overlay.remove(over) }
    start()
  }
}

private suspend fun pictureOf(window: Window): Bitmap? {
  val page = window.decorView
  if (page.width == 0 || page.height == 0) return null
  val picture = createBitmap(page.width, page.height)
  return suspendCancellableCoroutine { waiting ->
    val taken = { result: Int -> waiting.resume(if (result == PixelCopy.SUCCESS) picture else null) }
    try {
      PixelCopy.request(window, picture, taken, Handler(Looper.getMainLooper()))
    } catch (_: IllegalArgumentException) {
      waiting.resume(null)
    }
  }
}
