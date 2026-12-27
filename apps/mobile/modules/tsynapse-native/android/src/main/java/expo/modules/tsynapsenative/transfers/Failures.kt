package expo.modules.tsynapsenative.transfers

import java.io.IOException

private const val NO_ROOM = 507
private const val DELETED = 410

private val mayPassLater = setOf(502, 503, 504)

internal sealed class TransferException(message: String, cause: IOException? = null) : IOException(message, cause)

internal class RefusedException(
  val status: Int,
  val detail: String?,
  val offset: Long? = null,
  val isAboutTheRequest: Boolean = false,
  val isAboutGroups: Boolean = false,
  val isAboutShelves: Boolean = false,
) : TransferException("refused with $status")

internal class UnreachableException(reason: String, cause: IOException? = null) : TransferException(reason, cause)

internal class AnotherComputerException : TransferException("something else answers at the address of that computer")

internal class FileNeededException(val problem: Problem? = null) : TransferException("the file has to be chosen again")

internal class ChangedFileException : TransferException("the file changed or is gone")

internal class UnreadableFileException(cause: IOException) : TransferException("the file cannot be read now", cause)

internal class FullPhoneException(cause: IOException? = null) : TransferException("this phone has no room", cause)

internal class DamagedFileException : TransferException("the content does not match its hash")

internal class SenderGoneException : TransferException("the device that sends it went away")

internal class WifiNeededException : TransferException("so much waits for Wi-Fi")

internal val IOException.isRefusal: Boolean
  get() = this is RefusedException && (status < 500 || status == NO_ROOM)

internal val IOException.isGone: Boolean
  get() = this is RefusedException && status == 404

internal val IOException.isGroupGone: Boolean
  get() = this is RefusedException && status == DELETED

internal val IOException.isConflict: Boolean
  get() = this is RefusedException && status == 409

internal val IOException.isMismatch: Boolean
  get() = this is RefusedException && status == 422 && !isAboutTheRequest

internal val IOException.isNoRoom: Boolean
  get() = this is RefusedException && status == NO_ROOM

internal val IOException.mayPass: Boolean
  get() = when (this) {
    is UnreachableException -> true
    is RefusedException -> status in mayPassLater
    else -> false
  }

internal val IOException.mayGoOn: Boolean
  get() = mayPass || this is UnreadableFileException || (this is RefusedException && offset != null && !isNoRoom)
