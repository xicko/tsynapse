package expo.modules.sprite

import android.animation.ValueAnimator
import android.annotation.SuppressLint
import android.content.Context
import android.graphics.Bitmap
import android.graphics.BitmapFactory
import android.graphics.Canvas
import android.graphics.Paint
import android.graphics.Rect
import android.os.SystemClock
import expo.modules.kotlin.AppContext
import expo.modules.kotlin.views.ExpoView
import kotlinx.coroutines.Dispatchers
import kotlinx.coroutines.Job
import kotlinx.coroutines.launch
import kotlinx.coroutines.withContext

@SuppressLint("ViewConstructor")
class SpriteView(context: Context, appContext: AppContext) : ExpoView(context, appContext) {
  var path: String? = null
  var columns = 1
  var rows = 1
  var cells = emptyList<Int>()
  var beat = 1L
  var start = 0L
  var moves = false

  private val sharp = Paint().apply { isFilterBitmap = false }
  private val source = Rect()
  private val target = Rect()
  private val seen = Rect()
  private val turn = Runnable { play() }

  private var picture: Bitmap? = null
  private var loadedPath: String? = null
  private var loading: Job? = null
  private var playedCells = emptyList<Int>()
  private var playback = Playback(emptyList(), 1, 0)
  private var isOnScreen = false
  private var shown = 0

  init {
    setWillNotDraw(false)
  }

  fun refresh() {
    load()
    if (cells != playedCells) {
      val offset = if (playedCells.isEmpty()) start else -SystemClock.uptimeMillis() / beat
      playback = Playback(cells, beat, offset)
      playedCells = cells
    }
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
    canvas.drawBitmap(sheet, source, target, sharp)
  }

  private fun load() {
    val wanted = path
    if (wanted == loadedPath) return
    loadedPath = wanted
    loading?.cancel()
    if (wanted == null) {
      show(null)
      return
    }
    loading = appContext.backgroundCoroutineScope.launch {
      val decoded = BitmapFactory.decodeFile(wanted)
      withContext(Dispatchers.Main) { show(decoded) }
    }
  }

  private fun show(decoded: Bitmap?) {
    picture = decoded
    invalidate()
  }

  private fun play() {
    removeCallbacks(turn)
    val mayMove = moves && isOnScreen && ValueAnimator.areAnimatorsEnabled()
    val now = SystemClock.uptimeMillis()
    val cell = if (mayMove && getLocalVisibleRect(seen)) playback.cellAt(now) else playback.still
    if (cell != shown) {
      shown = cell
      invalidate()
    }
    if (mayMove) playback.untilChange(now)?.let { postDelayed(turn, it) }
  }
}
