package expo.modules.tsynapsenative

import android.app.Activity
import android.app.KeyguardManager
import android.os.Build
import android.os.Bundle
import android.view.HapticFeedbackConstants
import android.view.MotionEvent
import android.view.View
import android.widget.Button
import android.widget.CheckBox
import android.widget.TextView
import android.widget.Toast
import expo.modules.tsynapsenative.look.AppColor
import kotlinx.coroutines.CoroutineScope
import kotlinx.coroutines.Dispatchers
import kotlinx.coroutines.Job
import kotlinx.coroutines.SupervisorJob
import kotlinx.coroutines.cancel
import kotlinx.coroutines.delay
import kotlinx.coroutines.launch
import kotlinx.coroutines.suspendCancellableCoroutine
import kotlin.coroutines.resume

private const val READING_TIME = 2_500L
private const val LONG_READING_TIME = 5_000L
private const val TIME_TO_LOOK = 700L
private const val NOT_READY = 0.4f
private const val COVERED = MotionEvent.FLAG_WINDOW_IS_OBSCURED or MotionEvent.FLAG_WINDOW_IS_PARTIALLY_OBSCURED

internal abstract class CardActivity : Activity() {
  protected val services by lazy { Services.of(this) }
  protected val scope = CoroutineScope(SupervisorJob() + Dispatchers.Main.immediate)

  private val choice: View
    get() = findViewById(R.id.tsynapse_card_choice)

  private var isInFront = false
  private var looking: Job? = null

  protected val isPhoneLocked: Boolean
    get() = getSystemService(KeyguardManager::class.java).isDeviceLocked

  override fun onCreate(savedInstanceState: Bundle?) {
    super.onCreate(savedInstanceState)
    theme.applyStyle(AppColor.of(this).style, true)
    setContentView(R.layout.tsynapse_card)
    findViewById<View>(R.id.tsynapse_card).setOnClickListener { finish() }
  }

  override fun onWindowFocusChanged(hasFocus: Boolean) {
    super.onWindowFocusChanged(hasFocus)
    isInFront = hasFocus
    letLookFirst()
  }

  override fun dispatchTouchEvent(event: MotionEvent): Boolean {
    val isAsking = choice.visibility == View.VISIBLE
    if (!isAsking || event.flags and COVERED == 0) return super.dispatchTouchEvent(event)
    if (event.actionMasked == MotionEvent.ACTION_DOWN) {
      Toast.makeText(this, R.string.tsynapse_card_covered, Toast.LENGTH_LONG).show()
    }
    return true
  }

  override fun onDestroy() {
    super.onDestroy()
    scope.cancel()
  }

  protected fun say(message: String, isWorking: Boolean) {
    findViewById<TextView>(R.id.tsynapse_card_message).text = message
    findViewById<View>(R.id.tsynapse_card_working).visibility = if (isWorking) View.VISIBLE else View.GONE
  }

  protected suspend fun waitForYes(question: String, yes: String, beginning: String? = null, always: String? = null): Boolean {
    say(question, isWorking = false)
    findViewById<TextView>(R.id.tsynapse_card_text).showUnlessNull(beginning)
    val remember = findViewById<CheckBox>(R.id.tsynapse_card_always)
    remember.showUnlessNull(always)
    choice.visibility = View.VISIBLE
    hideOverlays(true)
    letLookFirst()
    findViewById<View>(R.id.tsynapse_card_no).setOnClickListener { finish() }
    suspendCancellableCoroutine { waiting ->
      findViewById<Button>(R.id.tsynapse_card_yes).apply {
        text = yes
        setOnClickListener { if (waiting.isActive) waiting.resume(Unit) }
      }
    }
    choice.visibility = View.GONE
    hideOverlays(false)
    return always != null && remember.isChecked
  }

  private fun hideOverlays(hidden: Boolean) {
    if (Build.VERSION.SDK_INT >= Build.VERSION_CODES.S) window.setHideOverlayWindows(hidden)
  }

  private fun letLookFirst() {
    looking?.cancel()
    takePresses(false)
    if (!isInFront) return
    looking = scope.launch {
      delay(TIME_TO_LOOK)
      takePresses(true)
    }
  }

  private fun takePresses(enabled: Boolean) =
    listOf(R.id.tsynapse_card_yes, R.id.tsynapse_card_no, R.id.tsynapse_card_always).forEach {
      findViewById<View>(it).apply {
        isEnabled = enabled
        alpha = if (enabled) 1f else NOT_READY
      }
    }

  private fun TextView.showUnlessNull(shown: String?) {
    text = shown
    visibility = if (shown == null) View.GONE else View.VISIBLE
  }

  protected suspend fun end(message: String, isDone: Boolean) {
    say(message, isWorking = false)
    if (Build.VERSION.SDK_INT >= Build.VERSION_CODES.R) {
      val feeling = if (isDone) HapticFeedbackConstants.CONFIRM else HapticFeedbackConstants.REJECT
      window.decorView.performHapticFeedback(feeling)
    }
    delay(if (isDone) READING_TIME else LONG_READING_TIME)
    finish()
  }
}
