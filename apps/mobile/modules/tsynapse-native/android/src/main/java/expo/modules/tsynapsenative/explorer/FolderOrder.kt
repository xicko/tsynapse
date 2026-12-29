package expo.modules.tsynapsenative.explorer

import android.icu.text.Collator
import android.icu.text.RuleBasedCollator

internal enum class SortBy(val word: String) {
  NAME("name"),
  SIZE("size"),
  CHANGED("changed"),
  KIND("kind"),
  ;

  companion object {
    fun of(word: String): SortBy? = entries.find { it.word == word }
  }
}

internal fun asPeopleCount(): Comparator<String> {
  val order = Collator.getInstance()
  order.strength = Collator.SECONDARY
  if (order is RuleBasedCollator) order.numericCollation = true
  val frozen = order.freeze()
  return Comparator { one, other -> frozen.compare(one, other) }
}

internal fun folderOrder(sort: SortBy, isDescending: Boolean, names: Comparator<String>): Comparator<Entry> {
  val byName = compareBy(names, Entry::name).thenBy(Entry::name)
  val byWish = when (sort) {
    SortBy.NAME -> byName
    SortBy.SIZE -> compareBy<Entry> { it.sizeBytes ?: 0 }
    SortBy.CHANGED -> compareBy { it.changedAt ?: 0 }
    SortBy.KIND -> compareBy { if (it.isFolder) "" else it.name.substringAfterLast('.', "").lowercase() }
  }
  val foldersFirst = compareByDescending(Entry::isFolder)
  return foldersFirst.then(if (isDescending) byWish.reversed() else byWish).then(byName)
}
