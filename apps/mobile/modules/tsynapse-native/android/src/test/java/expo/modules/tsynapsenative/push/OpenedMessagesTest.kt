package expo.modules.tsynapsenative.push

import android.content.Intent
import org.junit.Assert.assertEquals
import org.junit.Assert.assertNull
import org.junit.Test
import org.junit.runner.RunWith
import org.robolectric.RobolectricTestRunner

@RunWith(RobolectricTestRunner::class)
class OpenedMessagesTest {
  private val opened = mutableSetOf<String>()

  private fun take(intent: Intent?) = takeOpenedMessage(intent, opened::add)

  private fun opened(vararg extras: Pair<String, String>) = Intent().apply {
    extras.forEach { (name, value) -> putExtra(name, value) }
  }

  @Test
  fun `reads a message once`() {
    val intent = opened("category" to "files", "fileId" to "file-1", "google.message_id" to "1")
    assertEquals(mapOf("category" to "files", "fileId" to "file-1"), take(intent))
    assertNull(take(intent))
  }

  @Test
  fun `ignores a message that was opened before Android ended the app`() {
    fun again(id: String) = opened("category" to "files", "google.message_id" to id)
    assertEquals(mapOf("category" to "files"), take(again("1")))
    assertEquals(mapOf("category" to "files"), take(again("2")))
    assertNull(take(again("1")))
    assertNull(take(opened("category" to "files", "google.message_id" to "x".repeat(10_000))))
  }

  @Test
  fun `keeps the ids of an agent session`() {
    val data = mapOf("category" to "agents", "sessionId" to "session-1", "approvalId" to "approval-1")
    assertEquals(data, take(opened(*data.toList().toTypedArray(), "from" to "sender-1")))
  }

  @Test
  fun `ignores an app that was opened in another way`() {
    assertNull(take(null))
    assertNull(take(Intent()))
    assertNull(take(opened("fileId" to "file-1")))
    assertNull(take(opened("category" to "x".repeat(10_000))))
  }

  @Test
  fun `ignores a message that was opened before and comes back from the recent apps`() {
    val intent = opened("category" to "files").addFlags(Intent.FLAG_ACTIVITY_LAUNCHED_FROM_HISTORY)
    assertNull(take(intent))
  }

  @Test
  fun `knows the channels of the hub`() {
    assertEquals("urgent", Channels.forMessage("urgent"))
    assertEquals("default", Channels.forMessage("default"))
    assertEquals("quiet", Channels.forMessage("quiet"))
    assertEquals("default", Channels.forMessage("something new"))
    assertEquals("default", Channels.forMessage(null))
  }
}
