package expo.modules.tsynapsenative.root

import org.junit.Assert.assertEquals
import org.junit.Assert.assertThrows
import org.junit.Test
import java.io.File

class RootCommandTest {
  private val app = AppOnPhone("com.example.app", 10_354)
  private val listener = "com.example.app.Listener"

  private fun words(command: RootCommand) = command.words.joinToString(" ")

  @Test
  fun `speaks only of this app`() {
    val expected = mapOf(
      RootCommand.allowListener(app, listener) to "cmd notification allow_listener com.example.app/com.example.app.Listener",
      RootCommand.allowMessages(app) to "pm grant --user 0 com.example.app android.permission.POST_NOTIFICATIONS",
      RootCommand.allowBubbles(app) to "cmd notification set_bubbles com.example.app 1 0",
      RootCommand.allowBackgroundWork(app) to "cmd deviceidle whitelist +com.example.app",
      RootCommand.allowBackgroundData(app) to "cmd netpolicy add restrict-background-whitelist 10354",
      RootCommand.showCodes(app) to "cmd appops set --user 0 com.example.app RECEIVE_SENSITIVE_NOTIFICATIONS allow",
      RootCommand.hideCodes(app) to "cmd appops set --user 0 com.example.app RECEIVE_SENSITIVE_NOTIFICATIONS ignore",
      RootCommand.allowMockLocation(app) to "cmd appops set --user 0 com.example.app android:mock_location allow",
      RootCommand.allowInstalls(app) to "cmd appops set --user 0 com.example.app REQUEST_INSTALL_PACKAGES allow",
      RootCommand.keepPermissions(app) to "cmd appops set --user 0 com.example.app AUTO_REVOKE_PERMISSIONS_IF_UNUSED ignore",
    )
    for ((command, text) in expected) assertEquals(text, words(command))
  }

  @Test
  fun `keeps Tailscale awake, and names it as a word of its own`() {
    val command = RootCommand.keepAwake(AppOnPhone("com.example.vpn", 1_010_354))
    assertEquals(listOf("sh", "10", "com.example.vpn"), command.words.takeLast(3))
  }

  @Test
  fun `a second user of the phone is named`() {
    val second = AppOnPhone("com.example.app", 1_010_354)
    assertEquals("10", second.user)
    assertEquals(listOf("com.example.app/$listener", "10"), RootCommand.allowListener(second, listener).words.takeLast(2))
    assertEquals(listOf("com.example.app/$listener", "10"), RootCommand.bindListenerAgain(second, listener).words.takeLast(2))
  }

  @Test
  fun `takes no value that is not what it should be`() {
    val refused = listOf<() -> Any>(
      { AppOnPhone("com.example.app; reboot", 10_354) },
      { AppOnPhone("app", 10_354) },
      { AppOnPhone("com.example.app", -1) },
      { RootCommand.allowListener(app, "Listener") },
      { RootCommand.startAgain(app, "com.example.app.CONNECT; reboot") },
      { RootCommand.install(app, File("/data/app.apk"), 0, "a".repeat(64)) },
      { RootCommand.install(app, File("/data/app.apk"), 6, "A".repeat(64)) },
      { RootCommand.lookForCard("100.64.0.3", "192.168.0.256", 41_641, "wlan0") },
      { RootCommand.lookForCard("100.64.0.3", "192.168.0.40 ", 41_641, "wlan0") },
      { RootCommand.lookForCard("-f", "192.168.0.40", 41_641, "wlan0") },
      { RootCommand.lookForCard("100.64.0.3", "192.168.0.40", 0, "wlan0") },
      { RootCommand.lookForCard("100.64.0.3", "192.168.0.40", 65_536, "wlan0") },
      { RootCommand.lookForCard("100.64.0.3", "192.168.0.40", 41_641, "-w") },
    )
    for (command in refused) assertThrows(IllegalArgumentException::class.java) { command() }
  }
}
