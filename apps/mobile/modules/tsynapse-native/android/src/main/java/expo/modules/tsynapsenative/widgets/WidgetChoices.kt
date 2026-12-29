package expo.modules.tsynapsenative.widgets

import expo.modules.tsynapsenative.storage.ServiceSettings
import org.json.JSONArray
import org.json.JSONObject

internal class WidgetChoices(private val settings: ServiceSettings) {
  @Synchronized
  fun of(widget: Int): Set<String> {
    val chosen = read().optJSONArray(widget.toString()) ?: return emptySet()
    return List(chosen.length(), chosen::getString).toSet()
  }

  @Synchronized
  fun choose(widget: Int, devices: Set<String>) = save(read().put(widget.toString(), JSONArray(devices)))

  @Synchronized
  fun forget(widgets: IntArray) = save(read().apply { widgets.forEach { remove(it.toString()) } })

  private fun read() = JSONObject(settings.widgetChoices ?: "{}")

  private fun save(choices: JSONObject) {
    settings.widgetChoices = choices.toString()
  }
}
