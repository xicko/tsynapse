package expo.modules.tsynapsenative.documents

import org.junit.Assert.assertArrayEquals
import org.junit.Assert.assertEquals
import org.junit.Assert.assertThrows
import org.junit.Test
import java.io.File
import java.io.IOException
import java.io.InputStream
import kotlin.random.Random

class ContentReaderTest {
  private val content = Random(1).nextBytes(300_000)
  private var opened = 0

  private fun readerOf(open: () -> InputStream) = ContentReader {
    opened++
    open()
  }

  private fun seekable() = readerOf {
    File.createTempFile("content", null).apply {
      deleteOnExit()
      writeBytes(content)
    }.inputStream()
  }

  private fun forwardOnly() = readerOf { content.inputStream() }

  private fun ContentReader.piece(offset: Long, length: Int): ByteArray {
    val target = ByteArray(length)
    return target.copyOf(read(offset, target))
  }

  @Test
  fun `reads a real file at any place without opening it again`() {
    seekable().use { reader ->
      for (offset in listOf(200_000, 0, 150_000, 150_100)) {
        assertArrayEquals(content.copyOfRange(offset, offset + 100), reader.piece(offset.toLong(), 100))
      }
    }
    assertEquals(1, opened)
  }

  @Test
  fun `goes forward in a stream and starts it again to go back`() {
    forwardOnly().use { reader ->
      assertArrayEquals(content.copyOfRange(100_000, 100_100), reader.piece(100_000, 100))
      assertArrayEquals(content.copyOfRange(100_100, 100_200), reader.piece(100_100, 100))
      assertArrayEquals(content.copyOfRange(290_000, 290_100), reader.piece(290_000, 100))
      assertEquals(1, opened)
      assertArrayEquals(content.copyOfRange(50, 150), reader.piece(50, 100))
      assertEquals(2, opened)
    }
  }

  @Test
  fun `gives less at the end and fails behind it in a stream`() {
    seekable().use { assertEquals(100, it.piece(299_900, 500).size) }
    forwardOnly().use {
      assertEquals(100, it.piece(299_900, 500).size)
      it.piece(0, 1)
      assertThrows(IOException::class.java) { it.piece(300_001, 1) }
    }
  }

  @Test
  fun `opens a stream again after it broke`() {
    var breaks = true
    val reader = readerOf {
      object : InputStream() {
        private val whole = content.inputStream()

        override fun read(): Int = whole.read()

        override fun read(target: ByteArray, start: Int, count: Int): Int {
          if (breaks) throw IOException("the provider went away")
          return whole.read(target, start, count)
        }
      }
    }
    assertThrows(IOException::class.java) { reader.piece(10, 100) }
    breaks = false
    assertArrayEquals(content.copyOfRange(10, 110), reader.piece(10, 100))
    assertEquals(2, opened)
  }
}
