package expo.modules.tsynapsenative.bubble

import android.app.Activity
import android.text.Editable
import android.text.TextWatcher
import android.view.View
import android.view.WindowInsets
import android.widget.Button
import android.widget.EditText
import android.widget.LinearLayout
import android.widget.ScrollView
import android.widget.TextView
import androidx.annotation.RequiresApi
import expo.modules.tsynapsenative.R

private const val NEARLY_AT_THE_END_DP = 24

internal interface PageActions {
  fun openApp(requestId: String?)

  fun unlock()

  fun typed(text: String)

  fun send()

  fun deny(requestId: String)
}

@RequiresApi(30)
internal class BubblePage(private val activity: Activity, private val actions: PageActions) {
  private val page = activity.findViewById<LinearLayout>(R.id.tsynapse_bubble)
  private val title = activity.findViewById<TextView>(R.id.tsynapse_bubble_title)
  private val state = activity.findViewById<TextView>(R.id.tsynapse_bubble_state)
  private val scroll = activity.findViewById<ScrollView>(R.id.tsynapse_bubble_scroll)
  private val notice = activity.findViewById<LinearLayout>(R.id.tsynapse_bubble_notice)
  private val noticeText = activity.findViewById<TextView>(R.id.tsynapse_bubble_notice_text)
  private val unlock = activity.findViewById<Button>(R.id.tsynapse_bubble_unlock)
  private val requestsScroll = activity.findViewById<ScrollView>(R.id.tsynapse_bubble_requests_scroll)
  private val news = activity.findViewById<TextView>(R.id.tsynapse_bubble_news)
  private val answering = activity.findViewById<LinearLayout>(R.id.tsynapse_bubble_answering)
  private val message = activity.findViewById<EditText>(R.id.tsynapse_bubble_message)
  private val send = activity.findViewById<Button>(R.id.tsynapse_bubble_send)
  private val lines = LineViews(activity.findViewById(R.id.tsynapse_bubble_lines))
  private val requests =
    RequestViews(activity.findViewById(R.id.tsynapse_bubble_requests), actions::deny) { actions.openApp(it) }
  private var followsEnd = true
  private var goesToEnd = false
  private var isSending = false

  val text: String
    get() = message.text.toString()

  val hasLines: Boolean
    get() = !lines.isEmpty

  init {
    activity.findViewById<Button>(R.id.tsynapse_bubble_open).setOnClickListener { actions.openApp(null) }
    unlock.setOnClickListener { actions.unlock() }
    send.setOnClickListener { actions.send() }
    message.addTextChangedListener(object : TextWatcher {
      override fun beforeTextChanged(text: CharSequence?, start: Int, count: Int, after: Int) = Unit

      override fun onTextChanged(text: CharSequence?, start: Int, before: Int, count: Int) = Unit

      override fun afterTextChanged(text: Editable) {
        allowSending()
        actions.typed(text.toString())
      }
    })
    page.setOnApplyWindowInsetsListener { view, insets ->
      val taken = insets.getInsets(
        WindowInsets.Type.systemBars() or WindowInsets.Type.displayCutout() or WindowInsets.Type.ime(),
      )
      view.setPadding(taken.left, taken.top, taken.right, taken.bottom)
      WindowInsets.CONSUMED
    }
    scroll.setOnScrollChangeListener { _, _, _, _, _ -> if (!goesToEnd) followsEnd = isAtEnd() }
    scroll.addOnLayoutChangeListener { _, _, top, _, bottom, _, oldTop, _, oldBottom ->
      if (followsEnd && bottom - top != oldBottom - oldTop) scroll.post { goToEnd(smoothly = false) }
    }
  }

  fun showLoading(name: String) {
    title.text = name
    state.setText(R.string.tsynapse_bubble_loading)
    notice.showIf(false)
    scroll.showIf(true)
    answering.visibility = View.VISIBLE
  }

  fun showLocked() {
    title.setText(R.string.tsynapse_bubble_session)
    state.text = null
    requests.show(emptyList())
    requestsScroll.showIf(false)
    lines.clear()
    message.text = null
    tell(null)
    showInstead(activity.getString(R.string.tsynapse_bubble_locked), canUnlock = true)
  }

  fun showGone(isArchived: Boolean) {
    state.text = null
    requestsScroll.showIf(false)
    lines.clear()
    showInstead(
      activity.getString(if (isArchived) R.string.tsynapse_bubble_archived else R.string.tsynapse_bubble_deleted),
      canUnlock = false,
    )
  }

  fun showAway(detail: String?) {
    state.text = detail?.let(::revealHidden) ?: activity.getString(R.string.tsynapse_bubble_hub_away)
  }

  fun show(found: SessionReading.Found) {
    val isFirst = lines.isEmpty
    title.text = revealHidden(found.session.title)
    state.text = describe(found.session)
    val change = {
      lines.show(found.lines)
      requests.show(found.requests)
      requestsScroll.showIf(found.requests.isNotEmpty())
      notice.showIf(found.lines.isEmpty())
      noticeText.setText(R.string.tsynapse_bubble_empty)
      unlock.showIf(false)
    }
    val isOther = lines.differFrom(found.lines) || requests.differFrom(found.requests)
    when {
      isFirst -> {
        change()
        if (found.lines.isNotEmpty()) scroll.fadeIn()
      }

      isOther -> page.changeSmoothly(change)
    }
    if (isOther && followsEnd) scroll.post { goToEnd(smoothly = !isFirst) }
  }

  fun putText(draft: String) {
    if (text == draft) return
    message.setText(draft)
    message.setSelection(draft.length)
  }

  fun showSending(sending: Boolean) {
    isSending = sending
    message.isEnabled = !sending
    allowSending()
  }

  fun allowAnswers(allowed: Boolean) = requests.allowAnswers(allowed)

  fun tell(text: String?) {
    if (news.text.toString() == text.orEmpty()) return
    page.changeSmoothly {
      news.text = text
      news.showIf(text != null)
    }
  }

  private fun allowSending() {
    send.isEnabled = !isSending && message.text.isNotBlank()
  }

  private fun showInstead(text: String, canUnlock: Boolean) {
    noticeText.text = text
    unlock.showIf(canUnlock)
    scroll.showIf(false)
    notice.showIf(true)
    answering.visibility = View.INVISIBLE
  }

  private fun describe(session: SessionNow): String {
    val state = when (session.state) {
      "starting" -> R.string.tsynapse_bubble_starting
      "working" -> R.string.tsynapse_bubble_working
      SessionReader.WAITING -> R.string.tsynapse_bubble_waiting
      "idle" -> R.string.tsynapse_bubble_idle
      "stopped" -> R.string.tsynapse_bubble_stopped
      "failed" -> R.string.tsynapse_bubble_failed
      else -> return revealHidden(session.state)
    }
    return listOfNotNull(activity.getString(state), session.failure?.let(::revealHidden)).joinToString(": ")
  }

  private fun isAtEnd(): Boolean {
    val content = scroll.getChildAt(0) ?: return true
    val slack = NEARLY_AT_THE_END_DP * scroll.resources.displayMetrics.density
    return content.bottom + scroll.paddingBottom - scroll.height - scroll.scrollY <= slack
  }

  private fun goToEnd(smoothly: Boolean) {
    val content = scroll.getChildAt(0) ?: return
    val end = maxOf(0, content.bottom + scroll.paddingBottom - scroll.height)
    followsEnd = true
    if (!smoothly) return scroll.scrollTo(0, end)
    goesToEnd = true
    scroll.scrollSmoothly(end) { goesToEnd = false }
  }
}
