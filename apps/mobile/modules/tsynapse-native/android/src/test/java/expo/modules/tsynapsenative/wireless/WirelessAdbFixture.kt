package expo.modules.tsynapsenative.wireless

import expo.modules.tsynapsenative.root.RootDeed
import expo.modules.tsynapsenative.testing.FakeSu
import expo.modules.tsynapsenative.testing.Fixture
import expo.modules.tsynapsenative.testing.context
import java.io.File

internal class WirelessAdbFixture(folder: File) : AutoCloseable {
  val su = FakeSu(folder)
  val wish = folder.resolve("wish")
  val watching = mutableListOf<Boolean>()
  val noted = mutableListOf<Pair<RootDeed, String?>>()
  var address: String? = "100.100.1.2"
  var access = PortAccess.TAILNET
  var changes = 0
  var debuggingIsOff = false
  var uptime = 5_000_000L

  private val fixture = Fixture()
  val memory = AdbMemory(fixture.database)

  fun start(module: BootModule = BootModule(context), questionMillis: Long = 20_000) = WirelessAdb(
    settings = fixture.settings,
    memory = memory,
    root = su.access(fixture.database, questionMillis),
    module = module,
    wish = wish,
    tailnetAddress = { address },
    look = { SeenPort(fixture.settings.adbPort ?: 5555, access) },
    watch = PortWatch({ error("looks only later") }, PortNotice(context), watching::add),
    changed = { changes++ },
    note = { deed, detail -> noted += deed to detail },
    debuggingIsOff = { debuggingIsOff },
    uptime = { uptime },
  )

  fun finds(result: String, vararg facts: String) {
    su.agrees()
    su.knowsScripts(listOf("result=$result", "magisk=yes", *facts).joinToString("\n") { "echo '$it'" })
  }

  override fun close() = fixture.close()
}
