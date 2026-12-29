package expo.modules.tsynapsenative.shell

import java.util.concurrent.LinkedBlockingQueue
import java.util.concurrent.TimeUnit
import java.util.concurrent.locks.ReentrantLock
import kotlin.concurrent.withLock

private const val PATIENCE = 5L

internal class FakeLine : ShellLine {
  val typed = LinkedBlockingQueue<String>()

  @Volatile
  var isHungUp = false
    private set

  @Volatile
  var isReleased = false
    private set

  private val lock = ReentrantLock()
  private val changed = lock.newCondition()
  private val output = ArrayDeque<ByteArray>()
  private var isWoken = false
  private var sleepsWithoutReading = false

  fun print(text: String) = change { output += text.toByteArray() }

  fun waitUntilNobodyReads(): Int = lock.withLock {
    waitFor { sleepsWithoutReading }
    output.size
  }

  fun waitUntilEmpty() = lock.withLock { waitFor { output.isEmpty() } }

  override fun await(reads: Boolean, writes: Boolean, waits: Boolean): Ready = lock.withLock {
    sleepsWithoutReading = waits && !reads && !writes
    changed.signalAll()
    while (waits && !isWoken && !writes && !(reads && output.isNotEmpty())) changed.await()
    sleepsWithoutReading = false
    Ready(toRead = reads && output.isNotEmpty(), toWrite = writes, isWoken).also { isWoken = false }
  }

  override fun read(room: ByteArray): Int = lock.withLock {
    val next = output.removeFirst()
    next.copyInto(room)
    changed.signalAll()
    next.size
  }

  override fun write(bytes: ByteArray): Int {
    typed.put(bytes.decodeToString())
    return bytes.size
  }

  override fun resize(columns: Int, rows: Int) = Unit

  override fun wake() = change { isWoken = true }

  override fun hangUp() {
    isHungUp = true
  }

  override fun release() {
    isReleased = true
  }

  private fun change(what: () -> Unit) = lock.withLock {
    what()
    changed.signalAll()
  }

  private fun waitFor(isSo: () -> Boolean) {
    while (!isSo()) check(changed.await(PATIENCE, TimeUnit.SECONDS)) { "nothing happened" }
  }
}
