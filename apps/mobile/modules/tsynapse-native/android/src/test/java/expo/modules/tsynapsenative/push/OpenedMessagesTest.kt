package expo.modules.tsynapsenative.push

import android.content.Intent
import android.os.Parcel
import android.os.Parcelable
import org.junit.Assert.assertEquals
import org.junit.Assert.assertNull
import org.junit.Test
import org.junit.runner.RunWith
import org.robolectric.RobolectricTestRunner
import org.robolectric.annotation.Config

private class OnlyAnotherAppKnows : Parcelable {
  override fun describeContents() = 0

  override fun writeToParcel(target: Parcel, flags: Int) = target.writeInt(1)
}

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
  fun `keeps the id of what was sent together`() {
    val data = mapOf("category" to "files", "groupId" to "group-1")
    assertEquals(data, take(opened(*data.toList().toTypedArray())))
  }

  @Test
  fun `keeps the ids of an agent session`() {
    val data = mapOf("category" to "agents", "sessionId" to "session-1", "approvalId" to "approval-1")
    assertEquals(data, take(opened(*data.toList().toTypedArray(), "from" to "sender-1")))
  }

  @Test
  fun `keeps the chat of a message`() {
    val data = mapOf("category" to "note", "noteId" to "note-1", "chatWith" to "desk-1")
    assertEquals(data, take(opened(*data.toList().toTypedArray())))
  }

  @Test
  fun `keeps the place of a pull request`() {
    val data = mapOf("category" to "agents", "projectId" to "project-1", "pullRequest" to "12")
    assertEquals(data, take(opened(*data.toList().toTypedArray())))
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
  @Config(sdk = [31, 35])
  fun `ignores what only another app can read`() {
    fun received(vararg names: String): Intent {
      val sent = Intent()
      names.forEach { sent.putExtra(it, OnlyAnotherAppKnows()) }
      val parcel = Parcel.obtain()
      sent.writeToParcel(parcel, 0)
      parcel.setDataPosition(0)
      return Intent.CREATOR.createFromParcel(parcel)
    }
    assertNull(takeReadMessage(received("unknown")))
    assertNull(takeReadMessage(received("tsynapse.read-key")))
    assertNull(take(received("unknown")))
    assertNull(take(received("category", "google.message_id")))
  }

  @Test
  fun `each kind of message has a channel of its own`() {
    fun channel(category: String?, vararg more: Pair<String, String>) =
      Channels.forMessage("urgent", listOfNotNull(category?.let { "category" to it }, *more).toMap())
    assertEquals("approvals", channel("agents", "approvalId" to "a1"))
    assertEquals(
      listOf("agents", "agents", "notes", "files", "jobs", "jobs", "devices", "devices", "mirrored", "problems", "problems"),
      listOf("agents", "morning", "note", "files", "jobs", "rules", "devices", "computers", "notification", "problems", "hub-back")
        .map { channel(it) },
    )
    assertEquals(listOf("default", "default"), listOf("something new", null).map { channel(it) })
    assertEquals("quiet", Channels.forMessage("quiet", mapOf("category" to "notification")))
  }
}
