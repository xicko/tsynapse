package expo.modules.tsynapsenative.mirror

import org.json.JSONObject
import org.junit.Assert.assertEquals
import org.junit.Assert.assertFalse
import org.junit.Assert.assertTrue
import org.junit.Test
import org.junit.runner.RunWith
import org.robolectric.RobolectricTestRunner
import java.util.Locale
import java.util.TimeZone

@RunWith(RobolectricTestRunner::class)
class MirroredNotificationTest {
  private val full = MirroredNotification(
    appId = "org.example.chat",
    appName = "Example Chat",
    title = "Ana",
    body = "Lunch \"today\"?\n\u2028ok",
    conversation = "Friends",
    postedAt = 1_767_323_045_678,
    channelId = "messages",
    channelName = "Messages",
    category = "msg",
  )

  private fun payload(notification: MirroredNotification) = JSONObject(notification.toJson())

  @Test
  fun `has every field of the contract`() {
    val sent = payload(full)
    assertEquals("android", sent.getString("platform"))
    assertEquals("org.example.chat", sent.getString("appId"))
    assertEquals("Example Chat", sent.getString("appName"))
    assertEquals("Ana", sent.getString("title"))
    assertEquals("Lunch \"today\"?\n\u2028ok", sent.getString("body"))
    assertEquals("Friends", sent.getString("conversation"))
    assertEquals("2026-01-02T03:04:05.678Z", sent.getString("postedAt"))
    assertEquals("messages", sent.getString("channelId"))
    assertEquals("Messages", sent.getString("channelName"))
    assertEquals("msg", sent.getString("category"))
    assertEquals(10, sent.length())
  }

  @Test
  fun `leaves empty fields out`() {
    val sent = payload(full.copy(appName = "", title = " ", conversation = "", channelId = "", channelName = "", category = ""))
    assertEquals(setOf("platform", "appId", "body", "postedAt"), sent.keys().asSequence().toSet())
  }

  @Test
  fun `shortens long text to the limits of the hub`() {
    val sent = payload(
      full.copy(
        appName = "n".repeat(300),
        title = "t".repeat(1_001),
        body = "b".repeat(20_000),
        conversation = "c".repeat(5_000),
      ),
    )
    assertEquals(255, sent.getString("appName").length)
    assertEquals(1_000, sent.getString("title").length)
    assertEquals(10_000, sent.getString("body").length)
    assertEquals(1_000, sent.getString("conversation").length)
    assertTrue(sent.getString("body").endsWith("b…"))
    assertEquals("t".repeat(1_000), payload(full.copy(title = "t".repeat(1_000))).getString("title"))
  }

  @Test
  fun `never cuts a character in two`() {
    val shortened = "😀".repeat(12).shortenedTo(10)
    assertEquals("😀".repeat(9) + "…", shortened)
    assertFalse(shortened.dropLast(1).last().isHighSurrogate())
    assertEquals("😀".repeat(10), "😀".repeat(10).shortenedTo(10))
  }

  @Test
  fun `writes the time the same way in every language and time zone`() {
    val locale = Locale.getDefault()
    val zone = TimeZone.getDefault()
    try {
      Locale.setDefault(Locale.forLanguageTag("ar-EG-u-nu-arab"))
      TimeZone.setDefault(TimeZone.getTimeZone("Asia/Tokyo"))
      assertEquals("2026-01-02T03:04:05.678Z", payload(full).getString("postedAt"))
    } finally {
      Locale.setDefault(locale)
      TimeZone.setDefault(zone)
    }
  }
}
