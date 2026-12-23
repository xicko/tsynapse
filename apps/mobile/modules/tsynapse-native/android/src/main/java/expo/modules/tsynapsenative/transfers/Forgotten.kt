package expo.modules.tsynapsenative.transfers

import java.util.concurrent.TimeUnit

private val otherHubsKept = TimeUnit.DAYS.toMillis(7)
private val sentKept = TimeUnit.DAYS.toMillis(1)
private val savedKept = TimeUnit.DAYS.toMillis(7)

internal fun Transfer.isForgotten(now: Long, hubUrl: String): Boolean {
  if (this.hubUrl != hubUrl) return now - startedAt > otherHubsKept
  if (state != State.FINISHED || (!isUpload && savedUri == null)) return false
  return now - changedAt > if (isUpload) sentKept else savedKept
}
