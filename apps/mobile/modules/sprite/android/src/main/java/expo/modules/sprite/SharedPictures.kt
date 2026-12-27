package expo.modules.sprite

import java.lang.ref.WeakReference

internal class SharedPictures<Key : Any, Picture : Any> {
  private val held = HashMap<Key, WeakReference<Picture>>()

  @Synchronized
  fun of(key: Key, load: () -> Picture?): Picture? {
    held[key]?.get()?.let { return it }
    held.values.removeAll { it.get() == null }
    return load()?.also { held[key] = WeakReference(it) }
  }
}
