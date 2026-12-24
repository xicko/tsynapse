package expo.modules.tsynapsenative.wireless

import expo.modules.tsynapsenative.storage.ServiceDatabase
import expo.modules.tsynapsenative.storage.SettingName
import expo.modules.tsynapsenative.storage.forgetSetting
import expo.modules.tsynapsenative.storage.readSetting
import expo.modules.tsynapsenative.storage.saveSetting

internal data class WantedAdb(val port: Int, val address: String)

internal class AdbMemory(private val database: ServiceDatabase) {
  var wanted: WantedAdb?
    get() {
      val (port, address) = read(SettingName.ADB_WANTED)?.split(' ', limit = 2) ?: return null
      return port.toIntOrNull()?.let { WantedAdb(it, address) }
    }
    set(wanted) = write(SettingName.ADB_WANTED, wanted?.let { "${it.port} ${it.address}" })

  var checkedModule: String?
    get() = read(SettingName.ADB_MODULE)
    set(sha256) = write(SettingName.ADB_MODULE, sha256)

  private fun read(name: String): String? = database.readableDatabase.readSetting(name)

  private fun write(name: String, value: String?) =
    if (value == null) database.writableDatabase.forgetSetting(name) else database.writableDatabase.saveSetting(name, value)
}
