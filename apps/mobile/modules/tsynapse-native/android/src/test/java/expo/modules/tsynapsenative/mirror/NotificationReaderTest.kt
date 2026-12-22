package expo.modules.tsynapsenative.mirror

import android.content.pm.ApplicationInfo
import android.content.pm.PackageInfo
import androidx.core.app.NotificationCompat
import androidx.core.app.Person
import expo.modules.tsynapsenative.testing.CHAT
import expo.modules.tsynapsenative.testing.context
import expo.modules.tsynapsenative.testing.posted
import org.junit.Assert.assertEquals
import org.junit.Assert.assertNull
import org.junit.Test
import org.junit.runner.RunWith
import org.robolectric.RobolectricTestRunner
import org.robolectric.Shadows.shadowOf

@RunWith(RobolectricTestRunner::class)
class NotificationReaderTest {
  private val reader = NotificationReader(context.packageManager)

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
      MirroredNotification(CHAT, "Example Chat", "Ana", "Lunch?", "", 1_767_323_045_678),
      reader.read(posted()),
    )
  }

  @Test
  fun `an app that cannot be looked up has no name`() {
    assertEquals("", reader.read(posted(app = "org.example.hidden"))?.appName)
  }

  @Test
  fun `prefers the long text`() {
    val long = posted { setStyle(NotificationCompat.BigTextStyle().bigText("Lunch at noon by the river?")) }
    assertEquals("Lunch at noon by the river?", reader.read(long)?.body)
  }

  @Test
  fun `joins lines when there is no text`() {
    val lines = posted(text = null) {
      setStyle(NotificationCompat.InboxStyle().addLine("First").addLine("Second"))
    }
    assertEquals("First\nSecond", reader.read(lines)?.body)
  }

  @Test
  fun `reads the name of a conversation`() {
    val sender = Person.Builder().setName("Ana").build()
    val message = posted {
      setStyle(
        NotificationCompat.MessagingStyle(sender)
          .setConversationTitle("Friends")
          .setGroupConversation(true)
          .addMessage("Lunch?", 1_000, sender)
      )
    }
    assertEquals("Friends", reader.read(message)?.conversation)
  }

  @Test
  fun `ignores a notification without text`() {
    assertNull(reader.read(posted(title = null, text = null)))
    assertNull(reader.read(posted(title = " ", text = "\n")))
    assertEquals("Ana", reader.read(posted(text = null))?.title)
  }
}
