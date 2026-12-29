package expo.modules.tsynapsenative.explorer

import java.io.IOException
import java.nio.file.AccessDeniedException
import java.nio.file.NoSuchFileException
import java.nio.file.NotDirectoryException

internal enum class Trouble(val code: String) {
  MISSING("missing"),
  STALE("stale"),
  DENIED("denied"),
  BAD_NAME("bad-name"),
  GONE("gone"),
  UNSUPPORTED("unsupported"),
  FAILED("failed"),
}

internal class ExplorerException(val trouble: Trouble, reason: String, cause: IOException? = null) : IOException(reason, cause)

internal fun explained(failure: IOException): ExplorerException = when (failure) {
  is ExplorerException -> failure
  is NoSuchFileException -> ExplorerException(Trouble.MISSING, "It is not there any more.", failure)
  is NotDirectoryException -> ExplorerException(Trouble.UNSUPPORTED, "It is not a folder.", failure)
  is AccessDeniedException -> ExplorerException(Trouble.DENIED, "Android does not let the app in.", failure)
  else -> ExplorerException(Trouble.FAILED, "The phone cannot read it.", failure)
}
