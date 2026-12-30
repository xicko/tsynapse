package expo.modules.tsynapsenative.camera

import android.Manifest.permission.ACCESS_MEDIA_LOCATION
import android.Manifest.permission.READ_EXTERNAL_STORAGE
import android.Manifest.permission.READ_MEDIA_IMAGES
import android.Manifest.permission.READ_MEDIA_VIDEO
import android.Manifest.permission.READ_MEDIA_VISUAL_USER_SELECTED
import android.content.Context
import android.content.pm.PackageManager
import android.os.Build

internal enum class PhotoAccess(val value: String) {
  ALL("all"),
  SELECTED("selected"),
  NONE("none"),
  ;

  companion object {
    private val forAll: List<String> = when {
      Build.VERSION.SDK_INT >= Build.VERSION_CODES.TIRAMISU -> listOf(READ_MEDIA_IMAGES, READ_MEDIA_VIDEO, ACCESS_MEDIA_LOCATION)
      Build.VERSION.SDK_INT >= Build.VERSION_CODES.Q -> listOf(READ_EXTERNAL_STORAGE, ACCESS_MEDIA_LOCATION)
      else -> listOf(READ_EXTERNAL_STORAGE)
    }

    val asksFor: List<String> =
      if (Build.VERSION.SDK_INT >= Build.VERSION_CODES.UPSIDE_DOWN_CAKE) forAll + READ_MEDIA_VISUAL_USER_SELECTED else forAll

    fun of(context: Context): PhotoAccess = of { context.checkSelfPermission(it) == PackageManager.PERMISSION_GRANTED }

    fun of(isGranted: (String) -> Boolean): PhotoAccess = when {
      forAll.all(isGranted) -> ALL
      isGranted(READ_MEDIA_VISUAL_USER_SELECTED) && isGranted(ACCESS_MEDIA_LOCATION) -> SELECTED
      else -> NONE
    }
  }
}
