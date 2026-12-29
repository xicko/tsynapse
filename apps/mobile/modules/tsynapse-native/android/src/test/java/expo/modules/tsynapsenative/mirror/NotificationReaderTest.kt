package expo.modules.tsynapsenative.mirror

import android.content.pm.ApplicationInfo
import android.content.pm.PackageInfo
import android.net.Uri
import android.service.notification.StatusBarNotification
import androidx.core.app.NotificationCompat
import androidx.core.app.Person
import expo.modules.tsynapsenative.testing.CHAT
import expo.modules.tsynapsenative.testing.context
import expo.modules.tsynapsenative.testing.posted
import org.junit.Assert.assertEquals
import org.junit.Assert.assertFalse
import org.junit.Assert.assertNull
import org.junit.Assert.assertTrue
import org.junit.Test
import org.junit.runner.RunWith
import org.robolectric.RobolectricTestRunner
import org.robolectric.Shadows.shadowOf

@RunWith(RobolectricTestRunner::class)
class NotificationReaderTest {
  private val reader = NotificationReader(context.packageManager)

  private fun whole(posted: StatusBarNotification) = (reader.read(posted) as? NotificationReading.Whole)?.content

  private fun install(app: String, label: String) {
    val installed = PackageInfo().apply {
      packageName = app
      applicationInfo = ApplicationInfo().apply {
        packageName = app
        nonLocalizedLabel = label
      }
    }
    shadowOf(context.packageManager).installPackage(installed)
  }

  @Test
  fun `reads the real package, the name of the app and the text`() {
    install(CHAT, "Example Chat")
    assertEquals(
      MirroredNotification(CHAT, "Example Chat", "Ana", "Lunch?", "", 1_767_323_045_678, channelId = "messages"),
      whole(posted()),
    )
  }

  @Test
  fun `a line of a chat has the channel of its notification`() {
    val ana = Person.Builder().setName("Ana").build()
    val owner = Person.Builder().setName("Me").build()
    val chat = posted { setStyle(NotificationCompat.MessagingStyle(owner).addMessage("Lunch?", 1_000, ana)) }
    val line = (reader.read(chat, channelName = "Messages") as NotificationReading.Chat).messages.single().content
    assertEquals("messages" to "Messages", line.channelId to line.channelName)
  }

  @Test
  fun `an app that cannot be looked up has no name`() {
    assertEquals("", whole(posted(app = "org.example.hidden"))?.appName)
  }

  @Test
  fun `does not pass on the words of Android as if the app had written them`() {
    val careful = NotificationReader(context.packageManager, replacementText = "Sensitive content hidden")
    val hidden = careful.read(posted(title = "Bank", text = "Sensitive content hidden")) as NotificationReading.Whole
    assertTrue(hidden.isHidden)
    assertEquals("Bank: Text hidden by Android", "${hidden.content.title}: ${hidden.content.body}")
    assertFalse((careful.read(posted()) as NotificationReading.Whole).isHidden)
  }

  @Test
  fun `prefers the long text`() {
    val long = posted { setStyle(NotificationCompat.BigTextStyle().bigText("Lunch at noon by the river?")) }
    assertEquals("Lunch at noon by the river?", whole(long)?.body)
  }

  @Test
  fun `joins lines when there is no text`() {
    val lines = posted(text = null) {
      setStyle(NotificationCompat.InboxStyle().addLine("First").addLine("Second"))
    }
    assertEquals("First\nSecond", whole(lines)?.body)
  }

  @Test
  fun `reads the name of a conversation`() {
    val sender = Person.Builder().setName("Ana").build()
    val message = posted {
      setStyle(
        NotificationCompat.MessagingStyle(sender)
          .setConversationTitle("Friends")
          .setGroupConversation(true)
          .addMessage("Lunch?", 1_000, sender),
      )
    }
    assertEquals("Friends", whole(message)?.conversation)
  }

  @Test
  fun `reads who wrote what, with a word for a picture and a time that can be true`() {
    val owner = Person.Builder().setName("Me").build()
    val ana = Person.Builder().setName("Ana").build()
    val picture = NotificationCompat.MessagingStyle.Message("", 2_000, ana).setData("image/jpeg", Uri.EMPTY)
    val chat = posted(title = "Ana", postTime = 10_000) {
      setStyle(
        NotificationCompat.MessagingStyle(owner)
          .addMessage("Look!", 1_000, ana)
          .addMessage(picture)
          .addMessage("Nice", 3_000, owner)
          .addMessage("From next year", 99_000_000, ana),
      )
    }
    val messages = (reader.read(chat) as NotificationReading.Chat).messages.map { it.content }
    assertEquals(listOf("Look!", "Picture", "From next year"), messages.map { it.body })
    assertEquals(listOf(1_000L, 2_000L, 10_000L), messages.map { it.postedAt })
    assertEquals(setOf("Ana"), messages.map { it.title }.toSet())
  }

  @Test
  fun `ignores a notification without text`() {
    assertNull(reader.read(posted(title = null, text = null)))
    assertNull(reader.read(posted(title = " ", text = "\n")))
    assertEquals("Ana", whole(posted(text = null))?.title)
  }
}
