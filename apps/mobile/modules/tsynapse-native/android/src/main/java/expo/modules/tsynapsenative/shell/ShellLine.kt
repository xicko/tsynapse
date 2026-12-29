package expo.modules.tsynapsenative.shell

internal data class Ready(val toRead: Boolean, val toWrite: Boolean, val isWoken: Boolean)

internal interface ShellLine {
  fun await(reads: Boolean, writes: Boolean, waits: Boolean): Ready

  fun read(room: ByteArray): Int

  fun write(bytes: ByteArray): Int

  fun resize(columns: Int, rows: Int)

  fun wake()

  fun hangUp()

  fun release()
}
