import CryptoKit
import Foundation

private let bufferSize = 1 << 20

final class FileHasher {
  private let handle: FileHandle
  private var digest = SHA256()
  private var hashed = 0

  init(url: URL) throws {
    handle = try FileHandle(forReadingFrom: url)
  }

  func next(length: Int) throws -> Int {
    let target = hashed + length
    while hashed < target {
      let read = try autoreleasepool {
        let bytes = try handle.read(upToCount: min(bufferSize, target - hashed)) ?? Data()
        digest.update(data: bytes)
        return bytes.count
      }
      if read == 0 { break }
      hashed += read
    }
    return hashed
  }

  func finish() -> String {
    digest.finalize().map { String(format: "%02x", $0) }.joined()
  }

  func close() throws {
    try handle.close()
  }
}
