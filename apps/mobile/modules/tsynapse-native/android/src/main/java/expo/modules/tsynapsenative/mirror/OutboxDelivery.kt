package expo.modules.tsynapsenative.mirror

import android.os.SystemClock
import expo.modules.tsynapsenative.hub.HubAnswer
import expo.modules.tsynapsenative.hub.HubLink
import expo.modules.tsynapsenative.logInfo
import expo.modules.tsynapsenative.storage.Outbox
import expo.modules.tsynapsenative.storage.SentReport
import expo.modules.tsynapsenative.storage.WaitingBatch
import kotlinx.coroutines.sync.Mutex
import kotlinx.coroutines.sync.withLock
import java.util.concurrent.TimeUnit

private const val HUB_FAILED = 500

internal val unknownRoute = setOf(404, 405)
private val untilTheHubIsNewer = TimeUnit.HOURS.toMillis(1)

private enum class Step { MORE, DONE, FAILED }

internal class OutboxDelivery(
  private val outbox: Outbox,
  private val hub: HubLink,
  private val sent: SentReport,
  private val removals: RemovalReport,
  private val state: () -> String,
  private val missesCodes: () -> Boolean = { false },
  private val pause: DeliveryPause = DeliveryPause(),
  private val now: () -> Long = System::currentTimeMillis,
  private val uptime: () -> Long = SystemClock::elapsedRealtime,
) {
  private val turn = Mutex()
  private val batchSize = BatchSize()
  private var oneByOneUntil = Long.MIN_VALUE

  val isDue: Boolean
    get() = outbox.size > 0 || removals.isDue

  val mustReport: Boolean
    get() = sent.isDue(state(), missesCodes(), outbox.leftOutInAll)

  suspend fun deliverAll(): Boolean = turn.withLock {
    val delivered = deliverWhatWaits() && removals.send()
    if (delivered) pause.end() else pause.begin()
    if (delivered) report()
    delivered
  }

  private suspend fun deliverWhatWaits(): Boolean {
    while (outbox.size > 0) {
      if (!hub.knowsThisDevice()) return false
      when (if (uptime() < oneByOneUntil) deliverOne() else deliverBatch()) {
        Step.MORE -> continue
        Step.DONE -> return true
        Step.FAILED -> return false
      }
    }
    return true
  }

  private suspend fun deliverBatch(): Step {
    val batch = outbox.nextBatch(batchSize.next) ?: return whenNothingIsReady()
    val answer = send(batch)
    return when {
      answer is HubAnswer.Accepted -> {
        batchSize.worked(batch.items.size)
        if (outbox.settle(batch, answer.lastSequence ?: 0)) after(batch) else Step.FAILED
      }

      answer is HubAnswer.Refused && answer.status in unknownRoute -> {
        oneByOneUntil = uptime() + untilTheHubIsNewer
        Step.MORE
      }

      batch.items.size == 1 -> settleSingle(batch, answer)

      answer == HubAnswer.Unreachable -> if (batchSize.wasTooLarge(batch.items.size)) Step.MORE else Step.FAILED

      answer.isAboutTheContent -> {
        batchSize.takeApart(batch.items.size)
        Step.MORE
      }

      else -> Step.FAILED
    }
  }

  private suspend fun report() {
    if (uptime() < oneByOneUntil || !mustReport || !hub.knowsThisDevice()) return
    val answer = send(outbox.emptyBatch() ?: return)
    if (answer is HubAnswer.Refused && answer.status in unknownRoute) oneByOneUntil = uptime() + untilTheHubIsNewer
  }

  private suspend fun send(batch: WaitingBatch): HubAnswer {
    val state = state()
    val missesCodes = missesCodes()
    val body = batch.toJson(now(), state, missesCodes)
    val answer = hub.asDevice(batch.hubUrl) { hubUrl, deviceId -> mirrorBatch(hubUrl, deviceId, body) }
    if (answer is HubAnswer.Accepted) sent.remember(batch.hubUrl, state, missesCodes, batch.leftOut)
    return answer
  }

  private suspend fun deliverOne(): Step {
    val single = outbox.nextBatch(mostItems = 1) ?: return whenNothingIsReady()
    val answer = hub.asDevice(single.hubUrl) { hubUrl, deviceId -> mirror(hubUrl, deviceId, single.items.first().plainBody()) }
    return settleSingle(single, answer)
  }

  private fun settleSingle(single: WaitingBatch, answer: HubAnswer): Step {
    val sequence = single.items.first().sequence
    if (answer is HubAnswer.Refused) logInfo("the hub refused a notification: ${answer.status}")
    return when {
      answer is HubAnswer.Accepted -> {
        outbox.remove(sequence)
        after(single)
      }

      answer is HubAnswer.Refused && answer.isFinal -> {
        outbox.leaveOut(sequence)
        after(single)
      }

      else -> {
        if (answer.isAboutTheContent) outbox.moveBack(sequence)
        Step.FAILED
      }
    }
  }

  private fun after(batch: WaitingBatch) = if (batch.remaining > 0) Step.MORE else Step.DONE

  private fun whenNothingIsReady() = if (outbox.size == 0) Step.DONE else Step.FAILED

  private val HubAnswer.isAboutTheContent: Boolean
    get() = this is HubAnswer.Refused && (isFinal || status == HUB_FAILED)
}
