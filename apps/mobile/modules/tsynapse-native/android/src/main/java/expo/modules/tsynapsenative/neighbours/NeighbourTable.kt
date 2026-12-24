package expo.modules.tsynapsenative.neighbours

internal data class Neighbour(val address: String, val hardware: String)

private val hardwareShape = Regex("^([0-9a-f]{2}:){5}[0-9a-f]{2}$")

internal class NeighbourTable(private val known: List<Neighbour>) {
  fun cardAt(address: String): String? {
    val card = known.singleOrNull { it.address == address }?.hardware ?: return null
    return card.takeIf { known.count { other -> other.hardware == it } == 1 }
  }

  fun routerAt(address: String?): String? = known.find { it.address == address }?.hardware

  companion object {
    fun read(lines: List<String>): NeighbourTable = NeighbourTable(lines.mapNotNull(::readLine).distinct())

    private fun readLine(line: String): Neighbour? {
      val words = line.trim().split(Regex("\\s+"))
      val hardware = words.getOrNull(words.indexOf("lladdr") + 1)?.takeIf { "lladdr" in words && hardwareShape.matches(it) }
      return hardware?.let { Neighbour(words.first(), it) }
    }
  }
}
