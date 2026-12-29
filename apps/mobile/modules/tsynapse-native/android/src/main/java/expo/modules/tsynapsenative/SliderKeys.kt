package expo.modules.tsynapsenative

import android.app.Activity
import android.view.KeyEvent
import android.view.accessibility.AccessibilityNodeInfo.AccessibilityAction
import android.widget.SeekBar
import expo.modules.core.interfaces.ReactActivityHandler

class SliderKeys(
  private val activity: Activity,
) : ReactActivityHandler {
  override fun onKeyDown(
    keyCode: Int,
    event: KeyEvent?,
  ): Boolean {
    val step = stepOf(keyCode)
    if (step == null || event?.hasNoModifiers() != true) return false
    val focused = activity.window.currentFocus ?: return false
    val info = focused.createAccessibilityNodeInfo()
    if (info.className != SeekBar::class.java.name || step !in info.actionList) return false
    focused.performAccessibilityAction(step.id, null)
    return true
  }

  private fun stepOf(keyCode: Int): AccessibilityAction? =
    when (keyCode) {
      KeyEvent.KEYCODE_DPAD_RIGHT -> AccessibilityAction.ACTION_SCROLL_FORWARD
      KeyEvent.KEYCODE_DPAD_LEFT -> AccessibilityAction.ACTION_SCROLL_BACKWARD
      else -> null
    }
}
