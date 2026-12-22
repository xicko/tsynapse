package expo.modules.tsynapsenative.wireless

import expo.modules.tsynapsenative.testing.context
import kotlinx.coroutines.runBlocking
import org.junit.Assert.assertArrayEquals
import org.junit.Assert.assertEquals
import org.junit.Assert.assertNull
import org.junit.Assert.assertTrue
import org.junit.Rule
import org.junit.Test
import org.junit.rules.TemporaryFolder
import org.junit.runner.RunWith
import org.robolectric.RobolectricTestRunner
import java.io.IOException
import java.util.zip.ZipInputStream

@RunWith(RobolectricTestRunner::class)
class BootModuleTest {
  @get:Rule
  val folder = TemporaryFolder()

  private val built = context.assets.open("wireless-adb.zip").use { it.readBytes() }

  private fun module(archive: ByteArray = built) = BootModule(folder.root) { archive }

  @Test
  fun `the module in this build is the one whose SHA-256 the app knows`() {
    assertEquals(BootModule.SHA256, BootModule.sha256Of(built))
  }

  @Test
  fun `knows the SHA-256 of a text`() {
    assertEquals(
      "ba7816bf8f01cfea414140de5dae2223b00361a396177a9cb410ff61f20015ad",
      BootModule.sha256Of("abc".toByteArray()),
    )
  }

  @Test
  fun `holds only the files that Magisk needs`() {
    val files = ZipInputStream(built.inputStream()).use { archive ->
      generateSequence { archive.nextEntry }.associate { it.name to archive.readBytes().decodeToString() }
    }
    assertEquals(setOf("module.prop", "service.sh", "uninstall.sh", "wireless-adb.sh"), files.keys)
    assertTrue(files.getValue("module.prop").lines().contains("id=tsynapse-wireless-adb"))
    assertArrayEquals(files.getValue("wireless-adb.sh").toByteArray(), module().script())
  }

  @Test
  fun `gives out nothing of a changed module`() = runBlocking {
    for (place in listOf(0, built.size / 2, built.size - 1)) {
      val changed = built.copyOf().also { it[place] = (it[place] + 1).toByte() }
      assertNull(module(changed).script())
      assertNull(module(changed).asFile { "used" })
    }
    assertNull(module(ByteArray(0)).script())
    assertEquals(emptyList<String>(), folder.root.list().orEmpty().toList())
  }

  @Test
  fun `leaves no file behind`() {
    runBlocking {
      assertEquals(built.size.toLong(), module().asFile { it.length() })
      assertTrue(runCatching { module().asFile { throw IOException("no root") } }.isFailure)
    }
    assertEquals(emptyList<String>(), folder.root.list().orEmpty().toList())
  }
}
