package expo.modules.tsynapsenative.commands

import expo.modules.tsynapsenative.bubble.AppLock
import expo.modules.tsynapsenative.hub.HubCalls
import expo.modules.tsynapsenative.storage.ServiceDatabase
import expo.modules.tsynapsenative.storage.ServiceSettings
import expo.modules.tsynapsenative.storage.SettingName
import expo.modules.tsynapsenative.tiles.TileMemory
import expo.modules.tsynapsenative.widgets.Widgets
import kotlinx.coroutines.CoroutineScope

internal class Commands(
  database: ServiceDatabase,
  settings: ServiceSettings,
  calls: HubCalls,
  scope: CoroutineScope,
  private val appLock: AppLock,
  private val widgets: Widgets,
) {
  private val api = CommandApi(calls)
  val presser = Presser(
    memory = TileMemory(database, SettingName.COMMAND_TILE),
    api = api,
    hasHub = { settings.hubUrl != null },
    isLocked = { !appLock.isOpen },
    scope = scope,
  )

  suspend fun pressInWidget(id: String) {
    if (appLock.isOn) return
    widgets.showRunning(id)
    api.run(id)
  }
}
