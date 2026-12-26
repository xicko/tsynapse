package expo.modules.tsynapsenative.documents

import android.content.Intent
import android.net.Uri
import expo.modules.tsynapsenative.testing.FakeDocuments
import expo.modules.tsynapsenative.testing.context
import org.junit.Assert.assertArrayEquals
import org.junit.Assert.assertEquals
import org.junit.Assert.assertThrows
import org.junit.Assert.assertTrue
import org.junit.Test
import org.junit.runner.RunWith
import org.robolectric.RobolectricTestRunner

@RunWith(RobolectricTestRunner::class)
class FolderReaderTest {
  private val waiting = mutableSetOf<Uri>()
  private val provider = FakeDocuments.install()
  private val documents = Documents(context, mostPermissions = 2)
  private val held = HeldDocuments(documents) { grant -> waiting.any { "$it/".startsWith("$grant/") } }
  private val folders = FolderReader(context.contentResolver, documents)
  private val content = byteArrayOf(1, 2, 3)
  private val trip = listOf("Trip/map.pdf", "Trip/.nomedia", "Trip/sea/one.jpg", "Trip/sea/deep/two.jpg")

  private fun pick(tree: Uri, most: Int = 500, mostCounted: Int = 10_000) =
    held.pickUpFolder(tree) { folders.read(tree, most, mostCounted) }

  @Test
  fun `finds every file with the folders above it`() {
    val tree = provider.storeTree(trip, content)
    val found = folders.read(tree, 500, 10_000)
    assertEquals(
      listOf("Trip/map.pdf", "Trip/sea/one.jpg", "Trip/sea/deep/two.jpg"),
      found.map { "${it.folder}/${it.document.name}" },
    )
    val (first) = found.map { it.document }
    assertEquals(listOf(3L, 1_000L, "video/mp4"), listOf(first.size, first.modifiedAt, first.mediaType))
    assertArrayEquals(content, documents.open(first.uri).use { it.readBytes() })
  }

  @Test
  fun `counts a folder with too many files, up to a point`() {
    val tree = provider.storeTree(trip, content)
    val tooMany = { most: Int, mostCounted: Int ->
      assertThrows(TooManyFilesException::class.java) { pick(tree, most, mostCounted) }.count
    }
    assertEquals(3, tooMany(1, 10_000))
    assertEquals(2, tooMany(1, 1))
    assertTrue(documents.accessible().isEmpty())
  }

  @Test
  fun `one permission is enough for a whole folder, and stays as long as one file needs it`() {
    val tree = provider.storeTree(trip, content)
    val files = pick(tree)
    assertEquals(listOf(true, true, true), files.map { it["lasts"] })
    assertEquals(listOf(tree), documents.accessible())
    val uris = files.map { Uri.parse(it["uri"] as String) }
    waiting += uris[2]
    uris.forEach(held::putDown)
    assertEquals(listOf(tree), documents.accessible())
    waiting.clear()
    held.giveBackUnlessUsed(uris[2])
    assertTrue(documents.accessible().isEmpty())
  }

  @Test
  fun `leaves the folders of other parts of the app alone`() {
    val tree = provider.storeTree(trip, content)
    val both = Intent.FLAG_GRANT_READ_URI_PERMISSION or Intent.FLAG_GRANT_WRITE_URI_PERMISSION
    context.contentResolver.takePersistableUriPermission(tree, both)
    held.giveBackUnused()
    assertEquals(1, context.contentResolver.persistedUriPermissions.size)
  }
}
