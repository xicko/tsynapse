package expo.modules.tsynapsenative.upkeep

import android.Manifest
import android.app.AppOpsManager
import android.app.Application
import android.net.ConnectivityManager
import android.os.PowerManager
import android.os.Process
import android.provider.Settings
import expo.modules.tsynapsenative.mirror.MirrorListener
import expo.modules.tsynapsenative.mirror.OneTimeCodes
import expo.modules.tsynapsenative.root.AppOnPhone
import expo.modules.tsynapsenative.root.RootMemory
import expo.modules.tsynapsenative.root.SetupStep
import expo.modules.tsynapsenative.storage.ServiceDatabase
import expo.modules.tsynapsenative.testing.allowNoListener
import expo.modules.tsynapsenative.testing.context
import org.junit.After
import org.junit.Assert.assertEquals
import org.junit.Assert.assertFalse
import org.junit.Assert.assertNotEquals
import org.junit.Assert.assertTrue
import org.junit.Before
import org.junit.Test
import org.junit.runner.RunWith
import org.robolectric.RobolectricTestRunner
import org.robolectric.Shadows.shadowOf
import org.robolectric.annotation.Config

@RunWith(RobolectricTestRunner::class)
class PhoneSetupTest {
  private val database = ServiceDatabase(context)
  private val memory = RootMemory(database)
  private var updatesByItself = true
  private var keepsTailscale = true
  private val setup = PhoneSetup(
    context = context,
    app = AppOnPhone("com.example.app", 10_354),
    memory = memory,
    codes = OneTimeCodes(context),
    updatesByItself = { updatesByItself },
    keepsTailscale = { keepsTailscale },
  )

  @Before
  fun start() = allowNoListener()

  @After
  fun close() = database.close()

  private fun allowOperation(name: String, mode: Int) =
    shadowOf(context.getSystemService(AppOpsManager::class.java)).setMode(name, Process.myUid(), context.packageName, mode)

  private fun seesChange(step: SetupStep, change: () -> Unit) {
    assertFalse(step.value, setup.isInPlace(step))
    change()
    assertTrue(step.value, setup.isInPlace(step))
  }

  @Test
  fun `sees what Android allows without asking root`() {
    allowOperation("android:receive_sensitive_notifications", AppOpsManager.MODE_IGNORED)
    seesChange(SetupStep.ACCESS) {
      val listener = MirrorListener.component(context).flattenToString()
      Settings.Secure.putString(context.contentResolver, "enabled_notification_listeners", listener)
    }
    seesChange(SetupStep.MESSAGES) {
      shadowOf(context as Application).grantPermissions(Manifest.permission.POST_NOTIFICATIONS)
    }
    seesChange(SetupStep.BATTERY) {
      shadowOf(context.getSystemService(PowerManager::class.java)).setIgnoringBatteryOptimizations(context.packageName, true)
    }
    seesChange(SetupStep.TAILSCALE) {
      shadowOf(context.getSystemService(PowerManager::class.java)).setIgnoringBatteryOptimizations("com.tailscale.ipn", true)
    }
    seesChange(SetupStep.CODES) {
      allowOperation("android:receive_sensitive_notifications", AppOpsManager.MODE_ALLOWED)
    }
    seesChange(SetupStep.UPDATES) { shadowOf(context.packageManager).setCanRequestPackageInstalls(true) }
  }

  @Test
  fun `background data needs its rule only once while the data saver is off`() {
    val network = shadowOf(context.getSystemService(ConnectivityManager::class.java))
    network.setRestrictBackgroundStatus(ConnectivityManager.RESTRICT_BACKGROUND_STATUS_DISABLED)
    seesChange(SetupStep.BACKGROUND_DATA) { setup.wasAccepted(SetupStep.BACKGROUND_DATA) }
    network.setRestrictBackgroundStatus(ConnectivityManager.RESTRICT_BACKGROUND_STATUS_ENABLED)
    seesChange(SetupStep.BACKGROUND_DATA) {
      network.setRestrictBackgroundStatus(ConnectivityManager.RESTRICT_BACKGROUND_STATUS_WHITELISTED)
    }
  }

  @Test
  @Config(sdk = [28])
  fun `an old Android has nothing to allow for what it does not know`() {
    for (step in listOf(SetupStep.MESSAGES, SetupStep.CODES, SetupStep.UNUSED)) assertTrue(setup.isInPlace(step))
  }

  @Test
  fun `wants only what the owner turned on in the app`() {
    assertEquals(SetupStep.entries, SetupStep.entries.filter(setup::isWanted))
    memory.sendsCodes = false
    updatesByItself = false
    keepsTailscale = false
    assertEquals(setOf(SetupStep.CODES, SetupStep.UPDATES, SetupStep.TAILSCALE), SetupStep.entries.filterNot(setup::isWanted).toSet())
  }

  @Test
  fun `an update of the app is another build`() {
    val before = setup.build
    assertEquals(before, setup.build)
    val info = context.packageManager.getPackageInfo(context.packageName, 0)
    info.longVersionCode += 1
    shadowOf(context.packageManager).installPackage(info)
    assertNotEquals(before, setup.build)
  }

  @Test
  fun `has another command for every step`() {
    val commands = SetupStep.entries.map { setup.commandFor(it).words }
    assertEquals(SetupStep.entries.size, commands.toSet().size)
    val (others, own) = SetupStep.entries.map { setup.commandFor(it).words }.partition { "com.tailscale.ipn" in it }
    assertEquals(listOf(setup.commandFor(SetupStep.TAILSCALE).words), others)
    assertTrue(own.all { words -> words.any { "com.example.app" in it || it == "10354" } })
  }
}
