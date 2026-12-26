package expo.modules.tsynapsenative.wireless

import expo.modules.tsynapsenative.hub.HubReply
import kotlinx.coroutines.flow.Flow
import kotlinx.coroutines.flow.MutableStateFlow
import kotlinx.coroutines.flow.StateFlow
import kotlinx.coroutines.flow.asStateFlow
import kotlinx.coroutines.flow.first
import kotlinx.coroutines.withTimeoutOrNull
import java.net.InetAddress

private const val DIGITS = 6

internal sealed interface PairingProblem {
  data object NotSixDigits : PairingProblem
  data object HubAway : PairingProblem
  data class Refused(val detail: String?) : PairingProblem
}

internal sealed interface PairingStep {
  data object Looking : PairingStep
  data class Asking(val time: Int, val problem: PairingProblem? = null) : PairingStep
  data object Sending : PairingStep
  data object Paired : PairingStep
}

internal enum class PairingEnd { PAIRED, NOBODY, UNKNOWN }

internal class Pairing(
  private val announced: Flow<AnnouncedAdb>,
  private val pairAt: suspend (port: Int, code: String) -> HubReply<Unit>,
  private val ownAddresses: () -> Set<InetAddress> = ::addressesOfThisPhone,
) {
  private val steps = MutableStateFlow<PairingStep>(PairingStep.Looking)
  private var port: Int? = null
  private var timesAsked = 0
  private var lacksAnAnswer = false

  val step: StateFlow<PairingStep> = steps.asStateFlow()

  val isSending: Boolean
    get() = steps.value is PairingStep.Sending

  val end: PairingEnd
    get() = when {
      steps.value is PairingStep.Paired -> PairingEnd.PAIRED
      isSending || lacksAnAnswer -> PairingEnd.UNKNOWN
      else -> PairingEnd.NOBODY
    }

  suspend fun untilItEnds(longestMillis: Long): PairingEnd {
    withTimeoutOrNull(longestMillis) { steps.first { it is PairingStep.Paired } }
    steps.first { it !is PairingStep.Sending }
    return end
  }

  suspend fun look() = announced.collect { window ->
    if (window.port != port && window.addresses.any { it in ownAddresses() }) opened(window.port)
  }

  private fun opened(newPort: Int) {
    port = newPort
    if (steps.value is PairingStep.Looking || steps.value is PairingStep.Asking) steps.value = asking()
  }

  private fun asking(problem: PairingProblem? = null) = PairingStep.Asking(++timesAsked, problem)

  suspend fun send(typed: String) {
    val asked = port
    if (asked == null || steps.value !is PairingStep.Asking) return
    val code = typed.filterNot(Char::isWhitespace)
    if (code.length != DIGITS || code.any { it !in '0'..'9' }) {
      steps.value = asking(PairingProblem.NotSixDigits)
      return
    }
    steps.value = PairingStep.Sending
    val reply = pairAt(asked, code)
    if (reply is HubReply.Away) lacksAnAnswer = true
    steps.value = when (reply) {
      is HubReply.Given -> PairingStep.Paired
      is HubReply.Refused -> asking(PairingProblem.Refused(reply.detail))
      HubReply.Away -> asking(PairingProblem.HubAway)
    }
  }
}
