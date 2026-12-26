package expo.modules.tsynapsenative.share

import android.content.Intent
import android.content.pm.PackageManager
import android.net.Uri
import expo.modules.tsynapsenative.documents.Documents
import expo.modules.tsynapsenative.documents.HeldDocuments
import expo.modules.tsynapsenative.testing.FakeDocuments
import expo.modules.tsynapsenative.testing.Fixture
import expo.modules.tsynapsenative.testing.context
import org.junit.Assert.assertEquals
import org.junit.Assert.assertFalse
import org.junit.Assert.assertNull
import org.junit.Assert.assertTrue
import org.junit.Test
import org.junit.runner.RunWith
import org.robolectric.RobolectricTestRunner

@RunWith(RobolectricTestRunner::class)
class SharedIntentTest {
  private fun photo(number: Int): Uri = Uri.parse("content://gallery.test/photo/$number")

  private fun one(file: Uri) = Intent(Intent.ACTION_SEND).setType("image/jpeg").putExtra(Intent.EXTRA_STREAM, file)

  private fun many(files: List<Uri>) =
    Intent(Intent.ACTION_SEND_MULTIPLE).setType("*/*").putParcelableArrayListExtra(Intent.EXTRA_STREAM, ArrayList(files))

  private fun text(text: CharSequence?, subject: String? = null) =
    Intent(Intent.ACTION_SEND).setType("text/plain").putExtra(Intent.EXTRA_TEXT, text).putExtra(Intent.EXTRA_SUBJECT, subject)

  private fun take(intent: Intent?) = takeShared(context, intent)

  @Test
  fun `takes one file and many files, each intent once`() {
    val alone = one(photo(1))
    assertEquals(Shared(listOf(photo(1)), 0, null), take(alone))
    assertNull(take(alone))
    assertEquals(Shared(listOf(photo(1), photo(2)), 0, null), take(many(listOf(photo(1), photo(2), photo(1)))))
  }

  @Test
  fun `files for a target in the share sheet say which one`() {
    val intent = one(photo(1)).putExtra(Intent.EXTRA_SHORTCUT_ID, "token")
    assertEquals(Shared(listOf(photo(1)), 0, null, "token"), take(intent))
  }

  @Test
  fun `takes the words that come with a picture, but not its title`() {
    val intent = one(photo(1)).putExtra(Intent.EXTRA_TEXT, " Look at this\n").putExtra(Intent.EXTRA_SUBJECT, "photo.jpg")
    assertEquals(Shared(listOf(photo(1)), 0, "Look at this"), take(intent))
    assertNull(take(one(photo(1)).putExtra(Intent.EXTRA_SUBJECT, "photo.jpg"))?.text)
  }

  @Test
  fun `takes a hundred files and counts the others`() {
    val shared = checkNotNull(take(many(List(130, ::photo))))
    assertEquals(listOf(100, 30), listOf(shared.files.size, shared.refused))
  }

  @Test
  fun `takes text, and the title of a page apart from its address`() {
    val address = "https://example.test/page"
    assertEquals("Milk", take(text(StringBuilder(" Milk\n")))?.text)
    assertEquals(Shared(emptyList(), 0, address, title = "A page"), take(text(address, "A page")))
    assertEquals(Shared(emptyList(), 0, "A page: $address"), take(text("A page: $address", "A page")))
    assertEquals(Shared(emptyList(), 0, "Only a title"), take(text(null, "Only a title")))
    assertNull(take(text("  ")))
  }

  @Test
  fun `knows a text that was cut on the way`() {
    val lengths = listOf(99_998, 99_999, 100_000, 100_001)
    assertEquals(listOf(false, true, true, true), lengths.map { take(text("a".repeat(it)))?.isCut })
  }

  @Test
  fun `never opens the files of this app or a path for another app`() {
    val own = checkNotNull(
      context.packageManager.getPackageInfo(context.packageName, PackageManager.GET_PROVIDERS).providers,
    ).first().authority
    val refused = listOf("content://$own/secret", "content://0@$own/secret", "file:///data/data/app/secret", "content:")
    val shared = take(many(refused.map(Uri::parse) + photo(1)))
    assertEquals(Shared(listOf(photo(1)), refused.size, null), shared)
  }

  @Test
  fun `ignores what is no share and what comes back from the recent apps`() {
    assertNull(take(null))
    assertNull(take(Intent(Intent.ACTION_MAIN).putExtra(Intent.EXTRA_TEXT, "Milk")))
    assertNull(take(text("Milk").addFlags(Intent.FLAG_ACTIVITY_LAUNCHED_FROM_HISTORY)))
    assertNull(take(Intent(Intent.ACTION_SEND).putExtra(Intent.EXTRA_STREAM, "no address")))
  }

  @Test
  fun `a share that Android gives back after it ended the app is not new`() = Fixture().use { fixture ->
    val shared = "1 7 ${take(one(photo(1))).hashCode()}"
    assertTrue(fixture.settings.rememberShare(shared))
    assertFalse(fixture.settings.rememberShare("1 7 ${take(one(photo(1))).hashCode()}"))
    assertTrue(fixture.settings.rememberShare("1 8 ${take(one(photo(1))).hashCode()}"))
  }

  @Test
  fun `describes a shared file, and leaves out one that is gone`() {
    val provider = FakeDocuments.install()
    val held = HeldDocuments(Documents(context)) { false }
    val film = provider.store("film.mp4", byteArrayOf(1, 2, 3))
    val described = checkNotNull(held.pickUp(film))
    assertEquals(listOf("film.mp4", 3L, "video/mp4"), listOf("name", "sizeBytes", "mediaType").map(described::get))
    assertNull(held.pickUp(Uri.parse("content://${film.authority}/document/gone")))
  }
}
