package expo.modules.tsynapsenative.transfers

import java.io.File

private const val SPARE_BYTES = 50L shl 20

internal class DownloadFiles(cache: File, private val freeSpace: (File) -> Long = File::getUsableSpace) {
  private val folder = File(cache, "downloads")

  fun part(id: String) = File(place(id), "part")

  fun finished(transfer: Transfer) = File(File(place(transfer.id), "finished"), transfer.fileName ?: "file")

  fun hasFinished(transfer: Transfer): Boolean = finished(transfer).exists()

  fun hasRoomFor(bytes: Long): Boolean {
    folder.mkdirs()
    return freeSpace(folder) >= bytes + SPARE_BYTES
  }

  fun finish(transfer: Transfer): Boolean {
    val target = finished(transfer)
    target.parentFile?.deleteRecursively()
    target.parentFile?.mkdirs()
    return part(transfer.id).renameTo(target)
  }

  fun drop(id: String) {
    place(id).deleteRecursively()
  }

  fun dropAllBut(known: Set<String>) {
    folder.list()?.filterNot(known::contains)?.forEach(::drop)
  }

  private fun place(id: String) = File(folder, id)
}
