package expo.modules.tsynapsenative.testing

import android.content.Context
import android.provider.Settings
import androidx.test.core.app.ApplicationProvider
import expo.modules.tsynapsenative.hub.HubApi
import expo.modules.tsynapsenative.hub.HubLink
import expo.modules.tsynapsenative.hub.TailnetGuard
import expo.modules.tsynapsenative.mirror.RemovalReport
import expo.modules.tsynapsenative.storage.Outbox
import expo.modules.tsynapsenative.storage.Removals
import expo.modules.tsynapsenative.storage.ServiceDatabase
import expo.modules.tsynapsenative.storage.ServiceSettings

internal val context: Context
  get() = ApplicationProvider.getApplicationContext()

internal fun allowNoListener() {
  Settings.Secure.putString(context.contentResolver, "enabled_notification_listeners", "")
}

internal class Fixture(limitMillis: Long = 2_000) : AutoCloseable {
  val hub = TestHub()
  val database = ServiceDatabase(context)
  val settings = ServiceSettings(database)
  val outbox = Outbox(database)
  val api = HubApi(TailnetGuard({ false }, settings::hubIsOnTailnet), limitMillis)
  val link = HubLink(api, settings)
  val removals = Removals(database)
  val report = RemovalReport(removals, link)

  init {
    settings.useHub(hub.url)
  }

  override fun close() {
    hub.close()
    database.close()
  }
}
