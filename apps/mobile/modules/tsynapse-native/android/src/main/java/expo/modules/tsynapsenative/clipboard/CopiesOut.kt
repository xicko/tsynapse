package expo.modules.tsynapsenative.clipboard

import android.os.Build
import android.os.IBinder
import android.os.SystemClock
import expo.modules.tsynapsenative.hub.HubReply
import expo.modules.tsynapsenative.root.AppOnPhone
import expo.modules.tsynapsenative.root.RootAccess
import expo.modules.tsynapsenative.root.RootAnswer
import expo.modules.tsynapsenative.root.RootCommand
import expo.modules.tsynapsenative.root.RootDeed
import expo.modules.tsynapsenative.root.RootMemory
import expo.modules.tsynapsenative.root.RootResult
import expo.modules.tsynapsenative.storage.ServiceSettings
import kotlinx.coroutines.CoroutineScope
import kotlinx.coroutines.delay
import kotlinx.coroutines.launch
import kotlinx.coroutines.sync.Mutex
import kotlinx.coroutines.sync.withLock
import java.io.File
import java.util.concurrent.atomic.AtomicInteger
import java.util.concurrent.atomic.AtomicLong

private const val SETTLING = 300L
private const val UNTIL_WE_ARE_TOLD = 1_000L
private val pauses = listOf(0L, 5_000L, 30_000L)

internal class PhoneWithRoot(val app: AppOnPhone, val code: File, val root: RootAccess, val memory: RootMemory)

internal class CopiesOut(
  private val settings: ServiceSettings,
  private val phone: PhoneWithRoot,
  private val waysToSend: WaysToSend,
  private val api: ClipApi,
  private val scope: CoroutineScope,
  private val followNetwork: () -> Unit,
  private val uptime: () -> Long = SystemClock::elapsedRealtime,
) {
  val listener: IBinder = CopyListener(::changed)

  private val turn = Mutex()
  private val copies = AtomicInteger()
  private val writtenAt = AtomicLong(-UNTIL_WE_ARE_TOLD)
  private var isListening = false

  val isPossible: Boolean
    get() = Build.VERSION.SDK_INT >= Build.VERSION_CODES.S && phone.root.isOn

  val isOn: Boolean
    get() = isPossible && settings.sendsCopies

  suspend fun turnOn(): RootResult {
    if (!isPossible) return RootResult.REFUSED
    settings.sendsCopies = true
    val result = listen()
    if (result == RootResult.DONE) phone.memory.note(RootDeed.COPIES_READ) else settings.sendsCopies = false
    return result
  }

  suspend fun turnOff() {
    settings.sendsCopies = false
    copies.incrementAndGet()
    turn.withLock {
      if (isListening) ask(ClipboardTask.LEAVE)
      isListening = false
    }
  }

  suspend fun listen(): RootResult = turn.withLock {
    if (isListening || !isOn) return RootResult.DONE
    val answer = ask(ClipboardTask.LISTEN)
    isListening = saidBy(answer) != null
    when (val result = RootResult.of(answer)) {
      RootResult.DONE -> if (isListening) result else RootResult.FAILED
      else -> result
    }
  }

  fun weWrite() = writtenAt.set(uptime())

  private fun changed() {
    val copy = copies.incrementAndGet()
    val isOurs = uptime() - writtenAt.getAndSet(-UNTIL_WE_ARE_TOLD) < UNTIL_WE_ARE_TOLD
    if (isOurs || !maySend()) return
    scope.launch {
      delay(SETTLING)
      if (copy == copies.get()) read()?.let { send(it, copy) }
    }
  }

  private fun maySend(): Boolean = isOn && waysToSend.areOffered && settings.hubUrl != null

  private suspend fun read(): String? = turn.withLock {
    val answer = ask(ClipboardTask.READ)
    saidBy(answer)?.let(ShellClipboard::textIn)?.takeIf { it.isNotBlank() }
  }

  private suspend fun ask(task: ClipboardTask): RootAnswer =
    phone.root.run(RootCommand.clipboard(phone.app, phone.code, task)).also {
      if (it == RootAnswer.Refused) settings.sendsCopies = false
    }

  private fun saidBy(answer: RootAnswer): String? = (answer as? RootAnswer.Finished)?.let { ShellClipboard.said(it.lines) }

  private suspend fun send(text: String, copy: Int) {
    for (pause in pauses) {
      delay(pause)
      if (copy != copies.get() || !maySend()) return
      val reply = api.share(text, isSensitive = false)
      if (reply is HubReply.Refused && reply.isOff) waysToSend.offer(isShared = false)
      if (reply != HubReply.Away) return
      followNetwork()
    }
  }
}
