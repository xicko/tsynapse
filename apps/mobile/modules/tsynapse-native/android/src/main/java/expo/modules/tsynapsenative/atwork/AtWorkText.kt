package expo.modules.tsynapsenative.atwork

import android.content.res.Resources
import expo.modules.tsynapsenative.R

internal class AtWorkText(private val resources: Resources, private val work: AgentsAtWork) {
  val title: String
    get() = when {
      work.waiting > 1 -> resources.getQuantityString(R.plurals.tsynapse_at_work_wait, work.waiting, work.waiting)
      work.session != null -> work.session.title
      else -> resources.getQuantityString(R.plurals.tsynapse_at_work, work.count, work.count)
    }

  val text: String
    get() = when {
      work.request != null && work.waiting > 1 -> "${work.session?.title}: ${wishOf(work.request)}"

      work.request != null ->
        resources.getString(R.string.tsynapse_at_work_waits_on, work.session?.computer, wishOf(work.request))

      work.session != null -> withTasks(resources.getString(R.string.tsynapse_at_work_on, work.session.computer))

      else -> withTasks(resources.getString(R.string.tsynapse_at_work_none_waits))
    }

  val others: String?
    get() {
      val others = work.count - work.waiting
      if (work.waiting == 0 || others <= 0) return null
      return resources.getString(R.string.tsynapse_at_work_others, others)
    }

  val inStatusBar: String?
    get() = when {
      work.waiting > 0 -> resources.getString(R.string.tsynapse_at_work_waits)
      else -> work.tasks?.let { "${it.done}/${it.total}" }
    }

  private fun wishOf(request: OpenRequest): String = when (request.kind) {
    "question" -> resources.getString(R.string.tsynapse_at_work_asks)
    "plan" -> resources.getString(R.string.tsynapse_at_work_plans)
    else -> resources.getString(R.string.tsynapse_at_work_wants, request.tool)
  }

  private fun withTasks(text: String): String = when (val tasks = work.tasks) {
    null -> text
    else -> resources.getString(R.string.tsynapse_at_work_tasks, text, tasks.done, tasks.total)
  }
}
