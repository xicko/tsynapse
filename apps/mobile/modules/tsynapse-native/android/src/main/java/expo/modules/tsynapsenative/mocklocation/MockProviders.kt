package expo.modules.tsynapsenative.mocklocation

import android.app.AppOpsManager
import android.content.Context
import android.location.Location
import android.location.LocationManager
import android.location.provider.ProviderProperties
import android.os.Process
import android.os.SystemClock
import androidx.core.location.LocationManagerCompat

private const val METERS_OF_ACCURACY = 5f
private const val FUSED = "fused"
private val providers = listOf(LocationManager.GPS_PROVIDER, LocationManager.NETWORK_PROVIDER, FUSED)

internal class MockProviders(private val context: Context) {
  private val locations = context.getSystemService(LocationManager::class.java)
  private val rights = context.getSystemService(AppOpsManager::class.java)

  val areAllowed: Boolean
    get() = rights.checkOpNoThrow(AppOpsManager.OPSTR_MOCK_LOCATION, Process.myUid(), context.packageName) ==
      AppOpsManager.MODE_ALLOWED

  val locationIsOn: Boolean
    get() = LocationManagerCompat.isLocationEnabled(locations)

  fun take() = providers.forEach { provider ->
    remove(provider)
    locations.addTestProvider(
      provider,
      false,
      false,
      false,
      false,
      false,
      true,
      true,
      ProviderProperties.POWER_USAGE_LOW,
      ProviderProperties.ACCURACY_FINE,
    )
    locations.setTestProviderEnabled(provider, true)
  }

  fun put(position: Position) = providers.forEach { provider ->
    locations.setTestProviderLocation(
      provider,
      Location(provider).apply {
        latitude = position.point.latitude
        longitude = position.point.longitude
        accuracy = METERS_OF_ACCURACY
        speed = position.metersPerSecond.toFloat()
        bearing = position.bearing.toFloat()
        time = System.currentTimeMillis()
        elapsedRealtimeNanos = SystemClock.elapsedRealtimeNanos()
      },
    )
  }

  fun giveBack(): Boolean {
    if (!areAllowed) return false
    return try {
      providers.forEach(::remove)
      true
    } catch (_: SecurityException) {
      false
    }
  }

  private fun remove(provider: String) = try {
    locations.removeTestProvider(provider)
  } catch (_: IllegalArgumentException) {
    Unit
  }
}
