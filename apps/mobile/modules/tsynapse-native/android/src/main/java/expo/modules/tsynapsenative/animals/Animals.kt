package expo.modules.tsynapsenative.animals

import android.content.Context
import android.graphics.Bitmap
import android.graphics.BitmapFactory
import android.text.format.DateUtils
import androidx.core.net.toUri
import java.io.FileNotFoundException

private const val COLUMNS = 4
private const val CELL = 64
private const val STANDS = 0
private const val SLEEPS = 8
private val SLEEPING = listOf(SLEEPS, 16, 17, 18, 19)

internal class Animals(private val context: Context) {
  private val drawn = HashMap<Pair<String, Int>, Bitmap?>()

  fun of(character: String?, isAwake: Boolean, lastSeenAt: Long? = null): Bitmap? {
    val resource = resourceOf(character) ?: return null
    val cell = if (isAwake) STANDS else asleepSince(lastSeenAt)
    return drawn.getOrPut(resource to cell) { draw(resource, cell) }
  }

  private fun draw(resource: String, wanted: Int): Bitmap? {
    val sheet = open(resource) ?: return null
    if (sheet.width < COLUMNS * CELL || sheet.height < (SLEEPS / COLUMNS + 1) * CELL) return null
    val cell = if (sheet.height > wanted / COLUMNS * CELL) wanted else SLEEPS
    return Bitmap.createBitmap(sheet, cell % COLUMNS * CELL, cell / COLUMNS * CELL, CELL, CELL)
  }

  private fun open(resource: String): Bitmap? = try {
    val address = "android.resource://${context.packageName}/drawable/$resource".toUri()
    context.contentResolver.openInputStream(address)?.use(BitmapFactory::decodeStream)
  } catch (_: FileNotFoundException) {
    null
  }
}

private fun asleepSince(lastSeenAt: Long?): Int =
  if (lastSeenAt == null) SLEEPS else SLEEPING[(lastSeenAt / DateUtils.SECOND_IN_MILLIS).mod(SLEEPING.size)]

internal fun resourceOf(character: String?): String? {
  val name = character.orEmpty().filter { it in 'a'..'z' || it in '0'..'9' }
  return if (name.isEmpty() || character == "none") null else "assets_characters_$name"
}

internal fun Bitmap.enlarged(times: Int): Bitmap = Bitmap.createScaledBitmap(this, width * times, height * times, false)
