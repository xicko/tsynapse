package expo.modules.tsynapsenative.push

import android.content.Intent
import org.junit.Assert.assertEquals
import org.junit.Assert.assertNull
import org.junit.Test
import org.junit.runner.RunWith
import org.robolectric.RobolectricTestRunner

@RunWith(RobolectricTestRunner::class)
class OpenedMessagesTest {
  private fun opened(vararg extras: Pair<String, String>) = Intent().apply {
    extras.forEach { (name, value) -> putExtra(name, value) }
  }

  @Test
  fun `reads a message once`() {
    val intent = opened("category" to "files", "fileId" to "file-1", "google.message_id" to "1")
    assertEquals(mapOf("category" to "files", "fileId" to "file-1"), takeOpenedMessage(intent))
    assertNull(takeOpenedMessage(intent))
  }

  @Test
  fun `ignores an app that was opened in another way`() {
    assertNull(takeOpenedMessage(null))
    assertNull(takeOpenedMessage(Intent()))
    assertNull(takeOpenedMessage(opened("fileId" to "file-1")))
    assertNull(takeOpenedMessage(opened("category" to "x".repeat(10_000))))
  }

  @Test
  fun `ignores a message that was opened before and comes back from the recent apps`() {
    val intent = opened("category" to "files").addFlags(Intent.FLAG_ACTIVITY_LAUNCHED_FROM_HISTORY)
    assertNull(takeOpenedMessage(intent))
  }

  @Test
  fun `knows the channels of the hub`() {
    assertEquals("urgent", Channels.forMessage("urgent"))
    assertEquals("default", Channels.forMessage("default"))
    assertEquals("default", Channels.forMessage("something new"))
    assertEquals("default", Channels.forMessage(null))
  }
}
