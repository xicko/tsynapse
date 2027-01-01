package expo.modules.tsynapsenative.mocklocation

import org.json.JSONException
import org.json.JSONObject

internal enum class MockState(val value: String) {
  RUNNING("running"),
  STOPPED("stopped"),
  FAILED("failed"),
}

internal enum class MockProblem(val value: String) {
  NOT_ALLOWED("not-allowed"),
  LOCATION_OFF("location-off"),
  OTHER("other"),
}

internal data class MockReport(
  val revision: Long,
  val state: MockState,
  val problem: MockProblem? = null,
  val hasBegun: Boolean = false,
) {
  fun write(): String = JSONObject()
    .put("revision", revision)
    .put("state", state.value)
    .putOpt("problem", problem?.value)
    .putOpt("hasBegun", hasBegun.takeIf { it })
    .toString()

  companion object {
    fun read(text: String): MockReport? = try {
      val saved = JSONObject(text)
      MockState.entries.find { it.value == saved.getString("state") }?.let { state ->
        val problem = MockProblem.entries.find { it.value == saved.optString("problem") }
        MockReport(saved.getLong("revision"), state, problem, saved.optBoolean("hasBegun"))
      }
    } catch (_: JSONException) {
      null
    }
  }
}
