package expo.modules.tsynapsenative.widgets

import android.app.PendingIntent
import android.appwidget.AppWidgetManager
import android.appwidget.AppWidgetProvider
import android.content.Context
import android.content.Intent
import android.os.Bundle
import expo.modules.tsynapsenative.Services
import expo.modules.tsynapsenative.inBackground
import expo.modules.tsynapsenative.schedule.WorkSchedule

private const val REFRESH = "expo.modules.tsynapsenative.REFRESH_WIDGETS"

internal abstract class HubWidget : AppWidgetProvider() {
  final override fun onReceive(context: Context, intent: Intent) {
    if (intent.action != REFRESH) return super.onReceive(context, intent)
    inBackground("refreshing the widgets") { Services.of(context).widgets.refreshSoon() }
  }

  final override fun onUpdate(context: Context, manager: AppWidgetManager, ids: IntArray) =
    inBackground("updating the widgets") {
      val services = Services.of(context)
      services.widgets.paint()
      services.widgets.refreshSoon()
    }

  final override fun onAppWidgetOptionsChanged(
    context: Context,
    manager: AppWidgetManager,
    id: Int,
    options: Bundle,
  ) = inBackground("painting the widgets") { Services.of(context).widgets.paint() }
}

internal class DevicesWidget : HubWidget() {
  override fun onDeleted(context: Context, ids: IntArray) =
    inBackground("forgetting the devices of a widget") { Services.of(context).widgets.choices.forget(ids) }
}

internal class AgentsWidget : HubWidget() {
  override fun onEnabled(context: Context) = askForWork(context)

  override fun onDisabled(context: Context) = askForWork(context)

  private fun askForWork(context: Context) =
    inBackground("telling the hub whether to send the agents at work") { WorkSchedule(context).deliver() }
}

internal class RequestsWidget : HubWidget()

internal class CommandsWidget : HubWidget()

internal fun providerOf(source: WidgetSource): Class<out HubWidget> = when (source) {
  WidgetSource.DEVICES -> DevicesWidget::class.java
  WidgetSource.AGENTS -> AgentsWidget::class.java
  WidgetSource.REQUESTS -> RequestsWidget::class.java
  WidgetSource.COMMANDS -> CommandsWidget::class.java
}

internal fun refreshIntent(context: Context, source: WidgetSource): PendingIntent {
  val intent = Intent(context, providerOf(source)).setAction(REFRESH)
  return PendingIntent.getBroadcast(context, 0, intent, PendingIntent.FLAG_UPDATE_CURRENT or PendingIntent.FLAG_IMMUTABLE)
}
