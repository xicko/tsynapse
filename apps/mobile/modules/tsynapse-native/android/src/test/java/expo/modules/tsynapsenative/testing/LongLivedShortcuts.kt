package expo.modules.tsynapsenative.testing

import android.content.pm.ShortcutManager
import org.robolectric.annotation.Implementation
import org.robolectric.annotation.Implements
import org.robolectric.shadows.ShadowShortcutManager

@Implements(ShortcutManager::class)
class LongLivedShortcuts : ShadowShortcutManager() {
  @Implementation
  override fun removeLongLivedShortcuts(shortcutIds: List<String>) = removeDynamicShortcuts(shortcutIds)
}
