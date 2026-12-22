package expo.modules.filedigest

import java.io.File
import java.io.FileNotFoundException
import java.security.MessageDigest
import kotlin.random.Random
import org.junit.Assert.assertEquals
import org.junit.Assert.assertThrows
import org.junit.Rule
import org.junit.Test
import org.junit.rules.TemporaryFolder

private const val HASH_OF_NOTHING =
  "e3b0c44298fc1c149afbf4c8996fb92427ae41e4649b934ca495991b7852b855"
private const val HASH_OF_ABC = "ba7816bf8f01cfea414140de5dae2223b00361a396177a9cb410ff61f20015ad"

class FileHasherTest {
  @get:Rule
  val folder = TemporaryFolder()

  private fun fileWith(content: ByteArray): File = folder.newFile().apply { writeBytes(content) }

  @Test
  fun `hashes a file in one step`() {
    FileHasher(fileWith("abc".toByteArray())).use { hasher ->
      assertEquals(3, hasher.next(100))
      assertEquals(HASH_OF_ABC, hasher.finish())
    }
  }

  @Test
  fun `an empty file has the hash of nothing`() {
    FileHasher(fileWith(ByteArray(0))).use { hasher ->
      assertEquals(0, hasher.next(100))
      assertEquals(HASH_OF_NOTHING, hasher.finish())
    }
  }

  @Test
  fun `counts the bytes of every step and stops at the end`() {
    val content = Random(1).nextBytes(3_000_001)
    FileHasher(fileWith(content)).use { hasher ->
      assertEquals(1_500_000, hasher.next(1_500_000))
      assertEquals(3_000_000, hasher.next(1_500_000))
      assertEquals(3_000_001, hasher.next(1_500_000))
      assertEquals(3_000_001, hasher.next(1_500_000))
      val expected = MessageDigest.getInstance("SHA-256").digest(content)
      assertEquals(expected.joinToString("") { "%02x".format(it) }, hasher.finish())
    }
  }

  @Test
  fun `a file that is gone is an error`() {
    assertThrows(FileNotFoundException::class.java) {
      FileHasher(File(folder.root, "gone"))
    }
  }
}
