package expo.modules.tsynapsenative

import android.app.Activity
import android.content.Context
import android.content.pm.ApplicationInfo
import android.os.Bundle
import android.os.Looper
import android.view.KeyEvent
import android.view.View
import android.view.accessibility.AccessibilityNodeInfo
import android.view.accessibility.AccessibilityNodeInfo.AccessibilityAction
import android.widget.SeekBar
import com.facebook.react.R
import com.facebook.react.bridge.JavaOnlyArray
import com.facebook.react.bridge.JavaOnlyMap
import com.facebook.react.uimanager.ReactAccessibilityDelegate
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
  fun `from right to left the arrows turn around`() {
    activity.applicationInfo.flags = activity.applicationInfo.flags or ApplicationInfo.FLAG_SUPPORTS_RTL
    val slider = focusOn()
    slider.layoutDirection = View.LAYOUT_DIRECTION_RTL
    assertTrue(press(KeyEvent.KEYCODE_DPAD_RIGHT))
    assertTrue(press(KeyEvent.KEYCODE_DPAD_LEFT))
    assertEquals(listOf(backward.id, forward.id), slider.done)
  }

  @Test
  fun `a slider of the app is one that TalkBack moves up and down`() {
    val step = { name: String -> JavaOnlyMap.of("name", name) }
    val slider = View(activity)
    slider.setTag(R.id.role, ReactAccessibilityDelegate.Role.SLIDER)
    slider.setTag(R.id.accessibility_actions, JavaOnlyArray.of(step("increment"), step("decrement")))
    slider.setTag(R.id.accessibility_value, JavaOnlyMap.of("min", 0, "max", 100, "now", 40))
    ReactAccessibilityDelegate.setDelegate(slider, true, View.IMPORTANT_FOR_ACCESSIBILITY_AUTO)
    val info = slider.createAccessibilityNodeInfo()
    assertEquals(SeekBar::class.java.name, info.className)
    assertTrue(info.actionList.containsAll(listOf(forward, backward)))
    assertEquals(40f, info.rangeInfo.current)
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
