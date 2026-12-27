package expo.modules.tsynapsenative

import android.app.LocaleManager
import android.content.Context
import android.content.res.Configuration
import android.os.Build
import androidx.annotation.StringRes

internal fun wordOfThePhone(context: Context, @StringRes id: Int): String {
  if (Build.VERSION.SDK_INT < Build.VERSION_CODES.TIRAMISU) return context.getString(id)
  val spoken = context.getSystemService(LocaleManager::class.java).systemLocales
  return context.createConfigurationContext(Configuration().apply { setLocales(spoken) }).getString(id)
}
