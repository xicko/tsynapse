package expo.modules.tsynapsenative.upkeep

import expo.modules.tsynapsenative.root.AppOnPhone
import expo.modules.tsynapsenative.root.RootAccess
import expo.modules.tsynapsenative.root.RootChoice
import expo.modules.tsynapsenative.root.RootCommand
import expo.modules.tsynapsenative.root.RootDeed
import expo.modules.tsynapsenative.root.RootMemory
import expo.modules.tsynapsenative.storage.ServiceDatabase
import expo.modules.tsynapsenative.testing.FakeSu
import expo.modules.tsynapsenative.testing.context
import kotlinx.coroutines.runBlocking
import org.junit.After
import org.junit.Assert.assertEquals
import org.junit.Before
import org.junit.Rule
import org.junit.Test
import org.junit.rules.TemporaryFolder
import org.junit.runner.RunWith
import org.robolectric.RobolectricTestRunner
import java.util.concurrent.TimeUnit

private const val LISTENER = "com.example.app/com.example.app.Listener"

@RunWith(RobolectricTestRunner::class)
class ListenerCareTest {
  @get:Rule
  val folder = TemporaryFolder()

  private val database = ServiceDatabase(context)
  private val memory = RootMemory(database)
  private val su by lazy { FakeSu(folder.root) }
  private var isAllowed = true
  private var askedAndroid = 0
  private var restored = 0
  private var uptime = 5_000_000L
  private var comesBack: () -> Boolean = { false }
  private val care by lazy {
    ListenerCare(
      root = RootAccess(su.shell(), memory),
      memory = memory,
      bindAgain = RootCommand.bindListenerAgain(AppOnPhone("com.example.app", 10_354), "com.example.app.Listener"),
      isAllowed = { isAllowed },
      isConnected = { comesBack() },
      askAndroid = { askedAndroid++ },
      restoreAccess = { restored++ },
      patienceMillis = 100,
      uptime = { uptime },
    )
  }

  @Before
  fun agree() {
    su.agrees()
    su.knows("cmd")
    memory.choice = RootChoice.AGREED
  }

  @After
  fun close() = database.close()

  private fun check() = runBlocking { care.check() }

  @Test
  fun `leaves a listener alone that is there or has no access`() {
    comesBack = { true }
    check()
    comesBack = { false }
    isAllowed = false
    check()
    assertEquals(0, askedAndroid)
    assertEquals(emptyList<String>(), su.commands)
  }

  @Test
  fun `asks Android first and needs no root when that helps`() {
    comesBack = { askedAndroid > 0 }
    check()
    assertEquals(1, askedAndroid)
    assertEquals(emptyList<String>(), su.commands)
    assertEquals(0, memory.done.size)
  }

  @Test
  fun `binds it with root when Android does not, at most once an hour`() {
    check()
    check()
    val once = listOf("cmd notification disallow_listener $LISTENER", "cmd notification allow_listener $LISTENER")
    assertEquals(once, su.commands)
    assertEquals(0, memory.done.size)
    uptime += TimeUnit.HOURS.toMillis(1)
    comesBack = { su.commands.size > 2 }
    check()
    assertEquals(once + once, su.commands)
    assertEquals(listOf(RootDeed.LISTENER_BOUND), memory.done.map { it.deed })
  }

  @Test
  fun `gives access back when the shell died between taking and giving it`() {
    su.knows("cmd", "case \"$2\" in disallow_listener) kill -9 \$PPID ;; esac")
    val watched = ListenerCare(
      root = RootAccess(su.shell(), memory),
      memory = memory,
      bindAgain = RootCommand.bindListenerAgain(AppOnPhone("com.example.app", 10_354), "com.example.app.Listener"),
      isAllowed = { su.commands.isEmpty() },
      isConnected = { false },
      askAndroid = {},
      restoreAccess = { restored++ },
      patienceMillis = 100,
    )
    runBlocking { watched.check() }
    assertEquals(listOf("cmd notification disallow_listener $LISTENER"), su.commands)
    assertEquals(1, restored)
  }

  @Test
  fun `without root only Android is asked`() {
    memory.choice = null
    check()
    assertEquals(1, askedAndroid)
    assertEquals(emptyList<String>(), su.commands)
  }
}
