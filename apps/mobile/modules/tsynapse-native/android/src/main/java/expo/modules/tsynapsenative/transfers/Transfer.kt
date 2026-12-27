package expo.modules.tsynapsenative.transfers

internal enum class Direction(val value: String) {
  UPLOAD("upload"),
  DOWNLOAD("download"),
}

internal enum class Way(val value: String) {
  DIRECT("direct"),
  HUB("hub"),
}

internal enum class State(val value: String) {
  RUNNABLE("runnable"),
  PAUSED("paused"),
  NEEDS_FILE("needs-file"),
  STOPPED("stopped"),
  FINISHED("finished"),
  CANCELLED("cancelled"),
}

internal enum class Problem(val value: String) {
  ANOTHER_FILE("another-file"),
  FILE_CHANGED("file-changed"),
  GONE("gone"),
  GROUP_GONE("group-gone"),
  MISMATCH("mismatch"),
  DAMAGED("damaged"),
  HUB_FULL("hub-full"),
  PHONE_FULL("phone-full"),
  UNREADABLE("unreadable"),
  REFUSED("refused"),
  APP_STOPPED("app-stopped"),
  SENDER_GONE("sender-gone"),
}

internal data class Source(val uri: String, val size: Long, val modifiedAt: Long? = null)

internal data class Recipient(val id: String, val name: String, val isPhone: Boolean = false)

internal data class SentGroup(
  val key: String,
  val name: String,
  val count: Int,
  val size: Long? = null,
  val isFolder: Boolean = false,
)

internal data class Transfer(
  val id: String,
  val direction: Direction,
  val hubUrl: String,
  val name: String,
  val size: Long,
  val startedAt: Long,
  val mediaType: String? = null,
  val sha256: String? = null,
  val done: Long = 0,
  val state: State = State.RUNNABLE,
  val problem: Problem? = null,
  val detail: String? = null,
  val changedAt: Long = startedAt,

  val source: Source? = null,
  val recipient: Recipient? = null,
  val keepSeconds: Long? = null,
  val uploadId: String? = null,
  val idempotencyKey: String? = null,
  val directKey: String? = null,
  val offerId: String? = null,
  val way: Way? = null,
  val discardedAt: String? = null,
  val isUnchecked: Boolean = false,
  val usesMobileData: Boolean = false,

  val fileId: String? = null,
  val fileName: String? = null,
  val savedUri: String? = null,
  val savedIn: String? = null,

  val group: SentGroup? = null,
  val folder: String? = null,
) {
  val isUpload: Boolean
    get() = direction == Direction.UPLOAD

  val isForThisPhone: Boolean
    get() = !isUpload && recipient != null

  val entryKey: String
    get() = group?.let { "${direction.value}/${it.key}" } ?: id

  val left: Long
    get() = (size - done).coerceAtLeast(0)

  val isRunnable: Boolean
    get() = state == State.RUNNABLE

  val mayBeOnHub: Boolean
    get() = uploadId != null || idempotencyKey != null

  val mayHaveArrived: Boolean
    get() = mayBeOnHub || directKey != null

  fun fromTheStart(directKey: String? = null, sha256: String? = null) = copy(
    uploadId = null,
    idempotencyKey = null,
    directKey = directKey,
    offerId = null,
    way = null,
    discardedAt = null,
    done = 0,
    sha256 = sha256,
  )
}
