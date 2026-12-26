package expo.modules.tsynapsenative.wireless

import expo.modules.tsynapsenative.hub.HubReply
import kotlinx.coroutines.flow.Flow
import kotlinx.coroutines.flow.MutableStateFlow
import kotlinx.coroutines.flow.StateFlow
import kotlinx.coroutines.flow.asStateFlow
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
  data class Paired(val computer: String?) : PairingStep
}

internal class Pairing(
  private val announced: Flow<AnnouncedAdb>,
  private val pairAt: suspend (port: Int, code: String) -> HubReply<String?>,
  private val ownAddresses: () -> Set<InetAddress> = ::addressesOfThisPhone,
) {
  private val steps = MutableStateFlow<PairingStep>(PairingStep.Looking)
  private var port: Int? = null
  private var timesAsked = 0

  val step: StateFlow<PairingStep> = steps.asStateFlow()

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
    steps.value = when (val reply = pairAt(asked, code)) {
      is HubReply.Given -> PairingStep.Paired(reply.value)
      is HubReply.Refused -> asking(PairingProblem.Refused(reply.detail))
      HubReply.Away -> asking(PairingProblem.HubAway)
    }
  }
}
