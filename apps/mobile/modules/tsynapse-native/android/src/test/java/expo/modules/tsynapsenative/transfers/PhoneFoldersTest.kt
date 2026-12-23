package expo.modules.tsynapsenative.transfers

import android.provider.MediaStore.MediaColumns
import android.webkit.MimeTypeMap
import expo.modules.tsynapsenative.testing.FakeMediaStore
import expo.modules.tsynapsenative.testing.context
import kotlinx.coroutines.runBlocking
import org.junit.Assert.assertArrayEquals
import org.junit.Assert.assertEquals
import org.junit.Assert.assertFalse
import org.junit.Assert.assertNull
import org.junit.Assert.assertThrows
import org.junit.Assert.assertTrue
import org.junit.Before
import org.junit.Test
import org.junit.runner.RunWith
import org.robolectric.RobolectricTestRunner
import org.robolectric.Shadows.shadowOf
import java.io.File
import java.io.IOException

@RunWith(RobolectricTestRunner::class)
class PhoneFoldersTest {
  private val store = FakeMediaStore.install()
  private val folders = PhoneFolders(context, areThere = true)

  @Before
  fun knowTypes() {
    val types = mapOf("jpg" to "image/jpeg", "mp4" to "video/mp4", "pdf" to "application/pdf", "ts" to "video/mp2ts")
    val known = shadowOf(MimeTypeMap.getSingleton())
    types.forEach { (extension, type) -> known.addExtensionMimeTypeMapping(extension, type) }
  }

  private fun save(name: String, mediaType: String?, inside: String? = null, content: ByteArray = bytes(10)) = runBlocking {
    val file = File(context.cacheDir, name).apply { writeBytes(content) }
    folders.store(file, mediaType, inside) {}?.also { assertTrue(folders.show(it.uri)) }
  }

  private fun placeOf(name: String, mediaType: String?): Pair<String, String> {
    save(name, mediaType)
    val entry = store.entries.single { it.name == name }
    store.forget(name)
    return entry.folder to entry.type
  }

  @Test
  fun `puts each kind of file where a person looks for it`() {
    assertEquals("Pictures/tsynapse" to "image/jpeg", placeOf("photo.jpg", "image/jpeg"))
    assertEquals("Movies/tsynapse" to "video/mp4", placeOf("film.mp4", "video/mp4"))
    assertEquals("Download/tsynapse" to "application/pdf", placeOf("paper.pdf", "application/pdf"))
    assertEquals("Pictures/tsynapse" to "image/jpeg", placeOf("unknown.jpg", "application/octet-stream"))
    assertEquals("Pictures/tsynapse" to "image/png", placeOf("without extension", "image/png"))
  }

  @Test
  fun `a name keeps its extension, whatever the type says`() {
    assertEquals("Download/tsynapse" to "video/mp2ts", placeOf("code.ts", "text/plain; charset=utf-8"))
    assertEquals("Download/tsynapse" to "application/octet-stream", placeOf("notes.strange", "text/plain"))
    assertEquals("Download/tsynapse" to "application/octet-stream", placeOf("file", null))
  }

  @Test
  fun `nobody sees a file before all of it is there`() {
    val content = bytes(3 shl 20)
    val file = File(context.cacheDir, "photo.jpg").apply { writeBytes(content) }
    val seen = mutableListOf<Long>()
    val (entry, folder) = checkNotNull(runBlocking { folders.store(file, "image/jpeg", copied = seen::add) })
    assertEquals(listOf(1L shl 20, 2L shl 20, 3L shl 20), seen)
    assertTrue(store.shown.isEmpty())
    assertTrue(folders.show(entry))
    assertArrayEquals(content, store.shown.getValue("Pictures/tsynapse/photo.jpg").content)
    assertEquals("Pictures/tsynapse", folder)
    assertTrue(folders.has(entry))
    store.forget("photo.jpg")
    assertFalse(folders.has(entry))
    assertFalse(folders.show(entry))
  }

  @Test
  fun `finds another name when Android has no free one left`() {
    store.refuses = { it.getAsString(MediaColumns.DISPLAY_NAME) == "image.jpg" }
    save("image.jpg", "image/jpeg")
    assertTrue(store.entries.single().name.matches(Regex("""image \d{8}-\d{6}\.jpg""")))
    store.refuses = { true }
    assertNull(save("image.jpg", "image/jpeg"))
  }

  @Test
  fun `what was sent together gets its own folder, pictures stay with the others`() {
    assertEquals("Download/tsynapse/Trip/maps", save("paper.pdf", "application/pdf", "Trip/maps")?.folder)
    assertEquals("Pictures/tsynapse", save("photo.jpg", "image/jpeg", "Trip/maps")?.folder)
    store.refuses = { "Trip" in it.getAsString(MediaColumns.RELATIVE_PATH) }
    assertEquals("Download/tsynapse", save("second.pdf", "application/pdf", "Trip/maps")?.folder)
  }

  @Test
  fun `a folder of the sender never leads out of ours`() {
    val file = Transfer("a", Direction.DOWNLOAD, "http://hub.test", "a.pdf", 1, 0)
    fun placeOf(name: String, folder: String?) = file.copy(group = SentGroup("key", name, 1), folder = folder).folderOnPhone
    assertNull(file.folderOnPhone)
    assertEquals("Trip", placeOf("Trip", null))
    assertEquals("Trip/a/b", placeOf("Trip", "a/b"))
    assertEquals("file/file/etc", placeOf("..", "../etc"))
    assertEquals("_etc/a_b", placeOf("/etc", "a:b"))
  }

  @Test
  fun `leaves nothing behind when the phone is full`() {
    store.isFull = true
    assertThrows(IOException::class.java) { save("photo.jpg", "image/jpeg") }
    assertTrue(store.entries.isEmpty())
  }
}
