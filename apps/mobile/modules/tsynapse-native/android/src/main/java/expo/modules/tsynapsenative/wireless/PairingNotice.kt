package expo.modules.tsynapsenative.wireless

import android.app.Notification
import android.app.PendingIntent
import android.content.Context
import android.content.Intent
import android.net.Uri
import androidx.core.app.NotificationCompat
import androidx.core.app.RemoteInput
import expo.modules.tsynapsenative.R
import expo.modules.tsynapsenative.look.noticeOn
import expo.modules.tsynapsenative.push.Channels
import expo.modules.tsynapsenative.push.openAppIntent
import expo.modules.tsynapsenative.push.postNotice
import expo.modules.tsynapsenative.wirelessDebuggingSettings
import expo.modules.tsynapsenative.wordOfThePhone

private const val TAG = "tsynapse-pairing"
private const val CODE = "tsynapse.pairing-code"
private const val SERVICES_PAGE = "tsynapse://services"
private const val RESULT = 2
internal const val RUNNING_PAIRING = 7_201

internal fun typedCode(intent: Intent): String? =
  RemoteInput.getResultsFromIntent(intent)?.getCharSequence(CODE)?.toString()

internal class PairingNotice(
  private val context: Context,
  private val computer: String,
  private val lacksDeveloperOptions: Boolean,
) {
  fun of(step: PairingStep): Notification = when (step) {
    PairingStep.Looking -> build(about(R.string.tsynapse_pair_looking_title), whereTheCodeIs()) {
      setContentIntent(settings())
      setSilent(true)
      untilItEnds()
    }

    is PairingStep.Asking -> build(titleOf(step), textOf(step.problem)) {
      addAction(typeTheCode())
      untilItEnds()
    }

    PairingStep.Sending -> build(text(R.string.tsynapse_pair_sending_title), about(R.string.tsynapse_pair_sending_text)) {
      setProgress(0, 0, true)
      setSilent(true)
      untilItEnds()
    }

    PairingStep.Paired -> build(about(R.string.tsynapse_pair_done_title), text(R.string.tsynapse_pair_done_text)) {
      leadsToServices()
    }
  }

  fun change(step: PairingStep) {
    postNotice(context, null, RUNNING_PAIRING) { of(step) }
  }

  fun tellTheEnd(end: PairingEnd) {
    postNotice(context, TAG, RESULT) { of(end) }
  }

  fun of(end: PairingEnd): Notification = when (end) {
    PairingEnd.PAIRED -> of(PairingStep.Paired)

    PairingEnd.NOBODY -> build(text(R.string.tsynapse_pair_over_title), text(R.string.tsynapse_pair_over_text)) {
      leadsToServices()
    }

    PairingEnd.UNKNOWN -> build(about(R.string.tsynapse_pair_unknown_title), whereItWouldBe()) {
      setAutoCancel(true)
      setContentIntent(settings())
    }
  }

  private fun whereTheCodeIs(): String {
    val pairWithCode = wordOfThePhone(context, R.string.tsynapse_setting_pair_with_code)
    if (!lacksDeveloperOptions) return context.getString(R.string.tsynapse_pair_looking_text, pairWithCode)
    val buildNumber = wordOfThePhone(context, R.string.tsynapse_setting_build_number)
    return context.getString(R.string.tsynapse_pair_build_number, pairWithCode, buildNumber)
  }

  private fun whereItWouldBe(): String =
    context.getString(R.string.tsynapse_pair_unknown_text, wordOfThePhone(context, R.string.tsynapse_setting_paired_devices))

  private fun titleOf(step: PairingStep.Asking): String =
    if (step.problem == null) about(R.string.tsynapse_pair_asking_title) else text(R.string.tsynapse_pair_problem_title)

  private fun textOf(problem: PairingProblem?): String = when (problem) {
    null -> text(R.string.tsynapse_pair_asking_text)
    PairingProblem.NotSixDigits -> text(R.string.tsynapse_pair_not_six)
    PairingProblem.HubAway -> text(R.string.tsynapse_pair_hub_away)
    is PairingProblem.Refused -> problem.detail ?: text(R.string.tsynapse_pair_refused)
  }

  private fun text(id: Int): String = context.getString(id)

  private fun about(id: Int): String = context.getString(id, computer)

  private fun build(title: String, text: String, more: NotificationCompat.Builder.() -> Unit): Notification =
    noticeOn(context, Channels.DEVICES)
      .setContentTitle(title)
      .setContentText(text)
      .setStyle(NotificationCompat.BigTextStyle().bigText(text))
      .setPriority(NotificationCompat.PRIORITY_HIGH)
      .setLocalOnly(true)
      .apply(more)
      .build()

  private fun NotificationCompat.Builder.untilItEnds() {
    setOngoing(true)
    setForegroundServiceBehavior(NotificationCompat.FOREGROUND_SERVICE_IMMEDIATE)
    setDeleteIntent(service(PairingService.STOP, PendingIntent.FLAG_IMMUTABLE))
  }

  private fun NotificationCompat.Builder.leadsToServices() {
    setAutoCancel(true)
    setContentIntent(
      openAppIntent(context, TAG) {
        action = Intent.ACTION_VIEW
        data = Uri.parse(SERVICES_PAGE)
      },
    )
  }

  private fun typeTheCode(): NotificationCompat.Action {
    val field = RemoteInput.Builder(CODE).setLabel(text(R.string.tsynapse_pair_digits)).build()
    val typed = service(PairingService.TYPED, PendingIntent.FLAG_MUTABLE)
    return NotificationCompat.Action.Builder(0, text(R.string.tsynapse_pair_type), typed)
      .addRemoteInput(field)
      .setAuthenticationRequired(true)
      .setAllowGeneratedReplies(false)
      .setShowsUserInterface(false)
      .build()
  }

  private fun service(action: String, kind: Int): PendingIntent {
    val intent = Intent(context, PairingService::class.java).setAction(action)
    return PendingIntent.getService(context, 0, intent, PendingIntent.FLAG_UPDATE_CURRENT or kind)
  }

  private fun settings(): PendingIntent = PendingIntent.getActivity(
    context,
    TAG.hashCode(),
    wirelessDebuggingSettings(),
    PendingIntent.FLAG_UPDATE_CURRENT or PendingIntent.FLAG_IMMUTABLE,
  )
}
