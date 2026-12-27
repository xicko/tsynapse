package expo.modules.tsynapsenative.hub

import android.os.LocaleList
import okhttp3.Request

internal fun Request.Builder.inTheLanguageOfTheReader(): Request.Builder =
  header("Accept-Language", LocaleList.getDefault().toLanguageTags())
