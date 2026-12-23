package expo.modules.tsynapsenative.transfers

import java.util.concurrent.TimeUnit

private val otherHubsKept = TimeUnit.DAYS.toMillis(7)
private val sentKept = TimeUnit.DAYS.toMillis(1)

internal fun Transfer.isForgotten(now: Long, hubUrl: String): Boolean {
  if (this.hubUrl != hubUrl) return now - startedAt > otherHubsKept
  return isUpload && state == State.FINISHED && now - changedAt > sentKept
}
