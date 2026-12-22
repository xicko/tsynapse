package expo.modules.tsynapsenative.wireless

internal class PortWatch(
  private val look: () -> SeenPort,
  private val notice: PortNotice,
  private val repeat: (Boolean) -> Unit,
) {
  fun start() {
    notice.hide()
    repeat(true)
  }

  fun stop() {
    notice.hide()
    repeat(false)
  }

  fun check() {
    val seen = look()
    if (seen.access == PortAccess.EVERYWHERE && notice.show(seen.number)) repeat(false)
  }
}
