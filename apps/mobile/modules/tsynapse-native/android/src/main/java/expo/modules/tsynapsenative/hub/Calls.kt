package expo.modules.tsynapsenative.hub

import kotlinx.coroutines.CoroutineStart
import kotlinx.coroutines.Dispatchers
import kotlinx.coroutines.awaitCancellation
import kotlinx.coroutines.currentCoroutineContext
import kotlinx.coroutines.ensureActive
import kotlinx.coroutines.launch
import kotlinx.coroutines.withContext
import okhttp3.Call
import okhttp3.Response
import java.io.IOException
import java.util.concurrent.atomic.AtomicBoolean

internal suspend fun <T> Call.answerWith(read: (Response) -> T): T = try {
  executeCancellably(read)
} catch (failure: IOException) {
  currentCoroutineContext().ensureActive()
  throw failure
}

private suspend fun <T> Call.executeCancellably(read: (Response) -> T): T = withContext(Dispatchers.IO) {
  val isOver = AtomicBoolean()
  val watch = launch(start = CoroutineStart.UNDISPATCHED) {
    try {
      awaitCancellation()
    } finally {
      if (isOver.compareAndSet(false, true)) cancel()
    }
  }
  try {
    execute().use(read)
  } finally {
    isOver.set(true)
    watch.cancel()
  }
}
