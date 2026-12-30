package expo.modules.tsynapsenative.explorer

import java.io.IOException
import java.nio.file.AccessDeniedException
import java.nio.file.FileAlreadyExistsException
import java.nio.file.NoSuchFileException
import java.nio.file.NotDirectoryException

private const val NO_ROOM = "No space left"
private const val TOO_LARGE = "File too large"

internal enum class Trouble(val code: String) {
  MISSING("missing"),
  EXISTS("exists"),
  STALE("stale"),
  DENIED("denied"),
  FULL("full"),
  BAD_NAME("bad_name"),
  TOO_LARGE("too_large"),
  GONE("gone"),
  NO_ORIGIN("no-origin"),
  UNSUPPORTED("unsupported"),
  LOCKED("locked"),
  DAMAGED("damaged"),
  FAILED("failed"),
}

internal class ExplorerException(val trouble: Trouble, reason: String, cause: IOException? = null) : IOException(reason, cause)

internal fun explained(failure: IOException): ExplorerException = when (failure) {
  is ExplorerException -> failure
  is NoSuchFileException -> ExplorerException(Trouble.MISSING, "It is not there any more.", failure)
  is NotDirectoryException -> ExplorerException(Trouble.UNSUPPORTED, "It is not a folder.", failure)
  is FileAlreadyExistsException -> ExplorerException(Trouble.EXISTS, "The name is taken.", failure)
  is AccessDeniedException -> ExplorerException(Trouble.DENIED, "Android does not let the app in.", failure)
  else -> explainedByItsWords(failure)
}

private fun explainedByItsWords(failure: IOException): ExplorerException {
  val words = failure.message.orEmpty()
  return when {
    NO_ROOM in words -> ExplorerException(Trouble.FULL, "There is no room left.", failure)
    TOO_LARGE in words -> ExplorerException(Trouble.TOO_LARGE, "The place takes no file of this size.", failure)
    else -> ExplorerException(Trouble.FAILED, "The phone cannot do it.", failure)
  }
}
