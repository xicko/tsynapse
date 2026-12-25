package expo.modules.tsynapsenative.bubble

import android.content.Context
import android.graphics.Bitmap
import android.graphics.Canvas
import android.graphics.Color
import android.graphics.Paint
import android.graphics.Typeface
import androidx.core.graphics.createBitmap
import androidx.core.graphics.drawable.IconCompat
import expo.modules.tsynapsenative.R

private const val SIDE_DP = 108
private const val LETTER_PART = 0.38f

internal fun iconOf(context: Context, session: BubbledSession): IconCompat {
  val side = (SIDE_DP * context.resources.displayMetrics.density).toInt()
  val picture = createBitmap(side, side, Bitmap.Config.ARGB_8888)
  val canvas = Canvas(picture)
  canvas.drawColor(colorOf(context, session.id))
  val paint = Paint(Paint.ANTI_ALIAS_FLAG).apply {
    color = Color.WHITE
    textAlign = Paint.Align.CENTER
    textSize = side * LETTER_PART
    typeface = Typeface.DEFAULT_BOLD
  }
  val middle = side / 2f
  canvas.drawText(letterOf(session.title), middle, middle - (paint.ascent() + paint.descent()) / 2, paint)
  return IconCompat.createWithAdaptiveBitmap(picture)
}

internal fun letterOf(title: String): String {
  val start = title.indices.firstOrNull { Character.isLetterOrDigit(title.codePointAt(it)) } ?: return "·"
  return String(Character.toChars(title.codePointAt(start))).uppercase()
}

private fun colorOf(context: Context, sessionId: String): Int {
  val colors = context.resources.getIntArray(R.array.tsynapse_bubble_icons)
  return colors[Math.floorMod(sessionId.hashCode(), colors.size)]
}
