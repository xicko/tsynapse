package expo.modules.tsynapsenative.clipboard

import android.content.Context
import expo.modules.tsynapsenative.hub.HubCalls
import expo.modules.tsynapsenative.hub.NetworkWatch
import expo.modules.tsynapsenative.storage.ServiceSettings
import kotlinx.coroutines.CoroutineScope

private const val TIME_FOR_A_COPY = 8_000L

internal class SharedClipboard(
  context: Context,
  private val settings: ServiceSettings,
  calls: HubCalls,
  network: NetworkWatch,
  phone: PhoneWithRoot,
  scope: CoroutineScope,
  lookSoon: () -> Unit,
) {
  val clips = ClipApi(calls)
  val waysToSend = WaysToSend(context, settings)
  val trustedApps = TrustedApps(settings)
  val pictures = CopiedPictures(context, clips, mayMove = { !network.isMetered })
  val copiesOut = CopiesOut(settings, phone, waysToSend, clips, scope, followNetwork = network::start)
  val arrivals = Arrivals(
    context = context,
    settings = settings,
    api = ClipApi(calls.within(TIME_FOR_A_COPY)),
    pictures = pictures,
    waysToSend = waysToSend,
    followNetwork = network::start,
    beforeWriting = copiesOut::weWrite,
    lookSoon = lookSoon,
  )

  fun takeCopies(enabled: Boolean) {
    settings.takesCopies = enabled
    if (!enabled) pictures.dropAllBut(null)
  }

  fun hubChanged() {
    waysToSend.offer(isShared = false)
    pictures.dropAllBut(null)
  }
}
