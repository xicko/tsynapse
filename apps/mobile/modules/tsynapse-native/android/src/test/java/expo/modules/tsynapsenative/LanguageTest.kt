package expo.modules.tsynapsenative

import android.app.Application
import android.app.NotificationManager
import android.content.res.Configuration
import android.os.LocaleList
import expo.modules.tsynapsenative.testing.Fixture
import expo.modules.tsynapsenative.testing.TestServices
import expo.modules.tsynapsenative.testing.context
import expo.modules.tsynapsenative.transfers.span
import expo.modules.tsynapsenative.wireless.PairingNotice
import expo.modules.tsynapsenative.wireless.PairingStep
import kotlinx.coroutines.runBlocking
import org.junit.After
import org.junit.Assert.assertEquals
import org.junit.Assert.assertTrue
import org.junit.Test
import org.junit.runner.RunWith
import org.robolectric.RobolectricTestRunner
import org.robolectric.RuntimeEnvironment

@RunWith(RobolectricTestRunner::class)
class LanguageTest {
  private val channels = context.getSystemService(NotificationManager::class.java)

  private fun nameOfTheChat() = channels.getNotificationChannel("notes").name

  private val inMongolian = context.createConfigurationContext(
    Configuration().apply { setLocales(LocaleList.forLanguageTags("mn")) },
  )

  private fun howToPair() = PairingNotice(inMongolian, "Desk", lacksDeveloperOptions = false).of(PairingStep.Looking)
    .extras.getCharSequence("android.text").toString()

  private val languagesBefore = LocaleList.getDefault()

  @After
  fun speakAsBefore() = LocaleList.setDefault(languagesBefore)

  @Test
  fun `the names of the channels change with the language`() = TestServices().use {
    val listeners = TsynapseNativePackage().createApplicationLifecycleListeners(context)
    listeners.forEach { it.onCreate(context as Application) }
    assertEquals("Chat", nameOfTheChat())
    RuntimeEnvironment.setQualifiers("mn")
    listeners.forEach { it.onConfigurationChanged(context.resources.configuration) }
    assertEquals("Чат", nameOfTheChat())
  }

  @Test
  fun `a setting is named as the phone writes it`() {
    assertTrue(howToPair(), "“Pair device with pairing code” дээр дарна уу" in howToPair())
    RuntimeEnvironment.setQualifiers("mn")
    assertTrue(howToPair(), "“Хослуулах кодоор төхөөрөмжийг хослуулна уу” дээр дарна уу" in howToPair())
  }

  @Test
  fun `counts in Mongolian`() {
    RuntimeEnvironment.setQualifiers("mn")
    assertEquals(listOf("минут хүрэхгүй", "1 өдөр", "3 өдөр"), listOf(59L, 90_000, 270_000).map(context.resources::span))
  }

  @Test
  fun `the hub is asked in the language of the phone`() {
    LocaleList.setDefault(LocaleList.forLanguageTags("mn"))
    Fixture(limitMillis = 60_000).use { fixture ->
      runBlocking { fixture.api.me(fixture.hub.url) }
      assertEquals("mn", fixture.hub.requests.single().language)
    }
  }
}
