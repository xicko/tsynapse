package expo.modules.tsynapsenative.animals

import android.graphics.Bitmap
import expo.modules.tsynapsenative.testing.animalFiles
import expo.modules.tsynapsenative.testing.context
import expo.modules.tsynapsenative.testing.installAnimals
import org.junit.Assert.assertEquals
import org.junit.Assert.assertNotNull
import org.junit.Assert.assertNull
import org.junit.Assert.assertSame
import org.junit.Test
import org.junit.runner.RunWith
import org.robolectric.RobolectricTestRunner

@RunWith(RobolectricTestRunner::class)
class AnimalsTest {
  private val animals = Animals(context)

  @Test
  fun `each animal of the app has a picture of one cell, awake and asleep`() {
    installAnimals()
    val names = animalFiles.map { it.nameWithoutExtension }
    assertEquals(names.size, names.map(::resourceOf).toSet().size)
    names.forEach { name ->
      listOf(true, false).forEach { isAwake ->
        val picture = checkNotNull(animals.of(name, isAwake)) { "$name has no picture" }
        assertEquals(64 to 64, picture.width to picture.height)
      }
    }
  }

  @Test
  fun `one with more poses sleeps in the one of the time its device went, all others curl up`() {
    installAnimals()
    val nights = listOf(1_798_365_600_000, 1_798_365_601_100, 1_798_365_602_000, 1_798_365_603_000, 1_798_365_604_000)
    fun posesOf(name: String) = nights.map { checkNotNull(animals.of(name, isAwake = false, it)).pixels() }
    val curled = checkNotNull(animals.of("chinchilla-cat", isAwake = false)).pixels()
    assertEquals(nights.size, posesOf("chinchilla-cat").toSet().size)
    assertEquals(curled, posesOf("chinchilla-cat").first())
    assertEquals(1, posesOf("penguin").toSet().size)
  }

  @Test
  fun `the same picture is cut only once`() {
    installAnimals()
    assertNotNull(animals.of("penguin", isAwake = true))
    assertSame(animals.of("penguin", isAwake = true), animals.of("penguin", isAwake = true))
  }

  @Test
  fun `nothing is drawn without an animal, or for one that this app does not know`() {
    installAnimals()
    listOf(null, "", "none", "animal-of-a-newer-hub", "../../secret").forEach {
      assertNull(animals.of(it, isAwake = true))
    }
  }

  private fun Bitmap.pixels(): List<Int> = IntArray(width * height).also { getPixels(it, 0, width, 0, 0, width, height) }.toList()
}
