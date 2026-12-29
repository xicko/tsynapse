package expo.modules.tsynapsenative.storage

import androidx.core.database.sqlite.transaction
import expo.modules.tsynapsenative.storage.SettingName.HUB_URL
import expo.modules.tsynapsenative.storage.SettingName.REPORT_SENT
import java.util.concurrent.TimeUnit

private val atLeastEvery = TimeUnit.HOURS.toMillis(12)

internal class SentReport(
  private val database: ServiceDatabase,
  private val now: () -> Long = System::currentTimeMillis,
) {
  fun isDue(state: String, missesCodes: Boolean, leftOut: Long): Boolean {
    val sent = database.readSetting(REPORT_SENT) ?: return true
    val sentAt = sent.substringAfterLast(' ').toLongOrNull() ?: return true
    return sent.substringBeforeLast(' ') != written(state, missesCodes, leftOut) || now() - sentAt !in 0..<atLeastEvery
  }

  fun remember(hubUrl: String, state: String, missesCodes: Boolean, leftOut: Long) = database.writableDatabase.transaction {
    if (readSetting(HUB_URL) == hubUrl) saveSetting(REPORT_SENT, "${written(state, missesCodes, leftOut)} ${now()}")
  }

  private fun written(state: String, missesCodes: Boolean, leftOut: Long) =
    listOfNotNull(state, "without-codes".takeIf { missesCodes }, leftOut).joinToString(" ")
}
