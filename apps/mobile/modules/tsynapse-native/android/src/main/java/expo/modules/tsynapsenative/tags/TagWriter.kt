package expo.modules.tsynapsenative.tags

import android.app.Activity
import android.nfc.NdefMessage
import android.nfc.NfcAdapter
import android.nfc.Tag
import android.os.Handler
import android.os.Looper
import kotlinx.coroutines.CompletableDeferred
import java.util.concurrent.atomic.AtomicReference

private const val EVERY_KIND = NfcAdapter.FLAG_READER_NFC_A or
  NfcAdapter.FLAG_READER_NFC_B or
  NfcAdapter.FLAG_READER_NFC_F or
  NfcAdapter.FLAG_READER_NFC_V

private const val TIME_TO_LIFT = 1_000

internal class TagWriter(
  private val adapter: () -> NfcAdapter?,
  private val open: (Tag) -> Sticker? = ::stickerOf,
) {
  private class Wish(val message: NdefMessage, val overwrite: Boolean) {
    val answer = CompletableDeferred<WriteResult?>()
  }

  private val current = AtomicReference<Wish?>()

  suspend fun write(activity: Activity, message: NdefMessage, overwrite: Boolean): WriteResult? {
    val wish = Wish(message, overwrite)
    current.getAndSet(wish)?.answer?.complete(null)
    listen(activity)
    return wish.answer.await()
  }

  fun listen(activity: Activity) {
    if (current.get() != null) adapter()?.enableReaderMode(activity, ::found, EVERY_KIND, null)
  }

  fun stop(activity: Activity?) {
    current.getAndSet(null)?.answer?.complete(null)
    if (activity?.isDestroyed == false) adapter()?.disableReaderMode(activity)
  }

  internal fun found(tag: Tag) {
    val wish = current.get() ?: return ignore(tag)
    val written = writeOn({ open(tag) }, wish.message, wish.overwrite)
    ignore(tag)
    current.compareAndSet(wish, null)
    wish.answer.complete(written)
  }

  private fun ignore(tag: Tag) {
    adapter()?.ignore(tag, TIME_TO_LIFT, null, Handler(Looper.getMainLooper()))
  }
}
