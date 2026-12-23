package expo.modules.tsynapsenative.mirror

import org.junit.Assert.assertEquals
import org.junit.Assert.assertFalse
import org.junit.Assert.assertTrue
import org.junit.Test

class BatchSizeTest {
  private val size = BatchSize()

  private fun sizesOver(turns: Int, fits: Int): List<Int> = List(turns) {
    size.next.also { if (it <= fits) size.worked(it) else size.wasTooLarge(it) }
  }

  @Test
  fun `stays at what works and tries more only now and then`() {
    assertEquals(listOf(100, 50, 25, 50), sizesOver(turns = 4, fits = 30))
    assertEquals(List(8) { 25 } + 50 + 25, sizesOver(turns = 10, fits = 30))
  }

  @Test
  fun `is whole again soon after the hub was away`() {
    repeat(20) { assertFalse(size.wasTooLarge(size.next)) }
    assertEquals(listOf(1, 2, 4, 8, 16, 32, 64, 100), sizesOver(turns = 8, fits = 100))
  }

  @Test
  fun `asks for a pause when even the small one does not arrive`() {
    sizesOver(turns = 3, fits = 25)
    assertTrue(size.wasTooLarge(50))
    assertFalse(size.wasTooLarge(25))
  }

  @Test
  fun `one bad notification does not lower the limit`() {
    size.takeApart(100)
    size.takeApart(50)
    assertEquals(listOf(25, 50, 100), sizesOver(turns = 3, fits = 100))
  }
}
