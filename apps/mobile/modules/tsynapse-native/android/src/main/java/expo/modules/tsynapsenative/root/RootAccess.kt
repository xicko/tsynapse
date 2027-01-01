package expo.modules.tsynapsenative.root

internal enum class RootUse(val value: String) {
  OFF("off"),
  ON("on"),
  REFUSED("refused"),
  GONE("gone"),
}

internal class RootAccess(private val shell: RootShell, private val memory: RootMemory) {
  val isAvailable: Boolean
    get() = shell.isAvailable

  val use: RootUse
    get() = when {
      memory.choice == null -> RootUse.OFF
      !shell.isAvailable -> RootUse.GONE
      memory.choice == RootChoice.REFUSED -> RootUse.REFUSED
      else -> RootUse.ON
    }

  val isOn: Boolean
    get() = use == RootUse.ON

  suspend fun ask(): RootAnswer {
    val answer = shell.run(RootCommand.hello)
    if (answer !is RootAnswer.Finished) return answer
    if (answer.lines != listOf(ROOT)) return RootAnswer.Refused
    memory.choice = RootChoice.AGREED
    return answer
  }

  suspend fun run(command: RootCommand): RootAnswer {
    if (!isOn) return RootAnswer.Refused
    return shell.run(command).also { if (it == RootAnswer.Refused && isOn) memory.choice = RootChoice.REFUSED }
  }

  suspend fun allow(right: RootCommand, deed: RootDeed): Boolean {
    val isAllowed = RootResult.of(run(right)) == RootResult.DONE
    if (isAllowed) memory.note(deed)
    return isAllowed
  }

  suspend fun stop() {
    memory.choice = null
    shell.close()
  }

  private companion object {
    const val ROOT = "0"
  }
}
