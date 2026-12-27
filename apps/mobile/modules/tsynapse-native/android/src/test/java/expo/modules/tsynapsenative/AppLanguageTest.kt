package expo.modules.tsynapsenative

import expo.modules.tsynapsenative.testing.context
import org.junit.Assert.assertEquals
import org.junit.Assert.assertFalse
import org.junit.Assert.assertNull
import org.junit.Assert.assertTrue
import org.junit.Test
import org.junit.runner.RunWith
import org.robolectric.RobolectricTestRunner
import org.robolectric.annotation.Config

@RunWith(RobolectricTestRunner::class)
class AppLanguageTest {
  private val language = AppLanguage(context)

  @Test
  fun `Android keeps the chosen language until the phone decides again`() {
    assertTrue(language.isSupported)
    assertNull(language.chosen())
    language.choose("mn")
    assertEquals("mn", language.chosen())
    language.choose(null)
    assertNull(language.chosen())
  }

  @Test
  @Config(sdk = [31])
  fun `before Android 13 the choice stays in the app`() {
    language.choose("mn")
    assertFalse(language.isSupported)
    assertNull(language.chosen())
  }
}
