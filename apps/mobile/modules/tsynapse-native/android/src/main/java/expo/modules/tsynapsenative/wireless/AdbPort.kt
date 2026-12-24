package expo.modules.tsynapsenative.wireless

import expo.modules.tsynapsenative.storage.ServiceSettings
import java.io.IOException

internal data class SeenPort(val number: Int, val access: PortAccess)

internal class AdbPort(
  private val settings: ServiceSettings,
  private val property: (String) -> String = ::readProperty,
  private val accessOf: (Int) -> PortAccess = { PortAccess.of(it) },
) {
  fun look(): SeenPort {
    val chosen = property("service.adb.tcp.port").toIntOrNull()
    val number = chosen?.takeIf { it in 1..65_535 } ?: settings.adbPort ?: USUAL
    val isOff = chosen == 0 || !adbIsRunning()
    return SeenPort(number, if (isOff) PortAccess.CLOSED else accessOf(number))
  }

  fun debuggingIsOff(): Boolean = property("init.svc.adbd") == "stopped"

  private fun adbIsRunning(): Boolean = property("init.svc.adbd") in setOf("running", UNREADABLE)

  private companion object {
    const val USUAL = 5555
    const val UNREADABLE = ""
  }
}

private fun readProperty(name: String): String = try {
  ProcessBuilder("/system/bin/getprop", name).start().inputStream.bufferedReader().use { it.readText().trim() }
} catch (_: IOException) {
  ""
}
