package expo.modules.tsynapsenative.look

import android.content.Context
import android.content.SharedPreferences
import androidx.annotation.ColorRes
import androidx.annotation.StyleRes
import androidx.core.content.edit
import expo.modules.tsynapsenative.R

private const val FILE = "tsynapse-look"
private const val COLOR = "color"

internal enum class AppColor(val value: String, @ColorRes val accent: Int, @StyleRes val style: Int) {
  INDIGO("indigo", R.color.tsynapse_accent_indigo, R.style.TsynapseColor_Indigo),
  BLUE("blue", R.color.tsynapse_accent_blue, R.style.TsynapseColor_Blue),
  TEAL("teal", R.color.tsynapse_accent_teal, R.style.TsynapseColor_Teal),
  GREEN("green", R.color.tsynapse_accent_green, R.style.TsynapseColor_Green),
  ORANGE("orange", R.color.tsynapse_accent_orange, R.style.TsynapseColor_Orange),
  PINK("pink", R.color.tsynapse_accent_pink, R.style.TsynapseColor_Pink),
  VIOLET("violet", R.color.tsynapse_accent_violet, R.style.TsynapseColor_Violet),
  GRAPHITE("graphite", R.color.tsynapse_accent_graphite, R.style.TsynapseColor_Graphite),
  ;

  companion object {
    fun of(context: Context): AppColor {
      val kept = kept(context).getString(COLOR, null)
      return entries.find { it.value == kept } ?: INDIGO
    }

    fun keep(context: Context, color: String) {
      if (of(context).value != color) kept(context).edit { putString(COLOR, color) }
    }

    private fun kept(context: Context): SharedPreferences =
      context.createDeviceProtectedStorageContext().getSharedPreferences(FILE, Context.MODE_PRIVATE)
  }
}
