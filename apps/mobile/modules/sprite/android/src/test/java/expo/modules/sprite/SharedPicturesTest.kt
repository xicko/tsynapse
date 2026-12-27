package expo.modules.sprite

import org.junit.Assert.assertEquals
import org.junit.Assert.assertNull
import org.junit.Assert.assertSame
import org.junit.Test

class SharedPicturesTest {
  private val pictures = SharedPictures<String, Any>()
  private var loads = 0

  private fun load(): Any {
    loads += 1
    return Any()
  }

  @Test
  fun `views with the same picture share it`() {
    val first = pictures.of("penguin", ::load)
    assertSame(first, pictures.of("penguin", ::load))
    assertEquals(1, loads)
  }

  @Test
  fun `each picture is loaded by itself`() {
    val held = listOf("penguin", "owl").map { pictures.of(it, ::load) }
    assertEquals(2, held.toSet().size)
  }

  @Test
  fun `a picture that could not be read is tried again`() {
    assertNull(pictures.of("penguin") { null })
    pictures.of("penguin", ::load)
    assertEquals(1, loads)
  }
}
