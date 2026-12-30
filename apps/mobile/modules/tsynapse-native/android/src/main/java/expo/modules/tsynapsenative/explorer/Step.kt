package expo.modules.tsynapsenative.explorer

import java.nio.file.Path

internal sealed interface Step {
  data class Moved(val from: Path, val to: Path) : Step

  data class Copied(val file: Path, val size: Long, val changedAt: Long) : Step

  data class MadeFolder(val folder: Path) : Step

  data class RemovedFolder(val folder: Path) : Step

  data class ForgotNote(val place: Path, val note: String) : Step
}
