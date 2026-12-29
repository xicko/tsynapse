package expo.modules.tsynapsenative

import android.app.Activity
import com.facebook.react.ReactActivity
import org.junit.Assert.assertEquals
import org.junit.Before
import org.junit.Test
import org.junit.runner.RunWith
import org.robolectric.Robolectric
import org.robolectric.RobolectricTestRunner

@RunWith(RobolectricTestRunner::class)
class PageInFrontTest {
  private class Page : ReactActivity()

  private val page = Robolectric.buildActivity(Page::class.java).get()
  private val nextPage = Robolectric.buildActivity(Page::class.java).get()
  private val bubble = Robolectric.buildActivity(Activity::class.java).get()

  @Before
  fun nothingIsOpen() = listOf(page, nextPage).forEach {
    PageInFront.onActivityResumed(it)
    PageInFront.onActivityPaused(it)
  }

  @Test
  fun `only a page of the app counts, not a bubble`() {
    PageInFront.onActivityResumed(bubble)
    assertEquals(false, PageInFront.isThere)
    PageInFront.onActivityResumed(page)
    PageInFront.onActivityPaused(bubble)
    assertEquals(true, PageInFront.isThere)
    PageInFront.onActivityPaused(page)
    assertEquals(false, PageInFront.isThere)
  }

  @Test
  fun `an old page that closes late does not hide the new one`() {
    PageInFront.onActivityResumed(page)
    PageInFront.onActivityResumed(nextPage)
    PageInFront.onActivityPaused(page)
    assertEquals(true, PageInFront.isThere)
  }
}
