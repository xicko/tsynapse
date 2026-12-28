package expo.modules.tsynapsenative.wireless

import expo.modules.tsynapsenative.storage.ServiceDatabase
import expo.modules.tsynapsenative.storage.SettingName
import expo.modules.tsynapsenative.storage.readSetting
import expo.modules.tsynapsenative.storage.saveSetting

internal data class WantedAdb(val port: Int, val address: String)

internal class AdbMemory(private val database: ServiceDatabase) {
  var wanted: WantedAdb?
    get() {
      val (port, address) = database.readSetting(SettingName.ADB_WANTED)?.split(' ', limit = 2) ?: return null
      return port.toIntOrNull()?.let { WantedAdb(it, address) }
    }
    set(wanted) = database.saveSetting(SettingName.ADB_WANTED, wanted?.let { "${it.port} ${it.address}" })

  var checkedModule: String?
    get() = database.readSetting(SettingName.ADB_MODULE)
    set(sha256) = database.saveSetting(SettingName.ADB_MODULE, sha256)
}
