package expo.modules.filedigest

import android.content.ContentResolver
import android.net.Uri
import expo.modules.kotlin.exception.Exceptions
import expo.modules.kotlin.modules.Module
import expo.modules.kotlin.modules.ModuleDefinition
import expo.modules.kotlin.sharedobjects.SharedObject
import java.io.File
import java.io.FileNotFoundException
import java.io.InputStream

internal class FileDigest(open: () -> InputStream) : SharedObject() {
  val hasher = FileHasher(open)

  override fun sharedObjectDidRelease() = hasher.close()
}

class FileDigestModule : Module() {
  override fun definition() = ModuleDefinition {
    Name("TsynapseFileDigest")

    Class("FileDigest", FileDigest::class) {
      Constructor { uri: Uri ->
        FileDigest { open(uri) }
      }

      AsyncFunction("next") { digest: FileDigest, length: Long ->
        digest.hasher.next(length)
      }

      Function("finish") { digest: FileDigest ->
        digest.hasher.finish()
      }

      Function("close") { digest: FileDigest ->
        digest.hasher.close()
      }
    }
  }

  private fun open(uri: Uri): InputStream {
    if (uri.scheme != ContentResolver.SCHEME_CONTENT) {
      return File(requireNotNull(uri.path) { "the file has no path" }).inputStream()
    }
    val context = appContext.reactContext ?: throw Exceptions.ReactContextLost()
    return context.contentResolver.openInputStream(uri) ?: throw FileNotFoundException("the file is gone")
  }
}
