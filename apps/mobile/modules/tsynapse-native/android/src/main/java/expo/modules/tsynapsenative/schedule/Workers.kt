package expo.modules.tsynapsenative.schedule

import android.content.Context
import androidx.work.CoroutineWorker
import androidx.work.WorkerParameters
import expo.modules.tsynapsenative.Services
import expo.modules.tsynapsenative.locked.WaitingLine
import expo.modules.tsynapsenative.logFailure
import expo.modules.tsynapsenative.shelves.lookForPictures
import expo.modules.tsynapsenative.storage.Connection
import expo.modules.tsynapsenative.transfers.Holder
import kotlinx.coroutines.CancellationException
import kotlinx.coroutines.delay

private const val MOST_ATTEMPTS = 6
private const val MOST_LATE_ATTEMPTS = 2

internal abstract class ServiceWorker(context: Context, parameters: WorkerParameters) :
  CoroutineWorker(context, parameters) {

  protected open val mostAttempts = MOST_ATTEMPTS

  protected open val asksTheHub = false

  protected abstract suspend fun run(services: Services): Boolean

  protected open fun gaveUp(services: Services) = Unit

  final override suspend fun doWork(): Result {
    val done = try {
      run(Services.of(applicationContext))
    } catch (cancelled: CancellationException) {
      throw cancelled
    } catch (failure: RuntimeException) {
      logFailure(javaClass.simpleName, failure)
      false
    }
    if (!done && asksTheHub) Services.of(applicationContext).connection.earlyLook.hubWasSilent()
    if (!done && runAttemptCount + 1 < mostAttempts) return Result.retry()
    if (!done) gaveUp(Services.of(applicationContext))
    return Result.success()
  }
}

internal class BatteryWorker(context: Context, parameters: WorkerParameters) : ServiceWorker(context, parameters) {
  override suspend fun run(services: Services): Boolean {
    services.keepListening()
    val reached = services.battery.report() && services.phoneState.report() && services.facts.report()
    services.widgets.refreshNow()
    if (reached) {
      services.deliver()
      services.inbox.look()
      services.lookForPictures()
      services.neighbours.report()
    }
    return reached
  }
}

internal class InboxWorker(context: Context, parameters: WorkerParameters) : ServiceWorker(context, parameters) {
  override val asksTheHub = true

  override suspend fun run(services: Services): Boolean {
    if (!services.facts.report() || !services.inbox.look()) return false
    services.transfersWithNetwork().engine.workAs(Holder.INBOX)
    return services.inbox.look()
  }
}

internal class CopyWorker(context: Context, parameters: WorkerParameters) : ServiceWorker(context, parameters) {
  override val asksTheHub = true

  override suspend fun run(services: Services): Boolean = services.clipboard.arrivals.look()
}

internal class LostMessagesWorker(context: Context, parameters: WorkerParameters) :
  ServiceWorker(context, parameters) {

  override suspend fun run(services: Services): Boolean {
    services.deliver()
    return !services.lostMessages.areDue
  }

  override fun gaveUp(services: Services) = services.lostMessages.giveUp()
}

internal class WhatIsOverWorker(context: Context, parameters: WorkerParameters) :
  ServiceWorker(context, parameters) {

  override suspend fun run(services: Services): Boolean = services.messagesBack.takeAwayWhatIsOver()
}

internal class MessagesBackWorker(context: Context, parameters: WorkerParameters) :
  ServiceWorker(context, parameters) {

  override suspend fun run(services: Services): Boolean {
    delay(inputData.getLong(WorkSchedule.DELAY, 0))
    try {
      services.messagesBack.bringBack()
    } finally {
      WaitingLine(applicationContext).hide()
    }
    return true
  }
}

internal class GroupNewsWorker(context: Context, parameters: WorkerParameters) : ServiceWorker(context, parameters) {
  override suspend fun run(services: Services): Boolean {
    services.transfers.tellAboutIncompleteGroups()
    return true
  }
}

internal open class ConnectionWorker(context: Context, parameters: WorkerParameters) : ServiceWorker(context, parameters) {
  protected open val isEarly = false

  override suspend fun run(services: Services): Boolean {
    if (services.connection.watch.check(isEarly) != Connection.OK) return true
    services.transfers.engine.wake()
    services.deliver()
    return true
  }
}

internal class EarlyConnectionWorker(context: Context, parameters: WorkerParameters) : ConnectionWorker(context, parameters) {
  override val isEarly = true
}

internal class HubAwayWorker(context: Context, parameters: WorkerParameters) : ServiceWorker(context, parameters) {
  override suspend fun run(services: Services): Boolean {
    services.connection.watch.checkWhatAnotherSaw()
    return true
  }
}

internal class WidgetWorker(context: Context, parameters: WorkerParameters) : ServiceWorker(context, parameters) {
  override suspend fun run(services: Services): Boolean = services.widgets.refreshNow()
}

internal class CleanupWorker(context: Context, parameters: WorkerParameters) : ServiceWorker(context, parameters) {
  override suspend fun run(services: Services): Boolean {
    services.keepListening()
    services.outbox.dropExpired()
    services.kept.dropOld()
    services.clipboard.pictures.dropOld()
    return true
  }
}

internal class UpdateWorker(context: Context, parameters: WorkerParameters) : ServiceWorker(context, parameters) {
  override val mostAttempts = MOST_LATE_ATTEMPTS

  override suspend fun run(services: Services): Boolean = services.updates.follow()
}

internal class UpkeepWorker(context: Context, parameters: WorkerParameters) : ServiceWorker(context, parameters) {
  override suspend fun run(services: Services): Boolean {
    services.phoneRoot.keepUp()
    return true
  }
}

internal class AdbPortWorker(context: Context, parameters: WorkerParameters) : ServiceWorker(context, parameters) {
  override suspend fun run(services: Services): Boolean {
    services.portWatch.check()
    return true
  }
}

internal class DeliveryWorker(context: Context, parameters: WorkerParameters) : ServiceWorker(context, parameters) {
  override val asksTheHub = true

  override suspend fun run(services: Services): Boolean = services.deliver()

  override fun gaveUp(services: Services) {
    if (services.hasNews) WorkSchedule(applicationContext).deliverLate()
  }
}

internal class LateDeliveryWorker(context: Context, parameters: WorkerParameters) :
  ServiceWorker(context, parameters) {

  override val mostAttempts = MOST_LATE_ATTEMPTS

  override suspend fun run(services: Services): Boolean = services.deliver()
}

internal class BubbleWorker(context: Context, parameters: WorkerParameters) : ServiceWorker(context, parameters) {
  override suspend fun run(services: Services): Boolean {
    services.bubbles.settle()
    return true
  }
}
