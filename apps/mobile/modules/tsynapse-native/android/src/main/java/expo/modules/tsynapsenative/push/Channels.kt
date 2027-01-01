package expo.modules.tsynapsenative.push

import android.content.Context
import androidx.core.app.NotificationChannelCompat
import androidx.core.app.NotificationChannelGroupCompat
import androidx.core.app.NotificationCompat
import androidx.core.app.NotificationManagerCompat
import expo.modules.tsynapsenative.R
import expo.modules.tsynapsenative.ring.alarmSound
import expo.modules.tsynapsenative.ring.asAnAlarm

private const val MESSAGES = "messages"
private const val THIS_PHONE = "this-phone"
private const val BEFORE_THERE_WERE_KINDS = "urgent"

internal object Channels {
  const val APPROVALS = "approvals"
  const val CODES = "codes"
  const val RING = "ring"
  const val DEVICES = "devices"
  const val DEFAULT = "default"
  const val QUIET = "quiet"
  const val CONNECTION = "connection"
  const val TRANSFERS = "transfers"
  const val SHELLS = "shells"
  const val ONLOOKERS = "onlookers"
  const val MOCK_LOCATION = "mock-location"
  const val PROBLEMS = "problems"
  const val BEFORE_UNLOCK = "before-unlock"

  const val AGENTS = "agents"
  const val AT_WORK = "at-work"
  private const val NOTES = "notes"
  const val FILES = "files"
  private const val JOBS = "jobs"
  private const val MIRRORED = "mirrored"

  private val loud = setOf(APPROVALS, CODES, RING, DEVICES, NOTES, JOBS, MIRRORED, BEFORE_UNLOCK)

  fun forMessage(requested: String?, data: Map<String, String>): String = when {
    requested == QUIET -> QUIET
    "approvalId" in data -> APPROVALS
    "code" in data -> CODES
    else -> forCategory(data["category"])
  }

  private fun forCategory(category: String?): String = when (category) {
    "agents", "morning" -> AGENTS
    "computers", "devices" -> DEVICES
    "files" -> FILES
    "jobs", "rules" -> JOBS
    "note" -> NOTES
    "notification" -> MIRRORED
    "problems", HUB_BACK -> PROBLEMS
    "ring" -> RING
    else -> DEFAULT
  }

  fun priorityOf(channel: String): Int = when (channel) {
    in loud -> NotificationCompat.PRIORITY_HIGH
    QUIET -> NotificationCompat.PRIORITY_LOW
    else -> NotificationCompat.PRIORITY_DEFAULT
  }

  fun create(context: Context) {
    val notifications = NotificationManagerCompat.from(context)
    notifications.createNotificationChannelGroupsCompat(
      listOf(
        group(context, MESSAGES, R.string.tsynapse_channels_messages),
        group(context, THIS_PHONE, R.string.tsynapse_channels_this_phone),
      ),
    )
    notifications.createNotificationChannelsCompat(
      listOf(
        message(context, APPROVALS, R.string.tsynapse_channel_approvals),
        message(context, CODES, R.string.tsynapse_channel_codes),
        message(context, AGENTS, R.string.tsynapse_channel_agents),
        message(context, AT_WORK, R.string.tsynapse_channel_at_work),
        message(context, NOTES, R.string.tsynapse_channel_notes),
        message(context, FILES, R.string.tsynapse_channel_files),
        message(context, JOBS, R.string.tsynapse_channel_jobs),
        message(context, DEVICES, R.string.tsynapse_channel_devices),
        message(context, MIRRORED, R.string.tsynapse_channel_mirrored),
        message(context, PROBLEMS, R.string.tsynapse_channel_problems),
        message(context, DEFAULT, R.string.tsynapse_channel_default),
        message(context, QUIET, R.string.tsynapse_channel_quiet),
        channel(
          context,
          BEFORE_UNLOCK,
          R.string.tsynapse_channel_before_unlock,
          importanceOf(BEFORE_UNLOCK),
          THIS_PHONE,
        ),
        ringing(context),
        ofThisPhone(context, CONNECTION, R.string.tsynapse_channel_connection),
        ofThisPhone(context, TRANSFERS, R.string.tsynapse_channel_transfers),
        ofThisPhone(context, SHELLS, R.string.tsynapse_channel_shells),
        ofThisPhone(context, ONLOOKERS, R.string.tsynapse_channel_onlookers),
        ofThisPhone(context, MOCK_LOCATION, R.string.tsynapse_channel_mock_location),
      ),
    )
    notifications.deleteNotificationChannel(BEFORE_THERE_WERE_KINDS)
  }

  fun isShown(context: Context, channel: String): Boolean {
    val notifications = NotificationManagerCompat.from(context)
    val importance = notifications.getNotificationChannelCompat(channel)?.importance
    return mayNotify(context) && notifications.areNotificationsEnabled() &&
      importance != NotificationManagerCompat.IMPORTANCE_NONE
  }

  fun passesDoNotDisturb(context: Context, channel: String): Boolean? =
    NotificationManagerCompat.from(context).getNotificationChannelCompat(channel)?.canBypassDnd()

  private fun group(context: Context, id: String, name: Int) =
    NotificationChannelGroupCompat.Builder(id).setName(context.getString(name)).build()

  private fun message(context: Context, id: String, name: Int) = channel(context, id, name, importanceOf(id), MESSAGES)

  private fun ofThisPhone(context: Context, id: String, name: Int) =
    channel(context, id, name, NotificationManagerCompat.IMPORTANCE_LOW, THIS_PHONE)

  private fun ringing(context: Context) =
    NotificationChannelCompat.Builder(RING, NotificationManagerCompat.IMPORTANCE_HIGH)
      .setName(context.getString(R.string.tsynapse_channel_ring))
      .setGroup(THIS_PHONE)
      .setSound(alarmSound, asAnAlarm)
      .setVibrationEnabled(true)
      .build()

  private fun importanceOf(id: String): Int = when (id) {
    in loud -> NotificationManagerCompat.IMPORTANCE_HIGH
    QUIET, AT_WORK -> NotificationManagerCompat.IMPORTANCE_LOW
    else -> NotificationManagerCompat.IMPORTANCE_DEFAULT
  }

  private fun channel(context: Context, id: String, name: Int, importance: Int, group: String) =
    NotificationChannelCompat.Builder(id, importance).setName(context.getString(name)).setGroup(group).build()
}
