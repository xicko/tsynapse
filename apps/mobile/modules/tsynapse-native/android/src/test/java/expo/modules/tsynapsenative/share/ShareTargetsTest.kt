package expo.modules.tsynapsenative.share

import android.content.pm.ShortcutManager
import expo.modules.tsynapsenative.bubble.BubbledSession
import expo.modules.tsynapsenative.bubble.SessionShortcuts
import expo.modules.tsynapsenative.storage.ServiceDatabase
import expo.modules.tsynapsenative.storage.ServiceSettings
import expo.modules.tsynapsenative.testing.LongLivedShortcuts
import expo.modules.tsynapsenative.testing.context
import expo.modules.tsynapsenative.testing.installAppScreen
import org.junit.After
import org.junit.Assert.assertEquals
import org.junit.Assert.assertFalse
import org.junit.Assert.assertNull
import org.junit.Assert.assertTrue
import org.junit.Before
import org.junit.Test
import org.junit.runner.RunWith
import org.robolectric.RobolectricTestRunner
import org.robolectric.Shadows.shadowOf
import org.robolectric.annotation.Config

@RunWith(RobolectricTestRunner::class)
@Config(shadows = [LongLivedShortcuts::class])
class ShareTargetsTest {
  private val database = ServiceDatabase(context)
  private val settings = ServiceSettings(database)
  private val targets = ShareTargets(context, settings)
  private val desk = ShareTarget("desk-1", "Desk", isPhone = false)
  private val pixel = ShareTarget("pixel-1", "Pixel", isPhone = true)

  private val shown
    get() = context.getSystemService(ShortcutManager::class.java).dynamicShortcuts.sortedBy { it.rank }

  @Before
  fun installScreen() {
    installAppScreen()
    settings.useHub("http://hub.test")
  }

  @After
  fun close() = database.close()

  @Test
  fun `offers every target under a name that nobody can guess`() {
    targets.replace(listOf(pixel, desk))
    assertEquals(listOf("Pixel", "Desk"), shown.map { it.shortLabel.toString() })
    assertTrue(shown.all { it.categories == setOf("expo.modules.tsynapsenative.SEND_FILES") })
    val tokens = shown.map { it.id }
    assertTrue(tokens.all { it.matches(Regex("[0-9a-f]{32}")) })
    assertEquals(listOf(pixel, desk), tokens.map(targets::find))
    assertNull(targets.find("desk-1"))
  }

  @Test
  fun `a target keeps its token while it is there`() {
    targets.replace(listOf(desk))
    val token = shown.single().id
    targets.replace(listOf(pixel, desk.copy(name = "Attic")))
    assertEquals("Attic", targets.find(token)?.name)
    targets.replace(listOf(pixel))
    assertNull(targets.find(token))
    targets.replace(listOf(desk))
    assertFalse(shown.single().id == token)
  }

  @Test
  fun `another hub has other targets`() {
    targets.replace(listOf(desk))
    val token = shown.single().id
    settings.useHub("http://other.test")
    assertNull(targets.find(token))
    targets.clear()
    assertTrue(shown.isEmpty())
  }

  @Test
  fun `leaves the shortcuts of other features alone and makes room for them`() {
    val sessions = SessionShortcuts(context)
    val manager = context.getSystemService(ShortcutManager::class.java)
    shadowOf(manager).setMaxShortcutCountPerActivity(5)
    listOf("1", "2").forEach { sessions.show(BubbledSession(it, "Session $it", usedAt = 0)) }
    targets.replace(List(8) { ShareTarget("desk-$it", "Desk $it", isPhone = false) })
    assertEquals(3, shown.count { it.shortLabel.toString().startsWith("Desk") })
    targets.replace(listOf(desk))
    targets.clear()
    assertEquals(setOf("Session 1", "Session 2"), shown.map { it.shortLabel.toString() }.toSet())
    assertEquals(setOf("1", "2"), sessions.sessionIds.toSet())
  }

  @Test
  fun `an old Android gets none`() {
    val old = ShareTargets(context, settings, areShown = false)
    old.replace(listOf(desk))
    old.clear()
    assertTrue(shown.isEmpty())
    assertNull(settings.shareTargets)
  }
}
