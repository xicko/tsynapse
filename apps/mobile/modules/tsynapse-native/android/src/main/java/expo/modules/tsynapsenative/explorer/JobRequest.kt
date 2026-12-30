package expo.modules.tsynapsenative.explorer

import expo.modules.kotlin.records.Field
import expo.modules.kotlin.records.Record
import java.time.Instant
import java.time.format.DateTimeParseException

internal class ItemRequest : Record {
  @Field val placeId: String = ""

  @Field val path: String = ""

  fun toItem() = ItemAt(placeId, path)
}

internal class AllInRequest : Record {
  @Field val placeId: String = ""

  @Field val path: String = ""

  @Field val hidden: Boolean = false

  @Field val search: String = ""

  @Field val except: List<String> = emptyList()

  @Field val seenAt: String = ""

  fun toAllIn() = AllIn(ItemAt(placeId, path), momentOf(seenAt), hidden, search, except)

  private fun momentOf(time: String): Long = try {
    Instant.parse(time).toEpochMilli()
  } catch (failure: DateTimeParseException) {
    throw ExplorerException(Trouble.UNSUPPORTED, "It needs the time when the folder was read.")
  }
}

internal class JobRequest : Record {
  @Field val kind: String = ""

  @Field val items: List<ItemRequest> = emptyList()

  @Field val allIn: AllInRequest? = null

  @Field val to: ItemRequest? = null

  @Field val whenThere: String? = null

  fun toNewJob() = NewJob(
    kind = JobKind.of(kind) ?: throw ExplorerException(Trouble.UNSUPPORTED, "This phone cannot do it."),
    items = items.map(ItemRequest::toItem),
    allIn = allIn?.toAllIn(),
    to = to?.toItem(),
    whenThere = whenThere?.let(WhenThere::of),
  )
}
