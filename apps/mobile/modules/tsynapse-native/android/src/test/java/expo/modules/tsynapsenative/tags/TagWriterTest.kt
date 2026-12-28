package expo.modules.tsynapsenative.tags

import android.app.Activity
import android.nfc.Tag
import kotlinx.coroutines.CoroutineStart
import kotlinx.coroutines.async
import kotlinx.coroutines.test.runTest
import org.junit.Assert.assertEquals
import org.junit.Assert.assertNull
import org.junit.Test
import org.junit.runner.RunWith
import org.robolectric.Robolectric
import org.robolectric.RobolectricTestRunner
import org.robolectric.shadow.api.Shadow

@RunWith(RobolectricTestRunner::class)
class TagWriterTest {
  private val sticker = FakeSticker()
  private val tag = Shadow.newInstanceOf(Tag::class.java)
  private val activity = Robolectric.buildActivity(Activity::class.java).setup().get()
  private val writer = TagWriter({ null }, { sticker })

  @Test
  fun `writes the next sticker once and leaves the others alone`() = runTest {
    writer.found(tag)
    assertEquals(0, sticker.writes)
    val written = async(start = CoroutineStart.UNDISPATCHED) {
      writer.write(activity, messageOf(CODE, "dev.example.tsynapse"), overwrite = false)
    }
    writer.found(tag)
    assertEquals(WriteResult.DONE, written.await())
    writer.found(tag)
    assertEquals(1, sticker.writes)
  }

  @Test
  fun `writes nothing after it was stopped`() = runTest {
    val written = async(start = CoroutineStart.UNDISPATCHED) {
      writer.write(activity, messageOf(CODE, "dev.example.tsynapse"), overwrite = false)
    }
    writer.stop(activity)
    assertNull(written.await())
    writer.found(tag)
    assertEquals(0, sticker.writes)
  }

  @Test
  fun `a newer code takes the place of the one before`() = runTest {
    val first = async(start = CoroutineStart.UNDISPATCHED) {
      writer.write(activity, messageOf(CODE, "dev.example.tsynapse"), overwrite = false)
    }
    val second = async(start = CoroutineStart.UNDISPATCHED) {
      writer.write(activity, messageOf(OTHER_CODE, "dev.example.tsynapse"), overwrite = false)
    }
    assertNull(first.await())
    writer.found(tag)
    assertEquals(WriteResult.DONE, second.await())
    assertEquals(OTHER_CODE, codeIn(sticker.content))
  }
}
