package expo.modules.tsynapsenative

import android.app.LocaleManager
import android.content.Context
import android.os.Build
import android.os.LocaleList
import androidx.annotation.RequiresApi

internal class AppLanguage(private val context: Context) {
  val isSupported: Boolean
    get() = Build.VERSION.SDK_INT >= Build.VERSION_CODES.TIRAMISU

  fun chosen(): String? {
    if (Build.VERSION.SDK_INT < Build.VERSION_CODES.TIRAMISU) return null
    return languages.applicationLocales.takeUnless(LocaleList::isEmpty)?.get(0)?.language
  }

  fun choose(language: String?) {
    if (Build.VERSION.SDK_INT < Build.VERSION_CODES.TIRAMISU) return
    languages.applicationLocales = LocaleList.forLanguageTags(language.orEmpty())
  }

  private val languages: LocaleManager
    @RequiresApi(Build.VERSION_CODES.TIRAMISU)
    get() = context.getSystemService(LocaleManager::class.java)
}
