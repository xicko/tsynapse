package expo.modules.tsynapsenative.root

import kotlinx.coroutines.Dispatchers
import kotlinx.coroutines.sync.Mutex
import kotlinx.coroutines.sync.withLock
import kotlinx.coroutines.withContext

internal suspend fun <Answer> Mutex.inTurn(work: suspend () -> Answer): Answer =
  withContext(Dispatchers.IO) { withLock { work() } }
