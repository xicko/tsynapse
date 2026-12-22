package expo.modules.filedigest

import android.net.Uri
import expo.modules.kotlin.modules.Module
import expo.modules.kotlin.modules.ModuleDefinition
import expo.modules.kotlin.sharedobjects.SharedObject
import java.io.File

internal class FileDigest(file: File) : SharedObject() {
  val hasher = FileHasher(file)

  override fun sharedObjectDidRelease() = hasher.close()
}

class FileDigestModule : Module() {
  override fun definition() = ModuleDefinition {
    Name("TsynapseFileDigest")

    Class("FileDigest", FileDigest::class) {
      Constructor { uri: Uri ->
        FileDigest(File(requireNotNull(uri.path) { "the file has no path" }))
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
}
