package expo.modules.tsynapsenative.bubble

import android.os.SystemClock
import android.view.LayoutInflater
import android.view.View
import android.widget.Button
import android.widget.LinearLayout
import android.widget.TextView
import expo.modules.tsynapsenative.R

private const val TOO_SOON = 1_000L

internal class RequestViews(
  private val list: LinearLayout,
  private val deny: (requestId: String) -> Unit,
  private val open: (requestId: String) -> Unit,
) {
  private val shown = LinkedHashMap<String, View>()

  fun differFrom(requests: List<PendingRequest>): Boolean = shown.keys.toList() != requests.map { it.id }

  fun show(requests: List<PendingRequest>) {
    val gone = shown.keys - requests.map { it.id }.toSet()
    gone.forEach { list.removeView(shown.remove(it)) }
    requests.filter { it.id !in shown }.forEach { request ->
      val view = draw(request)
      shown[request.id] = view
      list.addView(view)
    }
  }

  fun allowAnswers(allowed: Boolean) = shown.values.forEach { view ->
    view.findViewById<Button>(R.id.tsynapse_bubble_request_deny).isEnabled = allowed
  }

  private fun draw(request: PendingRequest): View {
    val context = list.context
    val view = LayoutInflater.from(context).inflate(R.layout.tsynapse_bubble_request, list, false)
    val title = view.findViewById<TextView>(R.id.tsynapse_bubble_request_title)
    val denies = view.findViewById<Button>(R.id.tsynapse_bubble_request_deny)
    val opens = view.findViewById<Button>(R.id.tsynapse_bubble_request_open)
    title.text = when (request.kind) {
      SessionApi.QUESTION -> context.getString(R.string.tsynapse_bubble_asks)
      SessionApi.PLAN -> context.getString(R.string.tsynapse_bubble_plans)
      else -> context.getString(R.string.tsynapse_bubble_wants, revealHidden(request.tool))
    }
    view.findViewById<TextView>(R.id.tsynapse_bubble_request_text).text =
      revealHidden(SessionApi.shorten(request.summary))
    opens.setText(
      when (request.kind) {
        SessionApi.QUESTION -> R.string.tsynapse_bubble_answer_in_app
        SessionApi.PLAN -> R.string.tsynapse_bubble_read_in_app
        else -> R.string.tsynapse_bubble_allow_in_app
      },
    )
    val appearedAt = SystemClock.elapsedRealtime()
    denies.showIf(request.kind == SessionApi.PERMISSION)
    denies.setOnClickListener {
      if (SystemClock.elapsedRealtime() - appearedAt >= TOO_SOON) deny(request.id)
    }
    opens.setOnClickListener { open(request.id) }
    return view
  }
}
