package expo.modules.tsynapsenative.testing

import android.app.AppOpsManager
import android.location.Location
import android.location.LocationManager
import android.os.Process
import org.robolectric.annotation.Implementation
import org.robolectric.annotation.Implements
import org.robolectric.shadows.ShadowLocationManager

@Implements(LocationManager::class)
class ShadowTestProviders : ShadowLocationManager() {
  val mocked = mutableMapOf<String, Location?>()

  private fun checkRight() {
    val rights = context.getSystemService(AppOpsManager::class.java)
    val mode = rights.checkOpNoThrow(AppOpsManager.OPSTR_MOCK_LOCATION, Process.myUid(), context.packageName)
    if (mode != AppOpsManager.MODE_ALLOWED) throw SecurityException("not the mock location app")
  }

  private fun checkIsMocked(provider: String) = require(provider in mocked) { "no such test provider" }

  @Implementation
  fun addTestProvider(
    provider: String,
    requiresNetwork: Boolean,
    requiresSatellite: Boolean,
    requiresCell: Boolean,
    hasMonetaryCost: Boolean,
    supportsAltitude: Boolean,
    supportsSpeed: Boolean,
    supportsBearing: Boolean,
    powerUsage: Int,
    accuracy: Int,
  ) {
    checkRight()
    require(provider !in mocked) { "the provider is there already" }
    mocked[provider] = null
  }

  @Implementation
  fun setTestProviderEnabled(provider: String, isEnabled: Boolean) {
    checkRight()
    checkIsMocked(provider)
  }

  @Implementation
  fun setTestProviderLocation(provider: String, location: Location) {
    checkRight()
    checkIsMocked(provider)
    require(location.hasAccuracy() && location.time > 0 && location.elapsedRealtimeNanos > 0) { "incomplete location" }
    mocked[provider] = location
  }

  @Implementation
  fun removeTestProvider(provider: String) {
    checkRight()
    checkIsMocked(provider)
    mocked -= provider
  }
}
