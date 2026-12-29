package expo.modules.tsynapsenative.widgets

import android.util.SizeF
import android.view.View
import android.widget.RemoteViews
import expo.modules.tsynapsenative.R

private const val ROOM_FOR_TWO_BUTTONS = 220f
private const val ROOM_FOR_TITLE_AND_SUMMARY = 200f
private const val ROOM_FOR_A_BUTTON = 150f

internal fun WidgetPainter.agents(state: WidgetState, size: SizeF): RemoteViews {
  val agents = (state as? WidgetState.Known)?.listing?.agents().orEmpty()
  val frame = frame(WidgetSource.AGENTS, state, size, R.string.tsynapse_widget_agents)
  if (state is WidgetState.Known && size.width >= ROOM_FOR_A_BUTTON) {
    frame.show(R.id.tsynapse_widget_start)
    val start = open("start", "agent", mapOf("category" to "agents", "shows" to "start"))
    frame.setOnClickPendingIntent(R.id.tsynapse_widget_start, start)
  }
  if (size.width < ROOM_FOR_TWO_BUTTONS) frame.setViewVisibility(R.id.tsynapse_widget_refresh, View.GONE)
  if (agents.isNotEmpty()) {
    val waiting = agents.count { it.waits }
    val summary =
      if (waiting > 0) text(R.string.tsynapse_widget_waiting, waiting) else text(R.string.tsynapse_widget_working, agents.size)
    val isNarrow = size.width < ROOM_FOR_TITLE_AND_SUMMARY
    frame.setTextViewText(if (isNarrow) R.id.tsynapse_widget_title else R.id.tsynapse_widget_summary, summary)
  }
  return frame.fill(agents.map(::row), state, size, R.string.tsynapse_widget_no_agents, heightOfTwoLines)
}

private fun WidgetPainter.row(agent: AgentLine): RemoteViews = layout(R.layout.tsynapse_widget_agent).apply {
  val words = if (agent.waits) R.string.tsynapse_widget_agent_waits else R.string.tsynapse_widget_agent_works
  val state = text(words, agent.computer, clock(agent.since))
  show(if (agent.waits) R.id.tsynapse_widget_dot_waiting else R.id.tsynapse_widget_dot_working)
  setTextViewText(R.id.tsynapse_widget_agent_title, agent.title)
  show(if (agent.waits) R.id.tsynapse_widget_agent_waits else R.id.tsynapse_widget_agent_works, state)
  setContentDescription(R.id.tsynapse_widget_row, "${agent.title}, $state")
  val target = mapOf("category" to "agents", "sessionId" to agent.sessionId)
  setOnClickPendingIntent(R.id.tsynapse_widget_row, open("agent", agent.sessionId, target))
}
