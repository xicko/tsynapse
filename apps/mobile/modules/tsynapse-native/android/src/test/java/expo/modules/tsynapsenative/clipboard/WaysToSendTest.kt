package expo.modules.tsynapsenative.clipboard

import android.app.Application
import android.content.ComponentName
import android.content.Intent
import android.content.pm.PackageManager.COMPONENT_ENABLED_STATE_DEFAULT
import android.content.pm.PackageManager.COMPONENT_ENABLED_STATE_ENABLED
import expo.modules.tsynapsenative.testing.TestServices
import expo.modules.tsynapsenative.testing.context
import org.junit.After
import org.junit.Assert.assertEquals
import org.junit.Assert.assertFalse
import org.junit.Assert.assertTrue
import org.junit.Test
import org.junit.runner.RunWith
import org.robolectric.Robolectric
import org.robolectric.RobolectricTestRunner
import org.robolectric.Shadows.shadowOf
import org.robolectric.annotation.Config

@RunWith(RobolectricTestRunner::class)
class WaysToSendTest {
  private val services = TestServices()
  private val current = services.current

  @After
  fun close() = services.close()

  private val offered: List<String>
    get() = context.packageManager
      .queryIntentActivities(Intent(Intent.ACTION_PROCESS_TEXT).setType("text/plain"), 0)
      .map { it.activityInfo.name.substringAfterLast('.') }

  private val states: List<Int>
    get() = listOf(CopyToOthers::class.java, SendTile::class.java)
      .map { context.packageManager.getComponentEnabledSetting(ComponentName(context, it)) }

  @Test
  fun `the menu of other apps has the entry only while the clipboard is shared`() {
    assertEquals(emptyList<String>(), offered)
    current.clipboard.waysToSend.offer(isShared = true)
    assertEquals(listOf("CopyToOthers"), offered)
    assertEquals(List(2) { COMPONENT_ENABLED_STATE_ENABLED }, states)
    current.clipboard.waysToSend.offer(isShared = false)
    assertEquals(emptyList<String>(), offered)
    assertEquals(List(2) { COMPONENT_ENABLED_STATE_DEFAULT }, states)
  }

  @Test
  fun `another hub starts without the ways to send`() {
    current.useHub("http://first.test:7420")
    current.clipboard.waysToSend.offer(isShared = true)
    current.useHub("http://first.test:7420")
    assertEquals(listOf("CopyToOthers"), offered)
    current.useHub("http://second.test:7420")
    assertEquals(emptyList<String>(), offered)
  }

  @Test
  @Config(sdk = [33])
  fun `the tile is remembered while it is there, and its press opens the window`() {
    val tile = Robolectric.buildService(SendTile::class.java).create().get()
    tile.onTileAdded()
    assertTrue(current.settings.hasSendTile)
    tile.onStartListening()
    assertEquals("Send what I copied", tile.qsTile.label)
    tile.onClick()
    val window = shadowOf(context as Application).nextStartedActivity
    assertEquals(SendCopied::class.java.name, window.component?.className)
    tile.onTileRemoved()
    assertFalse(current.settings.hasSendTile)
  }
}
