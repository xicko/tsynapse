package expo.modules.sprite

import android.animation.ValueAnimator
import android.annotation.SuppressLint
import android.content.Context
import android.graphics.Bitmap
import android.graphics.BitmapFactory
import android.graphics.Canvas
import android.graphics.Paint
import android.graphics.Rect
import android.net.Uri
import android.os.PowerManager
import android.os.SystemClock
import expo.modules.kotlin.AppContext
import expo.modules.kotlin.views.ExpoView
import kotlinx.coroutines.Dispatchers
import kotlinx.coroutines.Job
import kotlinx.coroutines.launch
import kotlinx.coroutines.withContext

@SuppressLint("ViewConstructor")
class SpriteView(context: Context, appContext: AppContext) : ExpoView(context, appContext) {
  var uri: Uri? = null
  var columns = 1
  var rows = 1
  var cells = emptyList<Int>()
  var beat = 1L
  var phase = 0L
  var moves = false
  var smooth = false

  private val paint = Paint()
  private val source = Rect()
  private val target = Rect()
  private val seen = Rect()
  private val turn = Runnable { play() }
  private val power = context.getSystemService(PowerManager::class.java)

  private var picture: Bitmap? = null
  private var loadedUri: Uri? = null
  private var loading: Job? = null
  private var playback = Playback(emptyList(), 1, 0)
  private var isOnScreen = false
  private var shown = 0

  init {
    setWillNotDraw(false)
  }

  fun refresh() {
    load()
    if (paint.isFilterBitmap != smooth) {
      paint.isFilterBitmap = smooth
      invalidate()
    }
    playback = Playback(cells, beat, phase)
    play()
  }

  fun release() {
    removeCallbacks(turn)
    loading?.cancel()
    picture = null
  }

  override fun onVisibilityAggregated(isVisible: Boolean) {
    super.onVisibilityAggregated(isVisible)
    isOnScreen = isVisible
    play()
  }

  override fun onWindowFocusChanged(hasWindowFocus: Boolean) {
    super.onWindowFocusChanged(hasWindowFocus)
    if (hasWindowFocus) play()
  }

  override fun onDraw(canvas: Canvas) {
    super.onDraw(canvas)
    val sheet = picture ?: return
    val cellWidth = sheet.width / columns
    val cellHeight = sheet.height / rows
    val left = shown % columns * cellWidth
    val top = shown / columns * cellHeight
    source.set(left, top, left + cellWidth, top + cellHeight)
    target.set(0, 0, width, height)
    canvas.drawBitmap(sheet, source, target, paint)
  }

  private fun load() {
    val wanted = uri
    if (wanted == loadedUri) return
    loadedUri = wanted
    loading?.cancel()
    if (wanted == null) {
      show(null)
      return
    }
    loading = appContext.backgroundCoroutineScope.launch {
      val decoded = pictures.of(wanted) { decode(wanted) }
      withContext(Dispatchers.Main) { show(decoded) }
    }
  }

  @SuppressLint("DiscouragedApi")
  private fun decode(wanted: Uri): Bitmap? {
    if (wanted.scheme != null) return BitmapFactory.decodeFile(wanted.path)
    val resource = resources.getIdentifier(wanted.toString(), "drawable", context.packageName)
    if (resource == 0) return null
    val asDrawn = BitmapFactory.Options().apply { inScaled = false }
    return BitmapFactory.decodeResource(resources, resource, asDrawn)
  }

  private companion object {
    val pictures = SharedPictures<Uri, Bitmap>()
  }

  private fun show(decoded: Bitmap?) {
    picture = decoded
    invalidate()
  }

  private fun mayMove(): Boolean =
    moves && isOnScreen && ValueAnimator.areAnimatorsEnabled() && !power.isPowerSaveMode

  private fun play() {
    removeCallbacks(turn)
    val mayMove = mayMove()
    val now = SystemClock.uptimeMillis()
    val cell = if (mayMove && getLocalVisibleRect(seen)) playback.cellAt(now) else playback.still
    if (cell != shown) {
      shown = cell
      invalidate()
    }
    if (mayMove) playback.untilChange(now)?.let { postDelayed(turn, it) }
  }
}
