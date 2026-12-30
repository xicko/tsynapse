package expo.modules.tsynapsenative.explorer

import java.time.Instant

private const val NAMES_SHOWN = 3
private const val PROBLEMS_SHOWN = 20

internal enum class JobKind(val word: String) {
  COPY("copy"),
  MOVE("move"),
  TRASH("trash"),
  RESTORE("restore"),
  DELETE("delete"),
  UNZIP("unzip"),
  MEASURE("measure"),
  ;

  companion object {
    fun of(word: String): JobKind? = entries.find { it.word == word }
  }
}

internal enum class JobState(val word: String) {
  WAITING("waiting"),
  RUNNING("running"),
  ASKS("asks"),
  DONE("done"),
  FAILED("failed"),
  STOPPED("stopped"),
  ;

  val isOver: Boolean
    get() = this == DONE || this == FAILED || this == STOPPED
}

internal data class ItemAt(val placeId: String, val path: String)

internal data class AllIn(
  val at: ItemAt,
  val seenAt: Long,
  val withHidden: Boolean = false,
  val search: String = "",
  val except: List<String> = emptyList(),
)

internal data class NewJob(
  val kind: JobKind,
  val items: List<ItemAt>,
  val to: ItemAt? = null,
  val allIn: AllIn? = null,
  val whenThere: WhenThere? = null,
)

internal data class Question(val name: String, val here: Entry, val there: Entry) {
  fun toMap(): Map<String, Any> = mapOf("name" to nameToShow(name), "here" to here.toMap(), "there" to there.toMap())
}

internal data class Problem(val path: String, val trouble: Trouble, val reason: String) {
  fun toMap(): Map<String, Any> = mapOf("path" to path, "code" to trouble.code, "reason" to reason)
}

internal data class ExplorerJob(
  val id: String,
  val kind: JobKind,
  val names: List<String>,
  val itemCount: Int,
  val startedAt: Long,
  val state: JobState = JobState.WAITING,
  val doneFiles: Int = 0,
  val doneBytes: Long = 0,
  val files: Int? = null,
  val bytes: Long? = null,
  val current: String? = null,
  val question: Question? = null,
  val problems: List<Problem> = emptyList(),
  val problemCount: Int = 0,
  val canUndo: Boolean = false,
  val endedAt: Long? = null,
) {
  val isWorking: Boolean
    get() = state == JobState.WAITING || state == JobState.RUNNING

  fun with(problem: Problem) = copy(problems = (problems + problem).take(PROBLEMS_SHOWN), problemCount = problemCount + 1)

  fun toMap(): Map<String, Any> = buildMap {
    put("id", id)
    put("kind", kind.word)
    put("state", state.word)
    put("names", names.take(NAMES_SHOWN).map(::nameToShow))
    put("itemCount", itemCount)
    put("doneFiles", doneFiles)
    put("doneBytes", doneBytes)
    files?.let { put("files", it) }
    bytes?.let { put("bytes", it) }
    current?.let { put("current", nameToShow(it)) }
    question?.let { put("question", it.toMap()) }
    put("problems", problems.map(Problem::toMap))
    put("problemCount", problemCount)
    put("canUndo", canUndo)
    put("startedAt", Instant.ofEpochMilli(startedAt).toString())
    endedAt?.let { put("endedAt", Instant.ofEpochMilli(it).toString()) }
  }
}
