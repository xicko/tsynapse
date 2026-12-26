package expo.modules.tsynapsenative.transfers

import android.content.Intent
import android.net.Uri
import org.junit.Assert.assertEquals
import org.junit.Test
import org.junit.runner.RunWith
import org.robolectric.RobolectricTestRunner

@RunWith(RobolectricTestRunner::class)
class SavedFileTest {
  @Test
  fun `another app gets the address, the type and the name of a file on the hub, and no permission`() {
    val address = "http://hub.test:7420/api/v1/files/a/view"
    val intent = openAddressIntent(Uri.parse(address), "video/mp4", "film.mp4")
    assertEquals(Intent.ACTION_VIEW, intent.action)
    assertEquals(address, intent.dataString)
    assertEquals("video/mp4", intent.type)
    assertEquals("film.mp4", intent.getStringExtra("title"))
    assertEquals(Intent.FLAG_ACTIVITY_NEW_TASK, intent.flags)
  }
}
