package expo.modules.tsynapsenative.clipboard

import android.content.ContentProvider
import android.content.ContentValues
import android.net.Uri
import android.os.Binder
import android.os.Bundle
import android.os.IBinder
import android.os.Parcel
import android.os.Process
import expo.modules.tsynapsenative.Services

private const val ONLY_CALL = IBinder.FIRST_CALL_TRANSACTION
private const val CALLED_AS = "android.content.IOnPrimaryClipChangedListener"

internal class CopyListener(private val changed: () -> Unit) : Binder() {
  override fun onTransact(code: Int, data: Parcel, reply: Parcel?, flags: Int): Boolean {
    if (code != ONLY_CALL) return super.onTransact(code, data, reply, flags)
    data.enforceInterface(CALLED_AS)
    if (getCallingUid() == Process.SYSTEM_UID) changed()
    return true
  }
}

internal class CopyListenerProvider : ContentProvider() {
  override fun onCreate(): Boolean = true

  override fun call(method: String, arg: String?, extras: Bundle?): Bundle? {
    val context = context
    if (context == null || method != LISTENER || Binder.getCallingUid() != SHELL_UID) return null
    return Bundle().apply { putBinder(LISTENER, Services.of(context).clipboard.copiesOut.listener) }
  }

  override fun query(uri: Uri, columns: Array<String>?, where: String?, values: Array<String>?, order: String?) = null

  override fun getType(uri: Uri) = null

  override fun insert(uri: Uri, values: ContentValues?) = null

  override fun delete(uri: Uri, where: String?, values: Array<String>?) = 0

  override fun update(uri: Uri, content: ContentValues?, where: String?, values: Array<String>?) = 0

  companion object {
    const val LISTENER = "listener"
    const val ENDING = ".copies"
  }
}
