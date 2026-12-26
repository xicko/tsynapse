package expo.modules.tsynapsenative.wireless

import expo.modules.tsynapsenative.hub.HubCalls
import expo.modules.tsynapsenative.hub.HubReply
import expo.modules.tsynapsenative.hub.TailnetGuard
import expo.modules.tsynapsenative.testing.Fixture
import expo.modules.tsynapsenative.testing.TestHub
import kotlinx.coroutines.runBlocking
import okhttp3.mockwebserver.MockResponse
import org.junit.After
import org.junit.Assert.assertEquals
import org.junit.Test
import org.junit.runner.RunWith
import org.robolectric.RobolectricTestRunner

@RunWith(RobolectricTestRunner::class)
class PairingApiTest {
  private val fixture = Fixture()
  private var phone: String? = "phone-1"
  private val calls = HubCalls(TailnetGuard({ false }, { false }), fixture.settings::hubUrl, 2_000)
  private val api = PairingApi(calls) { phone }

  @After
  fun close() = fixture.close()

  private fun hubSays(pair: MockResponse, nodes: MockResponse = TestHub.problem(500)) {
    fixture.hub.respond = { if (it.path.endsWith("/adb/pair")) pair else nodes }
  }

  private fun pair() = runBlocking { api.pair(40_123, "012345") }

  @Test
  fun `sends the port and the code of this phone and names the computer`() {
    val nodes = """{"items":[{"id":"node-1","displayName":"Laptop"},{"id":"node-2","displayName":"Desk"}]}"""
    hubSays(TestHub.json("""{"nodeId":"node-2"}"""), TestHub.json(nodes))
    assertEquals(HubReply.Given("Desk"), pair())
    val request = fixture.hub.requests.first()
    assertEquals("POST /api/v1/devices/phone-1/adb/pair", "${request.method} ${request.path}")
    assertEquals(40_123, request.json.getInt("port"))
    assertEquals("012345", request.json.getString("code"))
  }

  @Test
  fun `a computer without a known name is paired all the same`() {
    hubSays(TestHub.json("""{"nodeId":"node-2"}"""))
    assertEquals(HubReply.Given(null), pair())
  }

  @Test
  fun `gives the reason of the hub`() {
    val refused = TestHub.problem(409).setBody("""{"status":409,"detail":"The phone did not take this code."}""")
    hubSays(refused)
    assertEquals(HubReply.Refused(409, "The phone did not take this code."), pair())
  }

  @Test
  fun `without a hub that knows this phone nothing is sent`() {
    phone = null
    assertEquals(HubReply.Away, pair())
    assertEquals(0, fixture.hub.requests.size)
  }
}
