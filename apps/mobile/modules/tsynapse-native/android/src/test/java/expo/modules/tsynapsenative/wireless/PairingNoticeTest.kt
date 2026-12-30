package expo.modules.tsynapsenative.wireless

import android.app.Notification
import android.content.Intent
import android.os.Bundle
import androidx.core.app.NotificationCompat
import androidx.core.app.RemoteInput
import expo.modules.tsynapsenative.testing.context
import expo.modules.tsynapsenative.wirelessDebuggingSettings
import org.junit.Assert.assertEquals
import org.junit.Assert.assertFalse
import org.junit.Assert.assertNull
import org.junit.Assert.assertTrue
import org.junit.Test
import org.junit.runner.RunWith
import org.robolectric.RobolectricTestRunner
import org.robolectric.Shadows.shadowOf

@RunWith(RobolectricTestRunner::class)
class PairingNoticeTest {
  private val notice = PairingNotice(context, "Desk", lacksDeveloperOptions = false)

  private val Notification.title: String?
    get() = extras.getCharSequence(NotificationCompat.EXTRA_TITLE)?.toString()

  private val Notification.said: String?
    get() = extras.getCharSequence(NotificationCompat.EXTRA_TEXT)?.toString()

  private fun Notification.field() = checkNotNull(actions.single().remoteInputs.single())

  @Test
  fun `the field gives the typed code to the service`() {
    val asking = notice.of(PairingStep.Asking(1))
    val action = asking.actions.single()
    val typed = Intent(shadowOf(action.actionIntent).savedIntent)
    assertEquals(PairingService::class.java.name, typed.component?.className)
    assertEquals(PairingService.TYPED, typed.action)
    assertNull(typedCode(typed))
    val field = RemoteInput.Builder(asking.field().resultKey).build()
    RemoteInput.addResultsToIntent(arrayOf(field), typed, Bundle().apply { putCharSequence(field.resultKey, "012 345") })
    assertEquals("012 345", typedCode(typed))
  }

  @Test
  fun `a press on the notification does not close the window with the code`() {
    assertNull(notice.of(PairingStep.Asking(1)).contentIntent)
    assertNull(notice.of(PairingStep.Sending).contentIntent)
  }

  @Test
  fun `says what is wrong and keeps the field`() {
    val refused = notice.of(PairingStep.Asking(2, PairingProblem.Refused("The phone did not take this code.")))
    assertEquals("The phone did not take this code.", refused.said)
    assertEquals("6 digits", refused.field().label)
    val asked = listOf(null, PairingProblem.NotSixDigits, PairingProblem.HubAway, PairingProblem.Refused(null))
    assertEquals(4, asked.map { notice.of(PairingStep.Asking(3, it)).said }.toSet().size)
  }

  @Test
  fun `names the computer before the code is typed and after it`() {
    assertEquals("Pair Desk", notice.of(PairingStep.Looking).title)
    assertEquals("Type the 6 digits to pair Desk", notice.of(PairingStep.Asking(1)).title)
    assertEquals("Desk is paired", notice.of(PairingStep.Paired).title)
  }

  @Test
  fun `says how to get the developer options only while they are off`() {
    val without = PairingNotice(context, "Desk", lacksDeveloperOptions = true).of(PairingStep.Looking)
    assertTrue(checkNotNull(without.said).startsWith("Press Build number 7 times, then press here."))
    assertEquals(wirelessDebuggingSettings().action, shadowOf(without.contentIntent).savedIntent.action)
    assertFalse(checkNotNull(notice.of(PairingStep.Looking).said).contains("Build number"))
  }

  @Test
  fun `without an answer it leads to the paired devices of Android`() {
    val unknown = notice.of(PairingEnd.UNKNOWN)
    assertEquals("Nobody knows whether Desk is paired", unknown.title)
    assertEquals(wirelessDebuggingSettings().action, shadowOf(unknown.contentIntent).savedIntent.action)
    assertEquals("Desk is paired", notice.of(PairingEnd.PAIRED).title)
    assertEquals("No computer was paired", notice.of(PairingEnd.NOBODY).title)
  }
}
