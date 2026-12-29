package expo.modules.tsynapsenative.shell

import android.os.ParcelFileDescriptor
import android.system.ErrnoException
import android.system.Os
import android.system.OsConstants
import android.system.StructPollfd
import java.io.File
import java.io.FileDescriptor
import java.io.IOException

private const val FOREVER = -1
private const val LAST_LOOK = 100
private const val AFTER_THE_NAME = ") "
private const val SESSION = 3

internal class PtyLine(master: Int, private val process: Int) : ShellLine {
  private val terminal = ParcelFileDescriptor.adoptFd(master)
  private val signals = ParcelFileDescriptor.createReliablePipe()
  private var isReleased = false

  override fun await(reads: Boolean, writes: Boolean, waits: Boolean): Ready {
    val wanted = (if (reads) OsConstants.POLLIN else 0) or (if (writes) OsConstants.POLLOUT else 0)
    val woken = watch(signals[0].fileDescriptor, OsConstants.POLLIN)
    val line = watch(terminal.fileDescriptor, wanted)
    val watched = if (wanted == 0) arrayOf(woken) else arrayOf(woken, line)
    if (!happens(watched, waits)) return Ready(toRead = false, toWrite = false, isWoken = waits)
    val isWoken = woken.happened(OsConstants.POLLIN)
    if (isWoken) Os.read(woken.fd, ByteArray(SIGNALS), 0, SIGNALS)
    return Ready(
      toRead = reads && line.happened(OsConstants.POLLIN or OsConstants.POLLHUP or OsConstants.POLLERR),
      toWrite = writes && line.happened(OsConstants.POLLOUT),
      isWoken = isWoken,
    )
  }

  override fun read(room: ByteArray): Int = try {
    Os.read(terminal.fileDescriptor, room, 0, room.size)
  } catch (failure: ErrnoException) {
    if (failure.isForNow()) 0 else END
  }

  override fun write(bytes: ByteArray): Int = try {
    Os.write(terminal.fileDescriptor, bytes, 0, bytes.size)
  } catch (failure: ErrnoException) {
    if (failure.isForNow()) 0 else bytes.size
  }

  @Synchronized
  override fun resize(columns: Int, rows: Int) {
    if (!isReleased) Pty.resize(terminal.fd, columns, rows)
  }

  @Synchronized
  override fun wake() {
    if (!isReleased) Os.write(signals[1].fileDescriptor, byteArrayOf(1), 0, 1)
  }

  override fun hangUp() = send(OsConstants.SIGHUP, -process)

  fun waitForItsEnd(): Int = Pty.waitFor(process)

  fun killWhatIsLeft() = membersOfItsSession().forEach { send(OsConstants.SIGKILL, it) }

  @Synchronized
  override fun release() {
    isReleased = true
    terminal.close()
    signals.forEach(ParcelFileDescriptor::close)
  }

  private fun membersOfItsSession(): List<Int> =
    File("/proc").list().orEmpty().mapNotNull(String::toIntOrNull).filter { sessionOf(it) == process }

  private fun sessionOf(member: Int): Int? = try {
    File("/proc/$member/stat").readText().substringAfterLast(AFTER_THE_NAME).split(' ').getOrNull(SESSION)?.toIntOrNull()
  } catch (_: IOException) {
    null
  }

  private fun send(signal: Int, to: Int) = try {
    Os.kill(to, signal)
  } catch (_: ErrnoException) {
  }

  private fun happens(watched: Array<StructPollfd>, waits: Boolean): Boolean = try {
    Os.poll(watched, if (waits) FOREVER else LAST_LOOK) > 0
  } catch (failure: ErrnoException) {
    if (failure.errno != OsConstants.EINTR) throw failure
    false
  }

  private fun watch(file: FileDescriptor, wanted: Int) = StructPollfd().apply {
    fd = file
    events = wanted.toShort()
  }

  private fun StructPollfd.happened(events: Int) = revents.toInt() and events != 0

  private fun ErrnoException.isForNow() = errno == OsConstants.EAGAIN || errno == OsConstants.EINTR

  companion object {
    const val END = -1
    private const val SIGNALS = 64
  }
}
