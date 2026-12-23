package expo.modules.tsynapsenative.documents

import android.net.Uri
import expo.modules.tsynapsenative.testing.DOCUMENTS
import expo.modules.tsynapsenative.testing.FakeDocuments
import expo.modules.tsynapsenative.testing.context
import org.junit.Assert.assertArrayEquals
import org.junit.Assert.assertEquals
import org.junit.Assert.assertFalse
import org.junit.Assert.assertNull
import org.junit.Assert.assertThrows
import org.junit.Assert.assertTrue
import org.junit.Rule
import org.junit.Test
import org.junit.rules.TemporaryFolder
import org.junit.runner.RunWith
import org.robolectric.RobolectricTestRunner
import java.io.File
import java.io.IOException

@RunWith(RobolectricTestRunner::class)
class DocumentsTest {
  @get:Rule
  val folder = TemporaryFolder()

  private val provider = FakeDocuments.install()
  private val documents = Documents(context)
  private val content = ByteArray(5_000) { it.toByte() }

  private fun accessible(): Set<Uri> = context.contentResolver.persistedUriPermissions.map { it.uri }.toSet()

  @Test
  fun `describes a file without reading it`() {
    val uri = provider.store("video.mp4", content)
    assertEquals(Document(uri, "video.mp4", "video/mp4", 5_000, 1_000), documents.describe(uri))
  }

  @Test
  fun `measures a file whose size the provider does not name`() {
    val uri = provider.store("video.mp4", content)
    provider.stored.getValue("video.mp4").size = null
    assertEquals(5_000L, documents.describe(uri)?.size)
  }

  @Test
  fun `notices that a file changed or is gone`() {
    val uri = provider.store("video.mp4", content)
    val document = provider.stored.getValue("video.mp4")
    assertTrue(documents.isUnchanged(uri, 5_000, 1_000))
    assertTrue(documents.isUnchanged(uri, 5_000, null))
    assertFalse(documents.isUnchanged(uri, 4_999, 1_000))
    document.modifiedAt = 2_000
    assertFalse(documents.isUnchanged(uri, 5_000, 1_000))
    provider.stored.clear()
    assertNull(documents.describe(uri))
    assertFalse(documents.isUnchanged(uri, 5_000, null))
  }

  @Test
  fun `notices a change on this phone that the index has not seen`() {
    val here = Documents(context, storedHere = setOf(DOCUMENTS))
    val uri = provider.store("video.mp4", content)
    val document = provider.stored.getValue("video.mp4")
    assertTrue(here.isUnchanged(uri, 5_000, null))
    document.file.appendText("more")
    assertEquals(5_000L, document.size)
    assertTrue(documents.isUnchanged(uri, 5_000, null))
    assertFalse(here.isUnchanged(uri, 5_000, null))
    document.file.delete()
    assertNull(here.describe(uri))
  }

  @Test
  fun `keeps access until it is given back`() {
    val files = listOf("a", "b", "c").map { provider.store(it, content) }
    files.forEach { assertTrue(documents.keepAccess(it)) }
    documents.giveAccessBack(files[0])
    assertEquals(files.drop(1).toSet(), accessible())
    documents.giveBackAllBut(setOf(files[2]))
    assertEquals(setOf(files[2]), accessible())
  }

  @Test
  fun `takes no more access than Android keeps`() {
    val few = Documents(context, mostPermissions = 2)
    assertEquals(listOf(true, true, false), listOf("a", "b", "c").map { few.keepAccess(provider.store(it, content)) })
  }

  @Test
  fun `copies a file and leaves nothing behind when that fails`() {
    val uri = provider.store("video.mp4", content)
    val target = File(folder.root, "uploads/copy")
    documents.copy(uri, target)
    assertArrayEquals(content, target.readBytes())
    target.delete()
    provider.stored.getValue("video.mp4").file.delete()
    assertThrows(IOException::class.java) { documents.copy(uri, target) }
    assertFalse(target.exists())
  }

  @Test
  fun `says that there is no room before it copies`() {
    val uri = provider.store("video.mp4", content)
    provider.stored.getValue("video.mp4").size = Long.MAX_VALUE / 2
    assertThrows(NoRoomException::class.java) { documents.copy(uri, File(folder.root, "copy")) }
  }
}
