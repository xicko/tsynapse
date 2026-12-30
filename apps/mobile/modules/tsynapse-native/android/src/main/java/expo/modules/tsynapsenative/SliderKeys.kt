package expo.modules.tsynapsenative

import android.app.Activity
import android.view.KeyEvent
import android.view.View
import android.view.accessibility.AccessibilityNodeInfo.AccessibilityAction
import android.widget.SeekBar
import expo.modules.core.interfaces.ReactActivityHandler

private val FORWARD = AccessibilityAction.ACTION_SCROLL_FORWARD
private val BACKWARD = AccessibilityAction.ACTION_SCROLL_BACKWARD

class SliderKeys(
  private val activity: Activity,
) : ReactActivityHandler {
  override fun onKeyDown(
    keyCode: Int,
    event: KeyEvent?,
  ): Boolean {
    val isSideways = keyCode == KeyEvent.KEYCODE_DPAD_RIGHT || keyCode == KeyEvent.KEYCODE_DPAD_LEFT
    if (!isSideways || event?.hasNoModifiers() != true) return false
    val focused = activity.window.currentFocus ?: return false
    val isMirrored = focused.layoutDirection == View.LAYOUT_DIRECTION_RTL
    val step = if (isMirrored == (keyCode == KeyEvent.KEYCODE_DPAD_LEFT)) FORWARD else BACKWARD
    val info = focused.createAccessibilityNodeInfo()
    if (info.className != SeekBar::class.java.name || step !in info.actionList) return false
    focused.performAccessibilityAction(step.id, null)
    return true
  }
}
