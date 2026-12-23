package expo.modules.filedigest

import java.io.FileNotFoundException
import java.security.MessageDigest
import kotlin.random.Random
import org.junit.Assert.assertEquals
import org.junit.Assert.assertThrows
import org.junit.Test

private const val HASH_OF_NOTHING =
  "e3b0c44298fc1c149afbf4c8996fb92427ae41e4649b934ca495991b7852b855"
private const val HASH_OF_ABC = "ba7816bf8f01cfea414140de5dae2223b00361a396177a9cb410ff61f20015ad"

class FileHasherTest {
  private fun hasherOf(content: ByteArray) = FileHasher(content::inputStream)

  @Test
  fun `hashes a file in one step`() {
    hasherOf("abc".toByteArray()).use { hasher ->
      assertEquals(3, hasher.next(100))
      assertEquals(HASH_OF_ABC, hasher.finish())
    }
  }

  @Test
  fun `an empty file has the hash of nothing`() {
    hasherOf(ByteArray(0)).use { hasher ->
      assertEquals(0, hasher.next(100))
      assertEquals(HASH_OF_NOTHING, hasher.finish())
    }
  }

  @Test
  fun `counts the bytes of every step and stops at the end`() {
    val content = Random(1).nextBytes(3_000_001)
    hasherOf(content).use { hasher ->
      assertEquals(1_500_000, hasher.next(1_500_000))
      assertEquals(3_000_000, hasher.next(1_500_000))
      assertEquals(3_000_001, hasher.next(1_500_000))
      assertEquals(3_000_001, hasher.next(1_500_000))
      val expected = MessageDigest.getInstance("SHA-256").digest(content)
      assertEquals(expected.joinToString("") { "%02x".format(it) }, hasher.finish())
    }
  }

  @Test
  fun `a file that is gone is an error at the first step`() {
    FileHasher { throw FileNotFoundException() }.use { hasher ->
      assertThrows(FileNotFoundException::class.java) { hasher.next(100) }
    }
  }
}
