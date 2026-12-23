package expo.modules.tsynapsenative.documents

import android.net.Uri
import expo.modules.tsynapsenative.testing.FakeDocuments
import expo.modules.tsynapsenative.testing.context
import org.junit.Assert.assertEquals
import org.junit.Assert.assertFalse
import org.junit.Assert.assertTrue
import org.junit.Test
import org.junit.runner.RunWith
import org.robolectric.RobolectricTestRunner

@RunWith(RobolectricTestRunner::class)
class HeldDocumentsTest {
  private val waiting = mutableSetOf<Uri>()
  private val provider = FakeDocuments.install()
  private val documents = Documents(context, mostPermissions = 2)
  private val held = HeldDocuments(documents) { Uri.parse(it) in waiting }
  private val film = provider.store("film.mp4", byteArrayOf(1))
  private val photo = provider.store("photo.jpg", byteArrayOf(2))

  @Test
  fun `keeps a file until neither the sheet nor a transfer needs it`() {
    assertTrue(held.take(film))
    waiting += film
    held.putDown(film)
    assertEquals(listOf(film), documents.accessible())
    waiting -= film
    held.giveBackUnlessUsed(film)
    assertTrue(documents.accessible().isEmpty())
  }

  @Test
  fun `a file chosen twice stays until both are put down`() {
    repeat(2) { assertTrue(held.take(film)) }
    held.putDown(film)
    assertEquals(listOf(film), documents.accessible())
    held.putDown(film)
    assertTrue(documents.accessible().isEmpty())
  }

  @Test
  fun `says when Android keeps no more files and gives back what nothing needs`() {
    documents.keepAccess(film)
    documents.keepAccess(photo)
    assertFalse(held.take(provider.store("more.mp4", byteArrayOf(3))))
    waiting += film
    held.giveBackUnused()
    assertEquals(listOf(film), documents.accessible())
  }
}
