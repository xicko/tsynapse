import ExpoModulesCore

final class FileDigest: SharedObject {
  let hasher: FileHasher

  init(url: URL) throws {
    hasher = try FileHasher(url: url)
    super.init()
  }
}

public final class FileDigestModule: Module {
  public func definition() -> ModuleDefinition {
    Name("TsynapseFileDigest")

    Class("FileDigest", FileDigest.self) {
      Constructor { (url: URL) in
        try FileDigest(url: url)
      }

      AsyncFunction("next") { (digest: FileDigest, length: Int) in
        try digest.hasher.next(length: length)
      }

      Function("finish") { (digest: FileDigest) in
        digest.hasher.finish()
      }

      Function("close") { (digest: FileDigest) in
        try digest.hasher.close()
      }
    }
  }
}
