package expo.modules.tsynapsenative.explorer

import kotlinx.coroutines.CancellationException
import kotlinx.coroutines.CompletableDeferred
import kotlinx.coroutines.CoroutineScope
import kotlinx.coroutines.Dispatchers
import kotlinx.coroutines.Job
import kotlinx.coroutines.currentCoroutineContext
import kotlinx.coroutines.ensureActive
import kotlinx.coroutines.flow.MutableStateFlow
import kotlinx.coroutines.flow.StateFlow
import kotlinx.coroutines.flow.asStateFlow
import kotlinx.coroutines.flow.update
import kotlinx.coroutines.launch
import kotlinx.coroutines.sync.Semaphore
import kotlinx.coroutines.sync.withPermit
import java.io.IOException
import java.nio.file.Path
import java.util.UUID
import java.util.concurrent.ConcurrentHashMap
import kotlin.time.Duration.Companion.days

private const val AT_ONCE = 2
private const val MOST_ITEMS = 1_000
private const val MOST_JOBS = 50
private const val MOST_STEPS = 20_000
private val shortWork = 2.seconds
private val betweenNews = 1.seconds
private val keptFor = 1.days.inWholeMilliseconds

internal class ExplorerJobs(
  private val explorer: Explorer,
  private val scope: CoroutineScope,
  private val takesLong: () -> Unit = {},
  private val now: () -> Long = System::currentTimeMillis,
) {
  private class Answer(val whenThere: WhenThere, val isForAll: Boolean)

  private val jobs = MutableStateFlow<Map<String, ExplorerJob>>(emptyMap())
  private val runs = ConcurrentHashMap<String, Job>()
  private val answers = ConcurrentHashMap<String, CompletableDeferred<Answer>>()
  private val undo = ConcurrentHashMap<String, List<Step>>()
  private val turns = Semaphore(AT_ONCE)

  val state: StateFlow<Map<String, ExplorerJob>> = jobs.asStateFlow()

  fun all(): List<ExplorerJob> {
    forgetOld()
    return jobs.value.values.sortedByDescending(ExplorerJob::startedAt)
  }

  suspend fun start(wish: NewJob): ExplorerJob {
    if (wish.items.size !in 1..MOST_ITEMS) throw ExplorerException(Trouble.UNSUPPORTED, "One job takes 1 to $MOST_ITEMS things.")
    val changesTheItems = wish.kind == JobKind.MOVE || wish.kind == JobKind.TRASH || wish.kind == JobKind.DELETE
    if (changesTheItems && wish.items.any { it.path.isEmpty() }) {
      throw ExplorerException(Trouble.UNSUPPORTED, "A whole place stays where it is.")
    }
    val items = wish.items.map { explorer.find(it.placeId, it.path) }
    val target = when (wish.kind) {
      JobKind.COPY, JobKind.MOVE -> folderAt(wish.to)
      JobKind.TRASH, JobKind.RESTORE, JobKind.DELETE, JobKind.MEASURE -> null
    }
    val volumes = explorer.places()
    val isCounted = when (wish.kind) {
      JobKind.COPY, JobKind.MEASURE -> true
      JobKind.MOVE -> items.any { volumes.volumeOf(it) != target?.let(volumes::volumeOf) }
      JobKind.TRASH, JobKind.RESTORE, JobKind.DELETE -> false
    }
    return begin(wish.kind, items) { id ->
      val work = FileWork(Watcher(id, wish.whenThere), volumes::trashOf)
      try {
        run(id, wish.kind, items, target, work)
      } finally {
        keepSteps(id, work.steps)
      }
    }
  }

  private fun refuseWrong(wish: NewJob) {
    if (wish.allIn != null) return
    if (wish.items.size !in 1..MOST_ITEMS) throw ExplorerException(Trouble.UNSUPPORTED, "One job takes 1 to $MOST_ITEMS things.")
    val changesTheItems = wish.kind != JobKind.COPY && wish.kind != JobKind.MEASURE
    if (changesTheItems && wish.items.any { it.path.isEmpty() }) {
      throw ExplorerException(Trouble.UNSUPPORTED, "A whole place stays where it is.")
    }
  }

  suspend fun undo(id: String): ExplorerJob {
    val before = jobs.value[id] ?: throw missing()
    val volumes = explorer.places()
    val steps = undo.remove(id) ?: throw ExplorerException(Trouble.UNSUPPORTED, "It cannot be taken back any more.")
    change(id) { it.copy(canUndo = false) }
    val kind = if (before.kind == JobKind.COPY) JobKind.TRASH else JobKind.MOVE
    return begin(kind, before.names, before.itemCount) { undoing ->
      FileWork(Watcher(undoing, WhenThere.SKIP), volumes::trashOf).takeBack(steps)
    }
  }

  fun answer(id: String, whenThere: WhenThere, isForAll: Boolean) {
    val asked = answers.remove(id) ?: throw missing()
    asked.complete(Answer(whenThere, isForAll))
    watchLength(id)
  }

  fun stop(id: String) {
    if (id !in jobs.value) throw missing()
    stopIfThere(id)
  }

  fun stopIfThere(id: String) {
    runs[id]?.cancel()
  }

  private fun watchLength(id: String) = scope.launch {
    delay(shortWork)
    if (jobs.value[id]?.isWorking == true) takesLong()
  }

  private suspend fun tidy() = tidying.withLock {
    if (isTidy) return@withLock
    isTidy = true
    withContext(Dispatchers.IO) {
      try {
        parts.removeLeftParts()
      } catch (failure: IOException) {
        logFailure("removing half files", failure)
      }
    }
  }

  private suspend fun folderAt(target: ItemAt?): Path {
    val folder = explorer.look((target ?: throw noFolder()).placeId, target.path)
    if (!folder.entry.isFolder) throw noFolder()
    return explorer.find(target.placeId, target.path)
  }

  private fun begin(kind: JobKind, items: List<Path>, work: suspend (String) -> Unit) =
    begin(kind, items.map { it.fileName.toString() }, items.size, work)

  private fun begin(kind: JobKind, names: List<String>, count: Int, work: suspend (String) -> Unit): ExplorerJob {
    forgetOld()
    val job = ExplorerJob(UUID.randomUUID().toString(), kind, names, count, now())
    jobs.update { it + (job.id to job) }
    val run = scope.launch(Dispatchers.IO) {
      turns.withPermit {
        change(job.id) { it.copy(state = JobState.RUNNING) }
        try {
          work(job.id)
        } catch (_: IOException) {
          change(job.id) { it.copy(state = JobState.FAILED) }
        }
      }
    }
    runs[job.id] = run
    run.invokeOnCompletion { failure -> ended(job.id, failure) }
    watchLength(job.id)
    return job
  }

  private suspend fun run(id: String, kind: JobKind, items: List<Path>, target: Path?, work: FileWork) {
    if (kind == JobKind.COPY || kind == JobKind.MEASURE) count(id, items)
    for (item in items) {
      currentCoroutineContext().ensureActive()
      when (kind) {
        JobKind.COPY -> work.bring(item, target ?: throw noFolder(), Deed.COPY)
        JobKind.MOVE -> work.bring(item, target ?: throw noFolder(), Deed.MOVE)
        JobKind.TRASH -> work.trash(item)
        JobKind.RESTORE -> work.putBack(item)
        JobKind.DELETE -> work.delete(item)
        JobKind.MEASURE -> Unit
      }
    }
  }

  private suspend fun count(id: String, items: List<Path>) {
    var files = 0
    var bytes = 0L
    measure(items) { size ->
      files++
      bytes += size
    }
    change(id) { it.copy(files = files, bytes = bytes) }
  }

  private fun ended(id: String, failure: Throwable?) {
    runs.remove(id)
    answers.remove(id)
    val steps = undo[id].orEmpty()
    change(id) { job ->
      val state = when {
        failure is CancellationException -> JobState.STOPPED
        failure != null || job.state == JobState.FAILED -> JobState.FAILED
        job.problemCount > 0 && job.doneFiles == 0 -> JobState.FAILED
        else -> JobState.DONE
      }
      job.copy(state = state, current = null, question = null, canUndo = steps.isNotEmpty(), endedAt = now())
    }
  }

  private fun keepSteps(id: String, steps: List<Step>) {
    if (steps.size in 1..MOST_STEPS) undo[id] = steps.toList()
  }

  private fun forgetOld() {
    val over = jobs.value.values.filter { it.state.isOver }.sortedByDescending(ExplorerJob::startedAt)
    val old = over.drop(MOST_JOBS) + over.filter { now() - (it.endedAt ?: now()) > keptFor }
    if (old.isEmpty()) return
    val ids = old.map(ExplorerJob::id).toSet()
    ids.forEach(undo::remove)
    jobs.update { it - ids }
  }

  private fun change(id: String, how: (ExplorerJob) -> ExplorerJob) = jobs.update { all ->
    val job = all[id] ?: return@update all
    all + (id to how(job))
  }

  private fun missing() = ExplorerException(Trouble.MISSING, "The job is not there any more.")

  private fun noFolder() = ExplorerException(Trouble.UNSUPPORTED, "It needs a folder to go to.")

  private inner class Watcher(private val id: String, private var always: WhenThere?) : WorkWatcher {
    override suspend fun choose(item: Path, there: Path): WhenThere {
      always?.let { return it }
      val question = Question(item.fileName.toString(), explorer.describe(item), explorer.describe(there))
      val asked = CompletableDeferred<Answer>()
      answers[id] = asked
      change(id) { it.copy(state = JobState.ASKS, question = question) }
      val answer = asked.await()
      if (answer.isForAll) always = answer.whenThere
      change(id) { it.copy(state = JobState.RUNNING, question = null) }
      return answer.whenThere
    }

    override fun began(item: Path) = change(id) { it.copy(current = item.fileName.toString()) }

    override fun copied(bytes: Long) = change(id) { it.copy(doneBytes = it.doneBytes + bytes) }

    override fun finished(item: Path) = change(id) { it.copy(doneFiles = it.doneFiles + 1) }

    override fun failed(item: Path, failure: ExplorerException) = change(id) { job ->
      job.with(Problem(nameToShow(item.fileName.toString()), failure.trouble, failure.message.orEmpty()))
    }
  }
}
