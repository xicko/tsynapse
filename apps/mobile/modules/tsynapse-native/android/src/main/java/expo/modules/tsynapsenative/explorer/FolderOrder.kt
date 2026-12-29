package expo.modules.tsynapsenative.explorer

import android.icu.text.CollationKey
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

internal fun asPeopleCount(): (String) -> CollationKey {
  val order = Collator.getInstance()
  order.strength = Collator.SECONDARY
  if (order is RuleBasedCollator) order.numericCollation = true
  return order::getCollationKey
}

private class Named(val entry: Entry, val name: CollationKey)

internal fun inOrder(entries: List<Entry>, sort: SortBy, isDescending: Boolean, keyOf: (String) -> CollationKey): List<Entry> {
  val byName = compareBy(Named::name).thenBy { it.entry.name }
  val byWish = when (sort) {
    SortBy.NAME -> byName
    SortBy.SIZE -> compareBy { it.entry.sizeBytes ?: 0 }
    SortBy.CHANGED -> compareBy { it.entry.changedAt ?: 0 }
    SortBy.KIND -> compareBy { if (it.entry.isFolder) "" else it.entry.name.substringAfterLast('.', "").lowercase() }
  }
  val foldersFirst = compareByDescending<Named> { it.entry.isFolder }
  val order = foldersFirst.then(if (isDescending) byWish.reversed() else byWish).then(byName)
  return entries.map { Named(it, keyOf(it.name)) }.sortedWith(order).map(Named::entry)
}
