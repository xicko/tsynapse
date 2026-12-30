package expo.modules.tsynapsenative.push

import org.json.JSONArray
import org.json.JSONObject
import org.junit.After
import org.junit.Assert.assertEquals
import org.junit.Assert.assertTrue
import org.junit.Test
import org.junit.runner.RunWith
import org.robolectric.RobolectricTestRunner
import java.io.File

@RunWith(RobolectricTestRunner::class)
class OnScreenTest {
  private val examples = JSONArray(File("../../../../../server/internal/push/testdata/pages.json").readText()).let { all ->
    List(all.length()) { Example(all.getJSONObject(it)) }
  }

  private class Example(from: JSONObject) {
    val data = from.getJSONObject("data").let { data -> data.keys().asSequence().associateWith(data::getString) } +
      ("category" to from.getString("category"))
    val shownOn = from.getJSONArray("shownOn").let { pages -> List(pages.length(), pages::getString) }
  }

  @After
  fun leave() {
    OnScreen.path = null
  }

  @Test
  fun `only a page that shows it leaves a message out`() {
    val pages = examples.flatMap { it.shownOn }.toSet() + "/agents/" + "/settings"
    assertTrue(pages.size > 15)
    for (example in examples) {
      val message = PushedMessage(key = "key", id = "id", title = null, body = null, channel = "default", data = example.data)
      val shownOn = pages.filter {
        OnScreen.path = it
        OnScreen.shows(message)
      }
      val expected = if ("folder" in example.data) pages else example.shownOn.toSet()
      assertEquals("${example.data}", expected, shownOn.toSet())
    }
    OnScreen.path = null
    assertTrue(examples.none { OnScreen.shows(PushedMessage("key", "id", null, null, "default", data = it.data)) })
  }
}
