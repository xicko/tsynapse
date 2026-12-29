package expo.modules.tsynapsenative

import android.app.Activity
import android.content.Context
import android.os.Bundle
import android.os.Looper
import android.view.KeyEvent
import android.view.View
import android.view.accessibility.AccessibilityNodeInfo
import android.view.accessibility.AccessibilityNodeInfo.AccessibilityAction
import android.widget.SeekBar
import org.junit.Assert.assertEquals
import org.junit.Assert.assertFalse
import org.junit.Assert.assertTrue
import org.junit.Test
import org.junit.runner.RunWith
import org.robolectric.Robolectric
import org.robolectric.RobolectricTestRunner
import org.robolectric.Shadows.shadowOf

private val forward = AccessibilityAction.ACTION_SCROLL_FORWARD
private val backward = AccessibilityAction.ACTION_SCROLL_BACKWARD

private class Part(
  context: Context,
  private val looksLike: String,
  private val steps: List<AccessibilityAction>,
) : View(context) {
  val done = mutableListOf<Int>()

  init {
    isFocusable = true
    isFocusableInTouchMode = true
  }

  override fun onInitializeAccessibilityNodeInfo(info: AccessibilityNodeInfo) {
    super.onInitializeAccessibilityNodeInfo(info)
    info.className = looksLike
    steps.forEach(info::addAction)
  }

  override fun performAccessibilityAction(
    action: Int,
    arguments: Bundle?,
  ): Boolean {
    done += action
    return false
  }
}

@RunWith(RobolectricTestRunner::class)
class SliderKeysTest {
  private val activity = Robolectric.buildActivity(Activity::class.java).setup().get()
  private val keys = TsynapseNativePackage().createReactActivityHandlers(activity).single()

  private fun focusOn(
    looksLike: Class<*> = SeekBar::class.java,
    steps: List<AccessibilityAction> = listOf(forward, backward),
  ) = Part(activity, looksLike.name, steps).also {
    activity.setContentView(it)
    shadowOf(Looper.getMainLooper()).idle()
    assertTrue(it.requestFocus())
  }

  private fun press(
    key: Int,
    held: Int = 0,
  ) = keys.onKeyDown(key, KeyEvent(0, 0, KeyEvent.ACTION_DOWN, key, 0, held))

  @Test
  fun `the arrows to the side move a slider and keep the focus there`() {
    val slider = focusOn()
    assertTrue(press(KeyEvent.KEYCODE_DPAD_RIGHT))
    assertTrue(press(KeyEvent.KEYCODE_DPAD_LEFT))
    assertEquals(listOf(forward.id, backward.id), slider.done)
  }

  @Test
  fun `other keys go on`() {
    val slider = focusOn()
    assertFalse(press(KeyEvent.KEYCODE_DPAD_DOWN))
    assertFalse(press(KeyEvent.KEYCODE_TAB))
    assertFalse(press(KeyEvent.KEYCODE_DPAD_LEFT, KeyEvent.META_ALT_ON))
    assertTrue(slider.done.isEmpty())
  }

  @Test
  fun `a slider that is off lets the focus go on`() {
    val slider = focusOn(steps = emptyList())
    assertFalse(press(KeyEvent.KEYCODE_DPAD_RIGHT))
    assertTrue(slider.done.isEmpty())
  }

  @Test
  fun `a list that scrolls is left alone`() {
    val list = focusOn(looksLike = View::class.java)
    assertFalse(press(KeyEvent.KEYCODE_DPAD_RIGHT))
    assertTrue(list.done.isEmpty())
  }

  @Test
  fun `nothing happens without a focus`() {
    assertFalse(press(KeyEvent.KEYCODE_DPAD_RIGHT))
  }
}
